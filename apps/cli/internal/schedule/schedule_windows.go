//go:build windows

package schedule

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// taskName is in the root folder: a user without administrator rights may
// not be allowed to create task folders.
const taskName = "toa - renew saved logins"

func enable(exe string) error {
	u, err := user.Current()
	if err != nil {
		return err
	}

	// The logon trigger is a bonus; some policies refuse it to non-admins.
	err = createTask(taskXML(exe, u.Username, true))
	if err != nil {
		err = createTask(taskXML(exe, u.Username, false))
	}
	return err
}

func disable() error {
	on, err := enabled()
	if err != nil || !on {
		return err
	}
	return schtasks("/Delete", "/TN", taskName, "/F")
}

func enabled() (bool, error) {
	cmd := exec.Command("schtasks", "/Query", "/TN", taskName)
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return false, nil // The task does not exist.
		}
		return false, err
	}
	return true, nil
}

func createTask(xmlText string) error {
	dir, err := os.MkdirTemp("", "toa-task-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	// schtasks reads task XML as UTF-16 with a byte order mark.
	file := filepath.Join(dir, "task.xml")
	if err := os.WriteFile(file, utf16LE(xmlText), 0o600); err != nil {
		return err
	}
	return schtasks("/Create", "/TN", taskName, "/XML", file, "/F")
}

func schtasks(args ...string) error {
	out, err := exec.Command("schtasks", args...).CombinedOutput() //nolint:gosec // G204: fixed program; arguments are built by this package.
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("schtasks: %s", msg)
	}
	return nil
}

// taskXML runs toa through 'conhost --headless', so no console window opens,
// once a day and, if wanted, ten minutes after the user signs in. A run missed
// while the computer was off starts as soon as it is on again.
func taskXML(exe, account string, atLogon bool) string {
	esc := func(s string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	conhost := filepath.Join(os.Getenv("SystemRoot"), "System32", "conhost.exe")
	if os.Getenv("SystemRoot") == "" {
		conhost = "conhost.exe"
	}
	args := `--headless "` + exe + `" refresh ` + BackgroundFlag // Windows paths keep their backslashes.

	logon := ""
	if atLogon {
		logon = `
    <LogonTrigger>
      <UserId>` + esc(account) + `</UserId>
      <Delay>PT10M</Delay>
    </LogonTrigger>`
	}

	return `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Renews the Claude Code logins saved by toa, so accounts not in use stay signed in.</Description>
  </RegistrationInfo>
  <Triggers>
    <CalendarTrigger>
      <StartBoundary>2026-01-01T12:00:00</StartBoundary>
      <ScheduleByDay><DaysInterval>1</DaysInterval></ScheduleByDay>
    </CalendarTrigger>` + logon + `
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>` + esc(account) + `</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>true</RunOnlyIfNetworkAvailable>
    <ExecutionTimeLimit>PT5M</ExecutionTimeLimit>
    <Enabled>true</Enabled>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>` + esc(conhost) + `</Command>
      <Arguments>` + esc(args) + `</Arguments>
    </Exec>
  </Actions>
</Task>
`
}

func utf16LE(s string) []byte {
	units := utf16.Encode([]rune(s))
	buf := make([]byte, 2+2*len(units))
	buf[0], buf[1] = 0xFF, 0xFE
	for i, u := range units {
		binary.LittleEndian.PutUint16(buf[2+2*i:], u)
	}
	return buf
}
