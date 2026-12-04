package secret

import (
	"errors"
	"regexp"
	"sync"
)

// UseMemoryKeychain keeps the key of this process in memory instead of the
// login Keychain. Tests of other packages call it from TestMain, so running
// them on a Mac never adds a key to the real Keychain; elsewhere it changes
// nothing that is used.
func UseMemoryKeychain() {
	security = newMemoryKeychain().run
	keys.reset()
}

// memoryKeychain stands in for /usr/bin/security with an in-memory Keychain.
type memoryKeychain struct {
	mu     sync.Mutex
	items  map[string]string
	locked bool // Every call fails, as over SSH before unlocking.
	calls  int
}

var interactiveAdd = regexp.MustCompile(`^add-generic-password -a "([^"]*)" -s "([^"]*)" -w ([0-9a-f]+)\n$`)

func newMemoryKeychain() *memoryKeychain {
	return &memoryKeychain{items: map[string]string{}}
}

func (m *memoryKeychain) run(stdin []byte, args ...string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	if m.locked {
		return nil, &securityError{code: 36, msg: "User interaction is not allowed."}
	}
	switch {
	case len(args) == 1 && args[0] == "-i":
		match := interactiveAdd.FindSubmatch(stdin)
		if match == nil {
			return nil, nil // security -i reports problems only on stderr.
		}
		key := string(match[2]) + "/" + string(match[1])
		if _, ok := m.items[key]; !ok { // No -U: an existing item is kept.
			m.items[key] = string(match[3])
		}
		return nil, nil
	case len(args) >= 5 && args[0] == "find-generic-password":
		v, ok := m.items[args[4]+"/"+args[2]]
		if !ok {
			return nil, &securityError{code: securityNotFound, msg: "The specified item could not be found in the keychain."}
		}
		return []byte(v + "\n"), nil
	}
	return nil, errors.New("unexpected security call")
}
