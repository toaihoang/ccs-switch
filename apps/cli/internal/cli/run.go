package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"toa/internal/atomicfile"
	"toa/internal/claude"
	"toa/internal/link"
	"toa/internal/proc"
)

const (
	// runDirName holds one Claude Code config folder per account, named after
	// the account UUID so that renaming a profile keeps its folder.
	runDirName = "run"
	// runLockFile in a run folder holds the pid of the toa waiting on it.
	runLockFile = ".toa-run"
	// toaFile names the account of a project: its first word that is not a
	// comment is a profile name or email.
	toaFile = ".toa"
)

// sharedFiles are copied from the main Claude Code folder on every start, so
// edits there are picked up; sharedDirs are linked, so they are the same
// folders. Everything else, including the login and the history, is kept
// apart per account.
var (
	sharedFiles = []string{"settings.json", "CLAUDE.md"}
	sharedDirs  = []string{"skills", "commands", "agents", "plugins", "hooks", "output-styles"}
	// sharedConfigKeys are the keys of .claude.json kept in step: user MCP
	// servers.
	sharedConfigKeys = []string{"mcpServers"}
)

// exitCodeError ends toa with the exit code of the command it ran, silently:
// that command has already said what went wrong.
type exitCodeError struct{ code int }

func (e *exitCodeError) Error() string { return "exit status " + strconv.Itoa(e.code) }

// cmdRun starts Claude Code, or the command after "--", as another account
// than the active one, in a config folder of its own.
func (a *App) cmdRun(ctx context.Context, args []string) error {
	input, command, err := a.splitRunArgs(args)
	if err != nil {
		return err
	}
	if input == "" {
		if input, err = a.projectAccount(); err != nil {
			return err
		}
	}
	name, err := a.store.Resolve(input)
	if err != nil {
		return err
	}

	a.captureLive()
	target, err := a.store.Load(name)
	if err != nil {
		return err
	}
	acct := target.AccountInfo()
	active := a.activeUUID()
	if acct.UUID != "" && acct.UUID == active {
		return errors.New(a.t(msgErrRunActive, name))
	}
	if a.store.IsRevoked(name) {
		return errors.New(a.t(msgErrRunRevoked, name, acct.Email))
	}

	dir := a.runDir(acct.UUID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	unlock, err := lockRun(dir)
	if err != nil {
		if errors.Is(err, errRunBusy) {
			return errors.New(a.t(msgErrRunBusy, name))
		}
		return err
	}
	defer unlock()

	if err := a.fillRunDir(ctx, name, dir); err != nil {
		return err
	}

	if activeName, ok := a.store.FindByUUID(active); ok {
		a.writeln(a.t(msgRunStarting, command[0], name, activeName))
	} else {
		a.writeln(a.t(msgRunStartingAlone, command[0], name))
	}
	code, runErr := a.launch(command, append(os.Environ(), "CLAUDE_CONFIG_DIR="+dir))

	// Claude Code renews the token while it runs; keep the newest one.
	a.syncRunBack(name, dir)
	if runErr != nil {
		return errors.New(a.t(msgErrRunStart, command[0], runErr))
	}
	if code != 0 {
		return &exitCodeError{code: code}
	}
	return nil
}

// fillRunDir prepares the run folder under the profile's lock, so a renewal
// by another toa that began before the folder was marked as in use cannot
// rotate the token just written there. Renewals after that skip the account.
func (a *App) fillRunDir(ctx context.Context, name, dir string) error {
	unlock, err := a.waitLock(ctx, name)
	if err != nil {
		return err
	}
	defer unlock()

	// The folder may hold a newer token than the profile from the last run.
	a.syncRunBack(name, dir)
	target, err := a.store.Load(name)
	if err != nil {
		return err
	}
	return a.prepareRunDir(dir, target)
}

// splitRunArgs reads "[name] [-- command ...]".
func (a *App) splitRunArgs(args []string) (name string, command []string, err error) {
	if len(args) > 0 && args[0] != "--" {
		name, args = args[0], args[1:]
	}
	switch {
	case len(args) == 0:
		return name, []string{"claude"}, nil
	case args[0] == "--" && len(args) > 1:
		return name, args[1:], nil
	}
	c, _ := findCommand("run")
	return "", nil, errors.New(a.t(msgErrWrongArgs, a.usageLine(c), c.Name))
}

// projectAccount reads the account from the nearest .toa file, looking in the
// current folder and then in each parent.
func (a *App) projectAccount() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		path := filepath.Join(dir, toaFile)
		if data, err := os.ReadFile(path); err == nil {
			if name := firstWord(data); name != "" {
				return name, nil
			}
			return "", errors.New(a.t(msgErrToaFileEmpty, path))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New(a.t(msgErrRunWhich))
		}
		dir = parent
	}
}

