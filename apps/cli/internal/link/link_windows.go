//go:build windows

package link

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// junctionScript creates every junction in one PowerShell start, reading the
// paths from the environment, one per line, link then target.
const junctionScript = `$ErrorActionPreference = 'Stop'
$p = $env:TOA_LINKS -split "` + "`n" + `"
for ($i = 0; $i + 1 -lt $p.Count; $i += 2) { New-Item -ItemType Junction -Path $p[$i] -Target $p[$i + 1] | Out-Null }
`

func dirs(pairs []Pair) error {
	lines := make([]string, 0, 2*len(pairs))
	for _, p := range pairs {
		lines = append(lines, p.Link, p.Target)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", junctionScript)
	cmd.Env = append(os.Environ(), "TOA_LINKS="+strings.Join(lines, "\n"))
	if out, err := cmd.CombinedOutput(); err != nil {
		if msg := strings.TrimSpace(string(out)); msg != "" {
			return errors.New("junction: " + msg)
		}
		return err
	}
	return nil
}
