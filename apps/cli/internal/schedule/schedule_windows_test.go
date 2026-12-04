//go:build windows

package schedule

import (
	"os/user"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestTaskXML(t *testing.T) {
	u := &user.User{Username: `PC\A & B`, Uid: "S-1-5-21-1-2-3-1001"}
	x := taskXML(`C:\Users\A & B\toa.exe`, u, true)
	for _, want := range []string{
		`conhost.exe</Command>`,
		`<Arguments>--headless &#34;C:\Users\A &amp; B\toa.exe&#34; refresh --background</Arguments>`,
		`<UserId>PC\A &amp; B</UserId>`,
		`<LogonTrigger>`,
		`<Author>Toa</Author>`,
		`<SecurityDescriptor>D:(A;;FA;;;BA)(A;;FA;;;SY)(A;;FA;;;S-1-5-21-1-2-3-1001)</SecurityDescriptor>`,
		`<StartWhenAvailable>true</StartWhenAvailable>`,
	} {
		if !strings.Contains(x, want) {
			t.Errorf("task XML is missing %q:\n%s", want, x)
		}
	}
	x = taskXML(`C:\toa.exe`, &user.User{Username: "u", Uid: "S-1-5)(A;;FA;;;WD"}, false)
	if strings.Contains(x, "LogonTrigger") {
		t.Error("logon trigger present although not asked for")
	}
	if strings.Contains(x, "SecurityDescriptor") {
		t.Error("an odd SID made it into the security descriptor")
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