func firstWord(data []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return strings.Fields(line)[0]
	}
	return ""
}

func (a *App) runDir(uuid string) string {
	return filepath.Join(a.store.Root(), runDirName, uuid)
}

// prepareRunDir fills a run folder: the shared settings and the login of the
// account.
func (a *App) prepareRunDir(dir string, target claude.Session) error {
	mainDir := filepath.Dir(a.paths.Settings)
	paths := claude.PathsIn(dir)

	if err := claude.SeedConfig(a.paths.Config, paths.Config); err != nil {
		return err
	}
	if err := claude.CopyConfigKeys(a.paths.Config, paths.Config, sharedConfigKeys...); err != nil {
		return err
	}
	for _, name := range sharedFiles {
		data, err := os.ReadFile(filepath.Join(mainDir, name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if err := atomicfile.Write(filepath.Join(dir, name), data, 0o600); err != nil {
			return err
		}
	}

	var pairs []link.Pair
	for _, name := range sharedDirs {
		target := filepath.Join(mainDir, name)
		at := filepath.Join(dir, name)
		if info, err := os.Stat(target); err != nil || !info.IsDir() {
			continue
		}
		if _, err := os.Lstat(at); err == nil {
			continue // Linked before, or made by Claude Code: leave it.
		}
		pairs = append(pairs, link.Pair{Link: at, Target: target})
	}
	if err := link.Dirs(pairs); err != nil {
		return err
	}

	return claude.WriteSession(paths, target)
}

// syncRunBack saves the token of a run folder into its profile when it is
// newer, as Claude Code renews it during a run. A folder signed in to another
// account, through /login inside the run, is left alone.
func (a *App) syncRunBack(name, dir string) {
	sess, err := claude.ReadSession(claude.PathsIn(dir))
	if err != nil {
		return
	}
	saved, err := a.store.Load(name)
	if err != nil || sess.AccountInfo().UUID != saved.AccountInfo().UUID || bytes.Equal(sess.Credentials, saved.Credentials) {
		return
	}
	if sess.TokenInfo().AccessExpires.Before(saved.TokenInfo().AccessExpires) {
		return
	}
	_ = a.store.SaveCredentials(name, sess.Credentials)
}

// captureRuns brings back the tokens renewed in run folders, like
// captureLive does for the active account.
func (a *App) captureRuns() {
	list, err := a.store.List()
	if err != nil {
		return
	}
	for i := range list {
		dir := a.runDir(list[i].Account.UUID)
		if list[i].Account.UUID == "" {
			continue
		}
		if _, err := os.Stat(dir); err == nil {
			a.syncRunBack(list[i].Name, dir)
		}
	}
}

// running reports whether the account is open with 'toa run' right now.
func (a *App) running(uuid string) bool {
	if uuid == "" {
		return false
	}
	return runLocked(filepath.Join(a.runDir(uuid), runLockFile))
}

var errRunBusy = errors.New("already running")

// lockRun marks a run folder as in use by this process. A marker whose
// process is gone, after a closed terminal, is taken over.
func lockRun(dir string) (func(), error) {
	path := filepath.Join(dir, runLockFile)
	for range 2 {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			_, werr := fmt.Fprint(f, os.Getpid())
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				_ = os.Remove(path)
				return nil, werr
			}
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if runLocked(path) {
			return nil, errRunBusy
		}
		_ = os.Remove(path)
	}
	return nil, errRunBusy
}

func runLocked(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	return err == nil && proc.Alive(pid)
}

// launchCommand runs command attached to this terminal and returns its exit
// code. Ctrl+C reaches the command; toa ignores it (see Main) and waits, so
// it can save the renewed token afterwards.
func launchCommand(command, env []string) (int, error) {
	path, err := exec.LookPath(command[0])
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(path, command[1:]...) //nolint:gosec // G204: the user's own command.
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	if err != nil {
		return 0, err
	}
	return 0, nil
}
