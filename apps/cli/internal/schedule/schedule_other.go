//go:build !windows && !darwin

package schedule

func enable(exe string) error {
	lines, err := readCrontab()
	if err != nil {
		return err
	}
	return writeCrontab(append(withoutToa(lines), cronLine(exe)))
}

func disable() error             { return cronDisable() }
func enabled() (bool, error)     { return cronEnabled() }
func upgrade(string) error       { return nil }
func startedByOldSchedule() bool { return false }
