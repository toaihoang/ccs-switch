package schedule

import (
	"path/filepath"
	"testing"
	"time"
)

func TestRunRoundTrip(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sub", "renew.json")
	if r := LoadRun(file); !r.At.IsZero() {
		t.Errorf("missing file gave %+v", r)
	}

	want := Run{At: time.Now().Truncate(time.Second), Renewed: []string{"a"}, Revoked: []string{"b"}}
	if err := SaveRun(file, want); err != nil {
		t.Fatal(err)
	}
	got := LoadRun(file)
	if !got.At.Equal(want.At) || len(got.Renewed) != 1 || got.Revoked[0] != "b" || got.Failed != nil {
		t.Errorf("LoadRun = %+v, want %+v", got, want)
	}
}
