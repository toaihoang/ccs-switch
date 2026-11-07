package claude

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"regexp"
	"testing"
)

// fakeSecurity stands in for /usr/bin/security with an in-memory Keychain.
type fakeSecurity struct {
	items map[string][]byte
	// ignoreStdin drops commands sent through security -i, as when a line is too long.
	ignoreStdin bool
	// locked fails every call, as over SSH.
	locked bool
	calls  [][]string
}

var interactiveAdd = regexp.MustCompile(`^add-generic-password -U -a "([^"]*)" -s "([^"]*)" -X ([0-9a-f]+)\n$`)

func useFakeSecurity(t *testing.T) *fakeSecurity {
	t.Helper()
	f := &fakeSecurity{items: map[string][]byte{}}
	saved := security
	security = f.run
	t.Cleanup(func() { security = saved })
	return f
}

func (f *fakeSecurity) run(stdin []byte, args ...string) ([]byte, error) {
	f.calls = append(f.calls, args)
	if f.locked {
		return nil, &securityError{code: 36, msg: "User interaction is not allowed."}
	}
	if len(args) == 1 && args[0] == "-i" {
		m := interactiveAdd.FindSubmatch(stdin)
		if f.ignoreStdin || m == nil {
			return nil, nil // security -i reports problems only on stderr.
		}
		args = []string{"add-generic-password", "-U", "-a", string(m[1]), "-s", string(m[2]), "-X", string(m[3])}
	}

	flags := map[string]string{}
	for i := 1; i+1 < len(args); i++ {
		switch args[i] {
		case "-a", "-s", "-X":
			flags[args[i]] = args[i+1]
			i++
		}
	}
	key := flags["-s"] + "/" + flags["-a"]

	switch args[0] {
	case "find-generic-password":
		data, ok := f.items[key]
		if !ok {
			return nil, &securityError{code: securityNotFound}
		}
		return append(bytes.Clone(data), '\n'), nil
	case "add-generic-password":
		data, err := hex.DecodeString(flags["-X"])
		if err != nil {
			return nil, &securityError{code: 1, msg: "bad hex"}
		}
		f.items[key] = data
		return nil, nil
	}
	return nil, &securityError{code: 2, msg: "unknown command"}
}

func keychainPaths(t *testing.T) Paths {
	t.Helper()
	p := tempPaths(t)
	p.Keychain = keychainFor("", "alice")
	return p
}

var testSession = Session{
	Credentials: []byte(`{"claudeAiOauth":{"refreshToken":"new"}}`),
	Account:     json.RawMessage(`{"accountUuid":"new","emailAddress":"new@example.com"}`),
}

func TestKeychainForMatchesClaudeCode(t *testing.T) {
	tests := []struct {
		configDir, want string
	}{
		{"", "Claude Code-credentials"},
		// The example published for CLAUDE_CONFIG_DIR=~/.claude, expanded by the shell.
		{"/Users/brunosaade/.claude", "Claude Code-credentials-b3e09d96"},
	}
	for _, tt := range tests {
		if got := keychainFor(tt.configDir, "alice").Service; got != tt.want {
			t.Errorf("keychainFor(%q).Service = %q, want %q", tt.configDir, got, tt.want)
		}
	}
}

func TestSessionLivesInKeychain(t *testing.T) {
	f := useFakeSecurity(t)
	p := keychainPaths(t)

	if err := WriteSession(p, testSession); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p.Credentials); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("credentials file was written next to the Keychain (err = %v)", err)
	}
	for _, call := range f.calls {
		for _, arg := range call {
			if bytes.Contains([]byte(arg), []byte(hex.EncodeToString(testSession.Credentials))) {
				t.Errorf("the token reached the command line: %q", call)
			}
		}
	}

	got, err := ReadSession(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Credentials, testSession.Credentials) {
		t.Errorf("Credentials = %s, want %s", got.Credentials, testSession.Credentials)
	}
}

func TestKeychainWriteRetriesOnCommandLine(t *testing.T) {
	f := useFakeSecurity(t)
	f.ignoreStdin = true
	p := keychainPaths(t)

	if err := WriteSession(p, testSession); err != nil {
		t.Fatal(err)
	}
	if got := f.items["Claude Code-credentials/alice"]; !bytes.Equal(got, testSession.Credentials) {
		t.Errorf("Keychain holds %s, want %s", got, testSession.Credentials)
	}
}

func TestLockedKeychainFallsBackToFile(t *testing.T) {
	f := useFakeSecurity(t)
	f.locked = true
	p := keychainPaths(t)

	if err := WriteSession(p, testSession); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSession(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Credentials, testSession.Credentials) {
		t.Errorf("Credentials = %s, want %s from the file", got.Credentials, testSession.Credentials)
	}
}

func TestReadCredentialsPrefersKeychain(t *testing.T) {
	f := useFakeSecurity(t)
	p := keychainPaths(t)

	if _, err := ReadCredentials(p); !errors.Is(err, ErrNotLoggedIn) {
		t.Fatalf("ReadCredentials() error = %v, want ErrNotLoggedIn", err)
	}

	if err := os.WriteFile(p.Credentials, []byte(`{"stale":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f.items["Claude Code-credentials/alice"] = []byte(`{"live":true}`)
	got, err := ReadCredentials(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"live":true}` {
		t.Errorf("ReadCredentials() = %s, want the Keychain item", got)
	}
}

func TestDecodeSecret(t *testing.T) {
	data := []byte(`{"a":1}`)
	if got := decodeSecret([]byte(hex.EncodeToString(data))); !bytes.Equal(got, data) {
		t.Errorf("decodeSecret(hex) = %s, want %s", got, data)
	}
	if got := decodeSecret(data); !bytes.Equal(got, data) {
		t.Errorf("decodeSecret(data) = %s, want it unchanged", got)
	}
}
