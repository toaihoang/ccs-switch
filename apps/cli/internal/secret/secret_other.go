//go:build !windows && !darwin

package secret

// Supported reports whether this system seals saved logins.
const Supported = false

const method = ""

func protect([]byte) ([]byte, error)   { return nil, ErrUnsupported }
func unprotect([]byte) ([]byte, error) { return nil, ErrUnsupported }
func check() error                     { return nil }
