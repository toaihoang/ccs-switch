package schedule

import (
	"encoding/xml"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentPlist(t *testing.T) {
	exe := "/Users/o'neil & co/<bin>/toa"
	plist := agentPlist(exe)

	// It must be well-formed XML, with the path escaped.
	dec := xml.NewDecoder(strings.NewReader(string(plist)))
	var texts []string
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() != "EOF" {
				t.Fatalf("the plist is not valid XML: %v\n%s", err, plist)
			}
			break
		}
		if c, ok := tok.(xml.CharData); ok {
			if s := strings.TrimSpace(string(c)); s != "" {
				texts = append(texts, s)
			}
		}
	}
	got := strings.Join(texts, "|")
	for _, want := range []string{
		"Label|" + agentLabel,
		"ProgramArguments|" + exe + "|refresh|" + BackgroundFlag,
		schedulerEnv + "|" + launchdName,
		"Hour|0|Minute|17", "Hour|12|Minute|17",
		"RunAtLoad",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the plist is missing %q; its text is %s", want, got)
		}
	}
	if !strings.Contains(string(plist), "<true/>") {
		t.Error("RunAtLoad is not true")
	}
}

func TestAgentPath(t *testing.T) {
	got := agentPath(filepath.FromSlash("/Users/alice"))
	want := filepath.FromSlash("/Users/alice/Library/LaunchAgents/" + agentLabel + ".plist")
	if got != want {
		t.Errorf("agentPath = %q, want %q", got, want)
	}
}
