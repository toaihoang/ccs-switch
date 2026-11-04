// Package i18n identifies the user interface languages ccs supports.
package i18n

import "strings"

// Lang is a supported user interface language.
type Lang string

// Supported languages.
const (
	English    Lang = "en"
	Vietnamese Lang = "vi"
)

// Name returns the language's name in that language.
func (l Lang) Name() string {
	if l == Vietnamese {
		return "Tiếng Việt"
	}
	return "English"
}

// Parse accepts language codes and locale names such as "vi", "vi-VN",
// "vi_VN.UTF-8" or "english".
func Parse(s string) (Lang, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.IndexAny(s, "-_.@"); i >= 0 {
		s = s[:i]
	}

	switch s {
	case "vi", "vie", "vietnamese":
		return Vietnamese, true
	case "en", "eng", "english":
		return English, true
	}
	return "", false
}

// Detect returns the system language when ccs supports it, and English otherwise.
func Detect() Lang {
	if l, ok := detectSystem(); ok {
		return l
	}
	return English
}
