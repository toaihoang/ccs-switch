//go:build !windows

package secret

// Supported reports whether this system seals saved logins.
const Supported = false

func protect([]byte) ([]byte, error)   { return nil, ErrUnsupported }
func unprotect([]byte) ([]byte, error) { return nil, ErrUnsupported }
