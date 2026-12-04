package claude

import (
	"os"
	"strings"
	"testing"
)

func TestStatusLineRoundTripKeepsOtherSettings(t *testing.T) {
	p := tempPaths(t)

	if _, set, err := ReadStatusLine(p); err != nil || set {
		t.Fatalf("ReadStatusLine on a missing file = set %v, err %v; want unset", set, err)
	}

	// The settings folder does not exist yet: it is created.
	if err := SetStatusLine(p, "toa statusline"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.Settings, []byte(`{"theme":"dark","statusLine":{"type":"command","command":"toa statusline"}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := SetStatusLine(p, "C:/Programs/toa/toa.exe statusline"); err != nil {
		t.Fatal(err)
	}
	s, set, err := ReadStatusLine(p)
	if err != nil || !set || s.Command != "C:/Programs/toa/toa.exe statusline" || s.Type != "command" {
		t.Fatalf("ReadStatusLine = %+v, set %v, err %v", s, set, err)
	}

	if err := RemoveStatusLine(p); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(p.Settings)
	if strings.Contains(string(data), "statusLine") || !strings.Contains(string(data), `"theme": "dark"`) {
		t.Errorf("after RemoveStatusLine: %s", data)
	}
}

func TestStatusLineIsToa(t *testing.T) {
	tests := map[string]bool{
		"toa statusline": true,
		"C:/Users/A/AppData/Local/Programs/toa/toa.exe statusline": true,
		`"C:/Program Files/toa/toa.exe" statusline`:                true,
		"/home/a/.local/bin/toa statusline":                        true,
		"toa ls":                                                   false,
		"ccstatusline":                                             false,
		"node ~/.claude/statusline.js":                             false,
		"notoa statusline":                                         false,
	}
	for cmd, want := range tests {
		if got := (StatusLine{Command: cmd}).IsToa(); got != want {
			t.Errorf("IsToa(%q) = %v, want %v", cmd, got, want)
		}
	}
}
