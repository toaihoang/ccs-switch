package schedule

import (
	"path/filepath"
	"strings"
)

// The Linux systemd user timer. Unlike cron it is on nearly every desktop
// Linux, and with Persistent=true it runs a time missed while the computer
// slept or was off as soon as it can. Without lingering, the user's systemd
// stops when they sign out; the timer then catches up at the next sign-in.
const (
	timerName   = "toa-renew.timer"
	serviceName = "toa-renew.service"
	systemdName = "systemd" // The value of schedulerEnv in the service.
)

// unitDir is where systemd looks for the user's own units.
func unitDir(home, xdgConfig string) string {
	if xdgConfig == "" {
		xdgConfig = filepath.Join(home, ".config")
	}
	return filepath.Join(xdgConfig, "systemd", "user")
}

// serviceUnit runs exe once, quietly and at low priority.
func serviceUnit(exe string) string {
	return `[Unit]
Description=Renew the saved logins of toa

[Service]
Type=oneshot
ExecStart=` + systemdQuote(exe) + ` refresh ` + BackgroundFlag + `
Environment=` + schedulerEnv + `=` + systemdName + `
StandardOutput=null
StandardError=null
Nice=10
IOSchedulingClass=idle
`
}

// timerUnit runs the service at 00:17 and 12:17, at a minute few other jobs
// use, and catches up on a missed time.
func timerUnit() string {
	return `[Unit]
Description=Renew the saved logins of toa every 12 hours

[Timer]
OnCalendar=*-*-* 00,12:17:00
Persistent=true

[Install]
WantedBy=timers.target
`
}

// systemdQuote quotes a path for ExecStart: systemd expands % and $ itself,
// so they are doubled, and a quoted word takes C-style escapes.
func systemdQuote(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(s)
	return `"` + s + `"`
}
