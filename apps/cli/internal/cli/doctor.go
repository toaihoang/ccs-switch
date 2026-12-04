package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"toa/internal/claude"
	"toa/internal/secret"
	"toa/internal/update"
)

const doctorNetTimeout = 5 * time.Second

type severity int

const (
	sevOK severity = iota
	sevInfo
	sevWarn
	sevFail
)

// finding is one line of the report, with optional detail lines and a hint.
type finding struct {
	sev    severity
	text   string
	detail []string
	hint   string
}

func (a *App) cmdDoctor(ctx context.Context) error {
	checks := []func(context.Context) []finding{
		a.checkExecutables,
		a.checkUpdate,
		a.checkClaudeCode,
		a.checkLogin,
		a.checkProfiles,
		a.checkSealing,
		a.checkStatusLine,
		a.checkSchedule,
	}

	a.writeln(a.style(styleBold, a.t(msgDoctorTitle)))
	problems := 0
	for _, check := range checks {
		for _, f := range check(ctx) {
			a.printFinding(f)
			if f.sev == sevFail {
				problems++
			}
		}
	}

	a.writeln()
	if problems > 0 {
		return errors.New(a.t(msgErrDoctorProblems, problems))
	}
	a.writeln(a.t(msgDoctorAllGood))
	return nil
}

func (a *App) printFinding(f finding) {
	marks := map[severity]string{
		sevOK:   a.style(styleGreen, "✓"),
		sevInfo: a.style(styleDim, "i"),
		sevWarn: a.style(styleYellow, "!"),
		sevFail: a.style(styleRed, "✗"),
	}
	a.writeln(marks[f.sev] + " " + f.text)
	for _, d := range f.detail {
		a.writeln("    " + d)
	}
	if f.hint != "" {
		a.writeln("  " + a.style(styleDim, "→ ") + f.hint)
	}
}

// checkExecutables catches the setups that make a user run an old toa: an
// installed copy older than this one, or several copies on PATH.
func (a *App) checkExecutables(ctx context.Context) []finding {
	self := a.selfExe()
	out := []finding{{sev: sevOK, text: a.t(msgDoctorVersion, a.version, self)}}

	if installed := a.installedExe(); installed != "" {
		_, statErr := os.Stat(installed)
		switch {
		case statErr != nil:
			out = append(out, finding{sev: sevWarn, text: a.t(msgDoctorNotInstalled), hint: a.t(msgDoctorHintInstall)})
		case !sameFile(installed, self):
			if v := a.exeVersion(ctx, installed); v != "" && v != a.version {
				f := finding{sev: sevWarn, text: a.t(msgDoctorInstalledDiffers, installed, v, a.version)}
				f.hint = a.t(msgDoctorHintInstall)
				if update.Newer(v, a.version) {
					f.hint = a.t(msgDoctorHintUseInstalled)
				}
				out = append(out, f)
			}
		}
	}

	if copies := a.toaOnPath(); len(copies) > 1 {
		f := finding{sev: sevWarn, text: a.t(msgDoctorManyOnPath, len(copies)), hint: a.t(msgDoctorHintPath)}
		for i, c := range copies {
			line := c
			if v := a.exeVersion(ctx, c); v != "" {
				line += "  (" + v + ")"
			}
			f.detail = append(f.detail, a.style(styleDim, string(rune('1'+i))+".")+" "+line)
		}
		out = append(out, f)
	}
	return out
}

func (a *App) checkUpdate(ctx context.Context) []finding {
	if _, ok := update.Parse(a.version); !ok {
		return []finding{{sev: sevInfo, text: a.t(msgDoctorDevBuild)}}
	}
	ctx, cancel := context.WithTimeout(ctx, doctorNetTimeout)
	defer cancel()
	rel, err := a.latestRelease(ctx)
	if err != nil {
		return []finding{{sev: sevInfo, text: a.t(msgDoctorUpdateUnknown, err)}}
	}
	a.saveUpdateCache(rel.Version)
	if update.Newer(rel.Version, a.version) {
		return []finding{{sev: sevWarn, text: a.t(msgDoctorUpdateAvailable, rel.Version), hint: "toa update"}}
	}
	return []finding{{sev: sevOK, text: a.t(msgDoctorUpToDate)}}
}

func (a *App) checkClaudeCode(ctx context.Context) []finding {
	var out []finding
	if !a.hasClaudeCLI() {
		out = append(out, finding{sev: sevFail, text: a.t(msgDoctorNoClaude), hint: claudeCodeURL})
	} else {
		out = append(out, finding{sev: sevOK, text: a.t(msgDoctorClaudeFound)})
	}
	if dir := a.getenv("CLAUDE_CONFIG_DIR"); dir != "" {
		out = append(out, finding{sev: sevInfo, text: a.t(msgDoctorConfigDir, dir)})
	}
	if a.isRunning(ctx) {
		out = append(out, finding{sev: sevInfo, text: a.t(msgDoctorClaudeRunning)})
	}
	return out
}

