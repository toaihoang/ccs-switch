package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseAndNewer(t *testing.T) {
	if v, ok := Parse("v1.9.0-11-g7a47dd3-dirty"); !ok || v != (Version{1, 9, 0, 11}) {
		t.Errorf("Parse(git describe) = %+v, %v", v, ok)
	}
	for _, bad := range []string{"dev", "7a47dd3", "", "v1.9", "1.9.0-beta"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("Parse(%q) succeeded, want false", bad)
		}
	}

	tests := []struct {
		latest, current string
		want            bool
	}{
		{"v1.10.0", "v1.9.0", true},
		{"v1.9.1", "v1.9.0-11-g7a47dd3-dirty", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.9.0", "v1.9.0", false},
		{"v1.9.0", "v1.9.0-11-g7a47dd3", false}, // A build after the tag is ahead of it.
		{"v1.8.0", "v1.9.0", false},
		{"v1.10.0", "dev", false},
		{"garbage", "v1.0.0", false},
	}
	for _, tt := range tests {
		if got := Newer(tt.latest, tt.current); got != tt.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", tt.latest, tt.current, got, tt.want)
		}
	}
}

// site serves a manifest and one executable, and answers anything else with
// an HTML page and status 200, like the real website. Like a CDN right after
// a release, it still serves the previous executable at its plain address.
func site(t *testing.T, manifest string, exe []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/download/latest.json":
			if manifest != "" {
				_, _ = w.Write([]byte(manifest))
				return
			}
		case "/download/windows-amd64/toa.exe":
			if r.URL.RawQuery == "" {
				_, _ = w.Write([]byte("MZ cached older toa"))
				return
			}
			_, _ = w.Write(exe)
			return
		}
		_, _ = w.Write([]byte("<!DOCTYPE html><html>home</html>"))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestLatestAndDownload(t *testing.T) {
	exe := []byte("MZ fake toa")
	sum := sha256.Sum256(exe)
	manifest := `{"version":"v1.10.0","files":[{"os":"windows","arch":"amd64","path":"/download/windows-amd64/toa.exe",` +
		`"size":11,"sha256":"` + hex.EncodeToString(sum[:]) + `"}]}`
	base := site(t, manifest, exe)

	rel, err := Latest(t.Context(), http.DefaultClient, base)
	if err != nil {
		t.Fatal(err)
	}
	if rel.Version != "v1.10.0" {
		t.Errorf("Version = %q", rel.Version)
	}
	f, ok := rel.FileFor("windows", "amd64")
	if !ok {
		t.Fatal("no windows/amd64 build found")
	}
	if _, ok := rel.FileFor("plan9", "386"); ok {
		t.Error("found a build that does not exist")
	}

	dir := t.TempDir()
	got, err := Download(t.Context(), http.DefaultClient, base, f, dir)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(got); !bytes.Equal(data, exe) || filepath.Base(got) != "toa.exe" {
		t.Errorf("downloaded %s = %q", got, data)
	}

	f.SHA256 = strings.Repeat("0", 64)
	if _, err := Download(t.Context(), http.DefaultClient, base, f, t.TempDir()); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("tampered download: err = %v, want a checksum error", err)
	}

	f.Path = "/download/../secret"
	if _, err := Download(t.Context(), http.DefaultClient, base, f, t.TempDir()); err == nil {
		t.Error("a path outside /download/ was accepted")
	}
}

func TestLatestRejectsTheHomePage(t *testing.T) {
	base := site(t, "", nil)
	if _, err := Latest(t.Context(), http.DefaultClient, base); !errors.Is(err, ErrNoManifest) {
		t.Errorf("err = %v, want ErrNoManifest", err)
	}
}

func TestBaseAndCache(t *testing.T) {
	if got := Base(func(string) string { return "" }); got != DefaultBase {
		t.Errorf("Base = %q", got)
	}
	if got := Base(func(string) string { return "https://mirror.example/ " }); got != "https://mirror.example" {
		t.Errorf("Base with override = %q", got)
	}

	file := filepath.Join(t.TempDir(), "sub", "update.json")
	if c := LoadCache(file); !c.CheckedAt.IsZero() {
		t.Errorf("missing cache = %+v", c)
	}
	want := Cache{CheckedAt: time.Date(2026, 12, 4, 1, 2, 3, 0, time.UTC), Latest: "v1.10.0"}
	if err := SaveCache(file, want); err != nil {
		t.Fatal(err)
	}
	if got := LoadCache(file); !got.CheckedAt.Equal(want.CheckedAt) || got.Latest != want.Latest {
		t.Errorf("LoadCache = %+v, want %+v", got, want)
	}
}
