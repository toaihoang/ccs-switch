//go:build darwin

package secret

// Supported reports whether this system seals saved logins.
const Supported = true

const method = methodKeychain

func protect(plain []byte) ([]byte, error)  { return keychainProtect(plain) }
func unprotect(data []byte) ([]byte, error) { return keychainUnprotect(data) }
func check() error                          { return keychainCheck() }
