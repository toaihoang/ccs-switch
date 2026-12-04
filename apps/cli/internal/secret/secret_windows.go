//go:build windows

package secret

import (
	"syscall"
	"unsafe"
)

// Supported reports whether this system seals saved logins.
const Supported = true

const cryptprotectUIForbidden = 0x1

var (
	crypt32                = syscall.NewLazyDLL("crypt32.dll")
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procCryptProtectData   = crypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	procLocalFree          = kernel32.NewProc("LocalFree")

	// entropy ties sealed data to toa: another program of the same user must
	// know it too to open it.
	entropy = []byte("toa saved login v1")
)

// dataBlob mirrors DATA_BLOB.
type dataBlob struct {
	size uint32
	data *byte
}

func blob(b []byte) *dataBlob {
	if len(b) == 0 {
		return &dataBlob{}
	}
	return &dataBlob{size: uint32(len(b)), data: &b[0]} //nolint:gosec // G115: a login is far below 4 GB.
}

// bytes copies out what Windows allocated, then frees it.
func (b *dataBlob) bytes() []byte {
	if b.data == nil {
		return []byte{}
	}
	defer procLocalFree.Call(uintptr(unsafe.Pointer(b.data)))   //nolint:errcheck,gosec // G103: Windows owns the memory; nothing to do about a failed free.
	return append([]byte(nil), unsafe.Slice(b.data, b.size)...) //nolint:gosec // G103: the size Windows gave with the data.
}

func protect(plain []byte) ([]byte, error) {
	var out dataBlob
	//nolint:gosec // G103: Win32 takes and fills the blobs through raw pointers.
	r, _, err := procCryptProtectData.Call(uintptr(unsafe.Pointer(blob(plain))), 0,
		uintptr(unsafe.Pointer(blob(entropy))), 0, 0, cryptprotectUIForbidden, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, err
	}
	return out.bytes(), nil
}

func unprotect(sealed []byte) ([]byte, error) {
	var out dataBlob
	//nolint:gosec // G103: Win32 takes and fills the blobs through raw pointers.
	r, _, err := procCryptUnprotectData.Call(uintptr(unsafe.Pointer(blob(sealed))), 0,
		uintptr(unsafe.Pointer(blob(entropy))), 0, 0, cryptprotectUIForbidden, uintptr(unsafe.Pointer(&out)))
	if r == 0 {
		return nil, err
	}
	return out.bytes(), nil
}
