//go:build !windows

package schedule

import "testing"

func TestCronLine(t *testing.T) {
	got := cronLine("/home/o'neil/bin/toa")
	want := `17 */12 * * * '/home/o'\''neil/bin/toa' refresh --background >/dev/null 2>&1 # toa: renew saved logins`
	if got != want {
		t.Errorf("cronLine = %q, want %q", got, want)
	}

	lines := []string{"0 1 * * * backup", got}
	if kept := withoutToa(lines); len(kept) != 1 || kept[0] != "0 1 * * * backup" {
		t.Errorf("withoutToa = %q", kept)
	}
}
