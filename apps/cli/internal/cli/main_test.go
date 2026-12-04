package cli

import (
	"os"
	"testing"

	"toa/internal/claude"
	"toa/internal/secret"
)

// TestMain keeps the macOS Keychain items of these tests in memory: the key of
// saved logins and the Claude Code logins of 'toa run'. The tests never touch
// the real Keychain.
func TestMain(m *testing.M) {
	secret.UseMemoryKeychain()
	claude.UseMemoryKeychain()
	os.Exit(m.Run())
}