func (a *App) checkLogin(context.Context) []finding {
	live, err := claude.ReadSession(a.paths)
	switch {
	case errors.Is(err, claude.ErrNotLoggedIn):
		return []finding{{sev: sevWarn, text: a.t(msgDoctorNotLoggedIn), hint: "toa login <email>"}}
	case err != nil:
		return []finding{{sev: sevFail, text: a.formatError(err)}}
	}

	acct := live.AccountInfo()
	if name, ok := a.store.FindByUUID(acct.UUID); ok {
		return []finding{{sev: sevOK, text: a.t(msgDoctorLoggedIn, name)}}
	}
	return []finding{{sev: sevWarn, text: a.t(msgDoctorLiveNotSaved, acct.Email), hint: "toa add"}}
}

// checkSealing tells how saved logins are protected, and names those that
// cannot be opened, which toa then leaves out of every list.
func (a *App) checkSealing(context.Context) []finding {
	var out []finding
	for _, name := range a.store.Unreadable() {
		out = append(out, finding{sev: sevWarn, text: a.t(msgDoctorUnreadable, name), hint: "toa login <email>"})
	}
	switch {
	case errors.Is(secret.Check(), secret.ErrKeychainLocked):
		out = append(out, finding{sev: sevWarn, text: a.t(msgDoctorKeychainLocked), hint: "security unlock-keychain"})
	case !secret.Supported:
		out = append(out, finding{sev: sevInfo, text: a.t(msgDoctorNotSealed)})
	case runtime.GOOS == "darwin":
		out = append(out, finding{sev: sevOK, text: a.t(msgDoctorSealedKeychain)})
	default:
		out = append(out, finding{sev: sevOK, text: a.t(msgDoctorSealed)})
	}
	return out
}

func (a *App) checkProfiles(context.Context) []finding {
	list, err := a.store.List()
	if err != nil {
		return []finding{{sev: sevFail, text: a.formatError(err)}}
	}
	if len(list) == 0 {
		return []finding{{sev: sevWarn, text: a.t(msgNoAccounts)}}
	}

	active := a.activeUUID()
	now := time.Now()
	var out []finding
	for i := range list {
		p := &list[i]
		exp := p.Token.RefreshExpires
		switch {
		case p.Revoked:
			out = append(out, finding{sev: sevFail, text: a.t(msgDoctorRevoked, p.Name), hint: "toa login " + p.Account.Email})
		case p.Account.UUID != active && !exp.IsZero() && exp.Sub(now) < loginWarnAhead:
			out = append(out, finding{sev: sevWarn, text: a.t(msgDoctorExpiring, p.Name, a.expiryOf(exp, now)), hint: "toa refresh " + p.Name})
		}
	}

	if a.refreshToken == nil {
		out = append(out, finding{sev: sevInfo, text: a.t(msgDoctorRenewalOff, noRefreshEnv)})
	}
	if len(out) == 0 || (len(out) == 1 && out[0].sev == sevInfo) {
		out = append([]finding{{sev: sevOK, text: a.t(msgDoctorProfilesOK, len(list))}}, out...)
	}
	return out
}

func (a *App) checkStatusLine(context.Context) []finding {
	cur, set, err := claude.ReadStatusLine(a.paths)
	switch {
	case err != nil:
		return []finding{{sev: sevWarn, text: a.formatError(err)}}
	case !set:
		return []finding{{sev: sevInfo, text: a.t(msgDoctorStatusLineOff), hint: "toa statusline on"}}
	case !cur.IsToa():
		return []finding{{sev: sevInfo, text: a.t(msgDoctorStatusLineOther, cur.Command)}}
	}

	exe := strings.Trim(strings.TrimSuffix(strings.TrimSpace(cur.Command), statusLineArg), `"' `)
	if strings.ContainsAny(exe, `/\`) {
		if _, err := os.Stat(filepath.FromSlash(exe)); err != nil {
			return []finding{{sev: sevFail, text: a.t(msgDoctorStatusLineBroken, exe), hint: "toa statusline on"}}
		}
	}
	return []finding{{sev: sevOK, text: a.t(msgDoctorStatusLineOn)}}
}

func (a *App) selfExe() string {
	exe, err := os.Executable()
	if err != nil {
		return "toa"
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}

// findToaOnPath lists every toa executable on PATH, in the order the shell
// tries them; the first one is what 'toa' runs.
func findToaOnPath() []string {
	name := "toa"
	if runtime.GOOS == "windows" {
		name = "toa.exe"
	}

	var found []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, name)
		info, err := os.Stat(p) //nolint:gosec // G703: PATH entries are the user's own folders, only checked for a file.
		if err != nil || info.IsDir() {
			continue
		}
		duplicate := false
		for _, f := range found {
			duplicate = duplicate || sameFile(f, p)
		}
		if !duplicate {
			found = append(found, p)
		}
	}
	return found
}

// versionOf runs "<exe> version" and returns the version it prints, or "".
func versionOf(ctx context.Context, exe string) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, exe, "version").Output()
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(bytes.TrimSpace(out)))
	if len(fields) == 2 && fields[0] == "toa" {
		return fields[1]
	}
	return ""
}

func sameFile(x, y string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Clean(x), filepath.Clean(y))
	}
	return filepath.Clean(x) == filepath.Clean(y)
}
