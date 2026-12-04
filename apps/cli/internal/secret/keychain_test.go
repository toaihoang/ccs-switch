package secret

import (
	"bytes"
	"errors"
	"testing"
)

// fakeKeychain is the in-memory Keychain, inspected by the tests.
type fakeKeychain = memoryKeychain

func useFakeKeychain(t *testing.T) *fakeKeychain {
	t.Helper()
	t.Setenv("USER", "alice")
	f := newMemoryKeychain()
	saved := security
	security = f.run
	keys.reset()
	t.Cleanup(func() {
		security = saved
		keys.reset()
	})
	return f
}

func TestKeychainSealAndOpen(t *testing.T) {
	f := useFakeKeychain(t)

	sealed, err := keychainProtect([]byte(login))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("sk-ant")) {
		t.Errorf("sealed data shows the token: %q", sealed)
	}
	if len(f.items) != 1 || len(f.items[keychainService+"/alice"]) != 2*keySize {
		t.Errorf("Keychain = %v, want one %d-byte key for alice", f.items, keySize)
	}

	again, err := keychainProtect([]byte(login))
	if err != nil || bytes.Equal(again, sealed) {
		t.Errorf("sealing twice gave the same bytes, so the nonce repeats (err %v)", err)
	}

	// A new toa process reads the key from the Keychain.
	keys.reset()
	plain, err := keychainUnprotect(sealed)
	if err != nil || string(plain) != login {
		t.Errorf("open = %q, %v", plain, err)
	}

	// The key is read once per process.
	before := f.calls
	for range 3 {
		if _, err := keychainUnprotect(again); err != nil {
			t.Fatal(err)
		}
	}
	if f.calls != before {
		t.Errorf("security ran %d more times for cached key", f.calls-before)
	}
}

func TestKeychainKeepsTheFirstKey(t *testing.T) {
	f := useFakeKeychain(t)
	first := "aa00000000000000000000000000000000000000000000000000000000000000"
	f.items[keychainService+"/alice"] = first // Added by another toa process a moment ago.

	sealed, err := keychainProtect([]byte(login))
	if err != nil {
		t.Fatal(err)
	}
	if f.items[keychainService+"/alice"] != first {
		t.Error("the existing key was replaced")
	}
	if _, err := keychainUnprotect(sealed); err != nil {
		t.Errorf("open with the first key: %v", err)
	}
}

func TestKeychainLocked(t *testing.T) {
	f := useFakeKeychain(t)
	f.locked = true

	if _, err := keychainProtect([]byte(login)); !errors.Is(err, errNoProtection) {
		t.Errorf("protect while locked: err = %v, want errNoProtection", err)
	}
	if _, err := keychainUnprotect([]byte("whatever, long enough to hold a nonce and tag")); !errors.Is(err, ErrKeychainLocked) {
		t.Errorf("unprotect while locked: err = %v, want ErrKeychainLocked", err)
	}
	if err := keychainCheck(); !errors.Is(err, ErrKeychainLocked) {
		t.Errorf("check while locked: err = %v", err)
	}

	f.locked = false
	if err := keychainCheck(); err != nil {
		t.Errorf("check without a key yet: err = %v", err)
	}
}

func TestKeychainRejectsForeignData(t *testing.T) {
	f := useFakeKeychain(t)
	sealed, err := keychainProtect([]byte(login))
	if err != nil {
		t.Fatal(err)
	}

	tampered := append([]byte(nil), sealed...)
	tampered[len(tampered)-1] ^= 1
	if _, err := keychainUnprotect(tampered); !errors.Is(err, ErrUnsupported) {
		t.Errorf("tampered data: err = %v", err)
	}
	if _, err := keychainUnprotect(sealed[:5]); !errors.Is(err, ErrUnsupported) {
		t.Errorf("short data: err = %v", err)
	}

	// Sealed on another Mac: this Keychain has another key, or none.
	f.items[keychainService+"/alice"] = "bb00000000000000000000000000000000000000000000000000000000000000"
	keys.reset()
	if _, err := keychainUnprotect(sealed); !errors.Is(err, ErrUnsupported) {
		t.Errorf("other key: err = %v", err)
	}
	delete(f.items, keychainService+"/alice")
	keys.reset()
	if _, err := keychainUnprotect(sealed); !errors.Is(err, ErrUnsupported) {
		t.Errorf("no key: err = %v", err)
	}

	f.items[keychainService+"/alice"] = "not hex"
	keys.reset()
	if _, err := keychainUnprotect(sealed); err == nil {
		t.Error("damaged key opened data")
	}
}
