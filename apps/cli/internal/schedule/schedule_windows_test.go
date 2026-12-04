//go:build windows

package schedule

import (
	"strings"
	"testing"
	"unicode/utf16"
)

func TestTaskXML(t *testing.T) {
	x := taskXML(`C:\Users\A & B\toa.exe`, `PC\A & B`, true)
	for _, want := range []string{
		`conhost.exe</Command>`,
		`<Arguments>--headless &#34;C:\Users\A &amp; B\toa.exe&#34; refresh --background</Arguments>`,
		`<UserId>PC\A &amp; B</UserId>`,
		`<LogonTrigger>`,
		`<StartWhenAvailable>true</StartWhenAvailable>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("task XML is missing %q:\n%s", want, x)
		}
	}
	if strings.Contains(taskXML(`C:\toa.exe`, "u", false), "LogonTrigger") {
		t.Error("logon trigger present although not asked for")
	}
}

func TestUTF16LE(t *testing.T) {
	b := utf16LE("aĐ")
	if b[0] != 0xFF || b[1] != 0xFE {
		t.Fatalf("no byte order mark: % x", b[:2])
	}
	units := make([]uint16, (len(b)-2)/2)
	for i := range units {
		units[i] = uint16(b[2+2*i]) | uint16(b[3+2*i])<<8
	}
	if got := string(utf16.Decode(units)); got != "aĐ" {
		t.Errorf("decoded %q", got)
	}
}
