//go:build !windows

package install

// integrateWithDesktop does nothing outside Windows: Linux desktops differ too
// much, and ~/.local/bin is the expected place for command-line tools.
func integrateWithDesktop(_, _, _ string) (startMenu, appsList bool) {
	return false, false
}

func removeDesktopIntegration() error {
	return nil
}
