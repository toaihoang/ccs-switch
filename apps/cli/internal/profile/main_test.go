package profile

import (
	"os"
	"testing"

	"toa/internal/secret"
)

// TestMain keeps the macOS key of saved logins in memory, so these tests never
// touch the real Keychain.
func TestMain(m *testing.M) {
	secret.UseMemoryKeychain()
	os.Exit(m.Run())
}
