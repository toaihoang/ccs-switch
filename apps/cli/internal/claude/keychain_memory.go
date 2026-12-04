package claude

import (
	"bytes"
	"encoding/hex"
	"regexp"
	"sync"
)

// UseMemoryKeychain keeps the Claude Code logins of this process in memory
// instead of the login Keychain. Tests of other packages call it from
// TestMain, so running them on a Mac never adds items to the real Keychain;
// elsewhere it changes nothing that is used.
func UseMemoryKeychain() {
	security = newMemorySecurity().run
}

// memorySecurity stands in for /usr/bin/security with an in-memory Keychain.
type memorySecurity struct {
	mu    sync.Mutex
	items map[string][]byte
	// ignoreStdin drops commands sent through security -i, as when a line is too long.
	ignoreStdin bool
	// locked fails every call, as over SSH.
	locked bool
	calls  [][]string
}

var interactiveAdd = regexp.MustCompile(`^add-generic-password -U -a "([^"]*)" -s "([^"]*)" -X ([0-9a-f]+)\n$`)

func newMemorySecurity() *memorySecurity {
	return &memorySecurity{items: map[string][]byte{}}
}

func (f *memorySecurity) run(stdin []byte, args ...string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
