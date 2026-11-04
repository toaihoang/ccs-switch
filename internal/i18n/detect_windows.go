//go:build windows

package i18n

import (
	"syscall"
	"unsafe"
)

const (
	langVietnamese     = 0x2A // Primary language ID of Vietnamese.
	primaryLangMask    = 0x3FF
	localeNameMaxChars = 85
)

var (
	kernel32                     = syscall.NewLazyDLL("kernel32.dll")
	procGetUserDefaultUILanguage = kernel32.NewProc("GetUserDefaultUILanguage")
	procGetUserDefaultLocaleName = kernel32.NewProc("GetUserDefaultLocaleName")
)

// detectSystem picks Vietnamese when either the display language or the
// regional format is Vietnamese: many Vietnamese users run an English
// Windows with the region set to Vietnam.
func detectSystem() (Lang, bool) {
	uiLang, _, _ := procGetUserDefaultUILanguage.Call()
	if uiLang&primaryLangMask == langVietnamese {
		return Vietnamese, true
	}

	buf := make([]uint16, localeNameMaxChars)
	//nolint:gosec // G103: GetUserDefaultLocaleName needs a raw pointer to buf.
	if n, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); n > 0 {
		if l, ok := Parse(syscall.UTF16ToString(buf)); ok && l == Vietnamese {
			return Vietnamese, true
		}
	}
	return English, true
}
