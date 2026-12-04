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

const (
	// taskName is in the root folder, where any user may create tasks. Task
	// Scheduler ignores case, so it also matches the task of toa v1.13.0,
	// "toa - renew saved logins", which is thus replaced.
	taskName = `\Toa - Renew Saved Logins`

	// toa v1.13.1 kept its task in a folder of its own.
	oldTaskFolder = `\Toa`
	oldTaskName   = oldTaskFolder + `\Renew Saved Logins`
)

// taskNames are every name toa has given its task.
var taskNames = []string{taskName, oldTaskName}

func enable(exe string) error {
	u, err := user.Current()
	if err != nil {
		return err
	}
	if err := removeTasks(); err != nil {
		return err
	}

	// The logon trigger is a bonus; some policies refuse it to non-admins.
	if err := createTask(taskName, taskXML(exe, u, true)); err == nil {
		return nil
	}
	return createTask(taskName, taskXML(exe, u, false))
}

func disable() error {
	return removeTasks()
}

// upgrade has nothing to do: enable already replaces the tasks of older toa.
func upgrade(string) error { return nil }

func startedByOldSchedule() bool { return false }

func enabled() (bool, error) {
	for _, name := range taskNames {
		ok, err := taskExists(name)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// removeTasks deletes the task under any name toa has used, and the folder of
// v1.13.1 along with its task.
func removeTasks() error {
	for _, name := range taskNames {
		ok, err := taskExists(name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		if err := schtasks("/Delete", "/TN", name, "/F"); err != nil {
			return err
		}
		if name == oldTaskName {
			removeOldFolder()
		}
	}
	return nil
}

func taskExists(name string) (bool, error) {
	if err := exec.Command("schtasks", "/Query", "/TN", name).Run(); err != nil { //nolint:gosec // G204: fixed program; names are constants.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return false, nil // The task does not exist.
		}
		return false, err
	}
	return true, nil
}

// removeOldFolder deletes the Toa folder, which schtasks cannot do; the Task
// Scheduler service refuses while the folder still holds a task, so nothing
// but an empty folder is ever removed. Best effort.
func removeOldFolder() {
	script := `try { $s = New-Object -ComObject Schedule.Service; $s.Connect(); ` +
		`$s.GetFolder('\').DeleteFolder('` + strings.TrimPrefix(oldTaskFolder, `\`) + `', 0) } catch {}`
	_ = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script).Run() //nolint:gosec // G204: fixed script.
}

func createTask(name, xmlText string) error {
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
	return schtasks("/Create", "/TN", name, "/XML", file, "/F")
}

func schtasks(args ...string) error {
	out, err := exec.Command("schtasks", args...).CombinedOutput() //nolint:gosec // G204: fixed program; arguments are built by this package.
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "0x80070005") || strings.Contains(strings.ToLower(msg), "access is denied") {
			return ErrAccessDenied
		}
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
//
// Its security descriptor gives the user full control: a task created from an
// elevated terminal otherwise belongs to the Administrators group, and 'toa
// schedule off' in an ordinary terminal is then refused.
func taskXML(exe string, u *user.User, atLogon bool) string {
	account := u.Username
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
    <Author>Toa</Author>` + securityDescriptor(u.Uid) + `
    <Description>Renews the Claude Code accounts saved in Toa, so the ones not in use stay signed in. Runs daily and after you sign in, without a window. Manage it with 'toa schedule'.</Description>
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

// securityDescriptor grants full control to the administrators, the system
// and the user with the given SID; it is left out without a usable SID.
func securityDescriptor(sid string) string {
	if !strings.HasPrefix(sid, "S-1-") || strings.ContainsAny(sid, "();<>&") {
		return ""
	}
	return `
    <SecurityDescriptor>D:(A;;FA;;;BA)(A;;FA;;;SY)(A;;FA;;;` + sid + `)</SecurityDescriptor>`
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
