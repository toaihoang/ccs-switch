package link

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDirs(t *testing.T) {
	root := t.TempDir()
	var pairs []Pair
	for _, name := range []string{"skills", "my plugins"} {
		target := filepath.Join(root, "src", name)
		if err := os.MkdirAll(target, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(target, "a.txt"), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, Pair{Link: filepath.Join(root, "dst", name), Target: target})
	}
	if err := os.MkdirAll(filepath.Join(root, "dst"), 0o700); err != nil {
		t.Fatal(err)
	}

	if err := Dirs(pairs); err != nil {
		t.Fatal(err)
	}
	for _, p := range pairs {
		data, err := os.ReadFile(filepath.Join(p.Link, "a.txt"))
		if err != nil || string(data) != filepath.Base(p.Target) {
			t.Errorf("%s: read %q, %v", p.Link, data, err)
		}
	}

	// Writing through the link reaches the folder itself.
	if err := os.WriteFile(filepath.Join(pairs[0].Link, "b.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(pairs[0].Target, "b.txt")); err != nil {
		t.Error("a file written through the link is not in the folder:", err)
	}
}
