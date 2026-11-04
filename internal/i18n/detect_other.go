//go:build !windows

package i18n

import "os"

// detectSystem follows the POSIX precedence LC_ALL, LC_MESSAGES, LANG.
func detectSystem() (Lang, bool) {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(name); v != "" {
			return Parse(v)
		}
	}
	return "", false
}
