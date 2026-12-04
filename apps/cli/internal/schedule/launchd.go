package schedule

import (
	"bytes"
	"encoding/xml"
	"path/filepath"
)

// The macOS LaunchAgent. It runs in the user's desktop session, where the
// login Keychain that holds the key of the saved logins can be opened; a cron
// job cannot open it. launchd also runs a time missed while the Mac slept as
// soon as it wakes, and the agent runs once more at each sign-in.
const (
	agentLabel = "app.toaswitch.toa.renew"

	// schedulerEnv is set by the LaunchAgent, so a background run can tell
	// it apart from a crontab line left by an older toa.
	schedulerEnv = "TOA_SCHEDULER"
	launchdName  = "launchd"
)

// agentPath is where the LaunchAgent of the user with this home lives.
func agentPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", agentLabel+".plist")
}

// agentPlist runs exe at 00:17 and 12:17, at a minute few other jobs use, and
// at sign-in, quietly and at low priority.
func agentPlist(exe string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + agentLabel + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>`)
	_ = xml.EscapeText(&b, []byte(exe))
	b.WriteString(`</string>
		<string>refresh</string>
		<string>` + BackgroundFlag + `</string>
	</array>
	<key>EnvironmentVariables</key>
	<dict>
		<key>` + schedulerEnv + `</key>
		<string>` + launchdName + `</string>
	</dict>
	<key>StartCalendarInterval</key>
	<array>
		<dict>
			<key>Hour</key>
			<integer>0</integer>
			<key>Minute</key>
			<integer>17</integer>
		</dict>
		<dict>
			<key>Hour</key>
			<integer>12</integer>
			<key>Minute</key>
			<integer>17</integer>
		</dict>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Background</string>
	<key>LowPriorityIO</key>
	<true/>
	<key>StandardOutPath</key>
	<string>/dev/null</string>
	<key>StandardErrorPath</key>
	<string>/dev/null</string>
</dict>
</plist>
`)
	return b.Bytes()
}
