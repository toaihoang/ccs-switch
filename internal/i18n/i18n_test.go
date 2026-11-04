package i18n

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		in     string
		want   Lang
		wantOK bool
	}{
		{"vi", Vietnamese, true},
		{"VI-vn", Vietnamese, true},
		{"vi_VN.UTF-8", Vietnamese, true},
		{"Vietnamese", Vietnamese, true},
		{"en", English, true},
		{"en_US.UTF-8", English, true},
		{" english ", English, true},
		{"fr-FR", "", false},
		{"C", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := Parse(tt.in)
			if got != tt.want || ok != tt.wantOK {
				t.Errorf("Parse(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestDetectReturnsSupportedLanguage(t *testing.T) {
	if l := Detect(); l != English && l != Vietnamese {
		t.Errorf("Detect() = %q, want en or vi", l)
	}
}
