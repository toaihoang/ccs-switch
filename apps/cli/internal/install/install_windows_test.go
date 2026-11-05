//go:build windows

package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddPathEntry(t *testing.T) {
	tests := []struct {
		name        string
		list        string
		want        string
		wantChanged bool
	}{
		{"empty", "", `C:\toa`, true},
		{"append", `C:\a;%USERPROFILE%\bin`, `C:\a;%USERPROFILE%\bin;C:\toa`, true},
		{"present", `C:\a;C:\toa`, `C:\a;C:\toa`, false},
		{"different case", `C:\a;c:\TOA`, `C:\a;c:\TOA`, false},
		{"trailing backslash", `C:\toa\;C:\a`, `C:\toa\;C:\a`, false},
		{"drops empty entries", `C:\a;;C:\b;`, `C:\a;C:\b;C:\toa`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed := addPathEntry(tt.list, `C:\toa`)
			if got != tt.want || changed != tt.wantChanged {
				t.Errorf("addPathEntry(%q) = %q, %v; want %q, %v", tt.list, got, changed, tt.want, tt.wantChanged)
			}
		})
	}
}

func TestRemovePathEntry(t *testing.T) {
	tests := []struct {
		name        string
		list        string
		want        string
		wantChanged bool
	}{
		{"absent", `C:\a;C:\b`, `C:\a;C:\b`, false},
		{"only entry", `C:\toa`, "", true},
		{"middle", `C:\a;c:\TOA\;%USERPROFILE%\bin`, `C:\a;%USERPROFILE%\bin`, true},
		{"duplicates", `C:\toa;C:\a;C:\toa`, `C:\a`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, changed := removePathEntry(tt.list, `C:\toa`)
			if got != tt.want || changed != tt.wantChanged {
				t.Errorf("removePathEntry(%q) = %q, %v; want %q, %v", tt.list, got, changed, tt.want, tt.wantChanged)
			}
		})
	}
}

func TestCopyExeReplacesExistingFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "new.exe")
	dst := filepath.Join(dir, "toa.exe")
	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := copyExe(src, dst); err != nil {
		t.Fatalf("copyExe() error = %v", err)
	}
	if got, _ := os.ReadFile(dst); string(got) != "new" {
		t.Errorf("dst content = %q, want %q", got, "new")
	}
	if _, err := os.Stat(dst + ".old"); !os.IsNotExist(err) {
		t.Errorf("%s.old was not cleaned up (err = %v)", dst, err)
	}
}
