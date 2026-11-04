package config

import (
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.json")

	got, err := Load(path)
	if err != nil || got != (Config{}) {
		t.Fatalf("Load(missing) = %+v, %v; want zero Config, nil", got, err)
	}

	want := Config{Language: "vi"}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != want {
		t.Errorf("Load() = %+v, %v; want %+v, nil", got, err, want)
	}
}
