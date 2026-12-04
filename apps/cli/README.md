# toa - Claude Code account switcher

English | [Tiếng Việt](README.vi.md)

`toa` saves the logins of several Claude accounts and switches Claude Code (CLI and VS Code) between them instantly. One account is active at a time; settings, skills and memory stay shared.

## Installation

You need [Claude Code](https://claude.com/claude-code) installed first. No programming tools and no administrator rights are required.

### Windows (no commands needed)

1. **Download and open** `toa.exe` by double-clicking it.
   If Windows shows **Windows protected your PC**, click **More info**, then **Run anyway**. Windows shows this for any program that is not code-signed.
2. **Press Enter** to install, then follow the questions in the same window:
   - If you are already logged in to Claude Code, press Enter to save that account.
   - Press Enter to add another account. Your browser opens; sign in with that account, click **Authorize** and come back to the window. Repeat for each account.
3. **Switch any time:** click the **Toa** icon next to the clock and pick an account, or open **Toa** from the Start menu, pick the account with the arrow keys and press Enter.

The installer copies toa to `%LOCALAPPDATA%\Programs\toa`, adds it to your `PATH`, creates the **Toa** Start menu shortcut and lists toa in **Settings > Apps**. You can delete the downloaded `toa.exe` afterwards. To update, double-click a newer `toa.exe` and install again.

### With one command (developers)

```powershell
# Windows, in PowerShell
irm https://toa-switch.pages.dev/install.ps1 | iex
```

```sh
# macOS and Linux
curl -fsSL https://toa-switch.pages.dev/install.sh | sh
```

The script picks the build for your CPU, verifies it against the published SHA-256 checksums (it stops without installing anything if they differ) and runs `toa install`. Read it first at [install.ps1](https://toa-switch.pages.dev/install.ps1) or [install.sh](https://toa-switch.pages.dev/install.sh) if you prefer.

On macOS, if `~/.local/bin` is not on your `PATH` yet (the Claude Code native installer usually adds it), run `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zprofile` and open a new terminal.

### macOS and Linux (manual)

```sh
chmod +x toa
xattr -d com.apple.quarantine toa   # macOS only, for a file downloaded in a browser
./toa install    # copies toa to ~/.local/bin
```

macOS blocks programs downloaded in a browser that Apple has not notarized; `xattr` removes that mark. The install command above does not need it.

### Uninstalling

On Windows, open **Settings > Apps**, find **Toa** and click **Uninstall**. Anywhere, you can also run `toa uninstall`. Your saved accounts stay in `~/.toa` (`%USERPROFILE%\.toa` on Windows); delete that folder to remove them as well.

## Adding accounts

Repeat for each account.

**Quick way:** run `toa login <email>`. It opens the browser with the email pre-filled and, after you log in, saves a profile named after the email. The account that was active before is saved first.

**Manual way:**

1. In Claude Code, run `/login` with the account.
2. Run `toa add` to save it under its email (for example `alice@example.com`), or `toa add <name>` to choose a name.

## Usage

| Command | Description |
|---|---|
| `toa` | Open the menu (also the **Toa** Start menu shortcut): ↑↓ to move, Enter to switch, type part of a name, email or label to filter, a digit to jump to that row, `+` to add an account, Esc to close. When input or output is not a terminal, it asks for a number instead (`A` adds an account) |
| `toa alice@example.com` or `toa alice` | Switch immediately (a unique prefix of the name is enough) |
| `toa ls` | One line per saved account: name, email, label, plan, 5-hour and weekly usage (`●` marks the active one); logins that need attention are listed below |
| `toa ls -l` | A detailed card per account, with reset times and login expiry |
| `toa ls --json` | The same as JSON for scripts: name, email, label, organization, plan, active, needs sign-in, login expiry and usage; never a token |
| `toa run [name] [-- command]` | Open Claude Code as another account in this terminal, next to the active one; without a name, the account in a `.toa` file |
| `toa refresh [name]` | Renew the saved logins now (toa also renews those about to expire on its own) |
| `toa label dev R1 Concepts` | Label an account, e.g. with the company that pays for it; shown on its card and in the status line (`--clear` removes it) |
| `toa rename dev@r1concepts.com work` | Give a saved account a shorter profile name, then switch with `toa work` |
| `toa current` | Show the active account |
| `toa rm alice` | Delete a saved account |
| `toa login [email]` | Log in to a new account through `claude auth login` and save it |
| `toa logout` | Log out of the active account (`claude auth logout`) and delete its profile |
| `toa install` | Install or update toa for the current user (same as double-clicking `toa.exe`) |
| `toa update` | Download the latest release from the website, verify its checksum and install it |
| `toa statusline on\|off` | Show the active account and its 5-hour and weekly usage in Claude Code's status line |
| `toa schedule [on\|off]` | Renew the saved logins in the background, even when you do not open toa for weeks |
| `toa tray [on\|off]` | Show toa in the Windows notification area: the account in use and its usage on hover, a click to switch |
| `toa doctor` | Check for an outdated or duplicate toa on PATH, logins that need signing in again, and other setup problems |
| `toa uninstall` | Remove toa; saved accounts are kept |
| `toa lang [en\|vi\|auto]` | Show or change the display language |
| `toa completion powershell\|bash\|zsh` | Print a Tab completion script: commands, saved profile names, emails, on/off and languages (see below) |
| `toa --help`, `toa help <command>`, `toa <command> -h` | Show general or per-command help |
| `toa -v`, `toa version` | Show the version |

Aliases: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`, `language` = `lang`, `renew` = `refresh`, `upgrade` = `update`, `tag` = `label`, `mv` = `rename`.

After switching, start a new Claude Code session, or run **Developer: Reload Window** in VS Code.

### Tab completion

Add one line to your shell's startup file, then open a new window:

| Shell | File | Line |
|---|---|---|
| PowerShell | the file `$PROFILE` names (create it if needed) | `toa completion powershell \| Out-String \| Invoke-Expression` |
| bash | `~/.bashrc` | `eval "$(toa completion bash)"` |
| zsh | `~/.zshrc`, after `compinit` | `source <(toa completion zsh)` |

Tab then completes commands, saved profile names (`toa use r<Tab>`), emails for `toa login`, `on`/`off`, languages and flags. The script asks `toa` on each Tab, so accounts added later are completed too. Windows PowerShell 5.1 does not complete a bare `-` or `--` for programs; type the first letter of the flag (`--j<Tab>`), or use PowerShell 7.

## Language

toa speaks English and Vietnamese. It picks the language in this order:

1. The `TOA_LANG` environment variable (`en` or `vi`), for one run or one machine.
2. The choice saved with `toa lang vi` or `toa lang en` (stored in `~/.toa/config.json`).
3. The system language. On Windows, toa uses Vietnamese when either the display language or the regional format is Vietnamese; on macOS and Linux it reads `LC_ALL`, `LC_MESSAGES` and `LANG`.
4. English.

Run `toa lang` to see the current language and where it comes from, and `toa lang auto` to follow the system again.

## How it works

- A Claude Code login consists of `~/.claude/.credentials.json` (tokens) and the `oauthAccount` key in `~/.claude.json` (email, organization). If `CLAUDE_CONFIG_DIR` is set, both live in that directory instead.
- On macOS, Claude Code keeps the tokens in the login Keychain instead, as the item `Claude Code-credentials` (with `CLAUDE_CONFIG_DIR` set, the name ends with the first 8 hex digits of the SHA-256 of that path). toa reads and writes that item with `/usr/bin/security`, passing the token on standard input so it does not appear in the process list. When the Keychain is locked, as over SSH, Claude Code and toa use `.credentials.json` instead.
- On Windows, the tokens toa saves in `~/.toa/profiles/<name>/credentials.json` are encrypted with DPAPI (`CryptProtectData`, tied to toa by an extra key): only your Windows account on this computer can decrypt them, so a copy of `~/.toa` is useless on another computer or to another user. The file stays JSON, `{"sealed":"dpapi","data":"..."}`.
- On macOS, they are encrypted with AES-256-GCM under a random key that toa keeps in your login Keychain, as the item `Toa saved logins` (`{"sealed":"keychain","data":"..."}`): without that key, which stays on this Mac, a copy of `~/.toa` is useless. toa creates the key the first time it saves a login, through `/usr/bin/security` with the key on standard input, and never replaces it, so two toa processes starting at once share one key. Deleting the item makes the saved logins unreadable; sign in to them again. When the Keychain is locked, as over SSH, toa keeps a login it saves unencrypted, as older versions did, and encrypts it later; reading saved logins then fails with a message to run `security unlock-keychain`. If background renewal, which runs from cron, cannot reach the Keychain, it records that in `~/.toa/renew.log` and the next `toa`, `toa ls` or `toa use` renews the logins instead.
- On both systems, logins saved by an older toa are encrypted the first time toa reads them, under the profile's lock, so a renewal running at the same moment is never overwritten. toa decrypts a token only to hand it to Claude Code when switching. An older toa cannot read encrypted logins, so do not go back to a version before 1.19.0 on Windows, or before 1.21.0 on macOS. `toa doctor` shows whether saved logins are encrypted and names any it cannot open, such as a `~/.toa` copied from another computer, which `toa ls` leaves out; sign in to those again.
- `toa add` copies both into `~/.toa/profiles/<name>/`.
- `toa <name>` first saves the active tokens back to their own profile (Claude Code rotates refresh tokens, so the saved copy must stay current), then writes the target profile. Only the `oauthAccount` key of `.claude.json` is replaced; all other keys are preserved. Every file is written atomically (temporary file plus rename).
- On first use, the original login is backed up to `~/.toa/backup/`.
- `toa login` and `toa logout` run `claude auth login` and `claude auth logout` from the Claude Code CLI, which must be in `PATH`. Check the account in the browser before you click **Authorize**; if claude.ai is signed in to a different account, open the link in a private window.
- Usage limits in `toa ls` come from the snapshot Claude Code caches in `.claude.json` for the signed-in account; toa makes no network requests for them. Each account keeps its last snapshot, so an account you have not used lately shows older numbers (the card says when they were updated), and a window whose reset time has passed shows 0%.
- Claude Code renews only the token of the active account. So that saved accounts stay signed in, toa renews their tokens itself: when you run `toa`, `toa ls` or `toa use`, every saved account other than the active one whose access token expires within the hour is renewed with the same OAuth request Claude Code makes (`platform.claude.com/v1/oauth/token`), and `toa refresh` renews them all on demand. The active account is never renewed by toa, because rotating its token would sign out the running Claude Code. A token the server refuses is marked, its card asks for `toa login <email>`, and listings stop retrying it. A lock file per profile keeps two toa processes from renewing the same token, and `toa use` and `toa run` wait for a renewal in progress before they hand the token to Claude Code, since that renewal rotates it. A renewal checks again under the lock that the account has not become the active one or been opened with `toa run` in the meantime. Set `TOA_NO_REFRESH=1` to turn renewal off.
- Background renewal runs `toa refresh --background` on a schedule, so accounts you rarely switch to stay signed in. It is turned on without asking: by setup, by `toa update`, and for people who updated with an older toa, by the first `toa`, `toa ls` or `toa use` of the installed copy. It is turned on once; `toa schedule off` turns it off for good (the choice is kept in `~/.toa/config.json`), and `toa schedule on` turns it back on. On Windows it creates the Task Scheduler task `Toa - Renew Saved Logins`, run daily and ten minutes after you sign in to Windows, through `conhost --headless` so no window appears, and caught up as soon as the computer is on if a run was missed. On macOS it adds the LaunchAgent `~/Library/LaunchAgents/app.toaswitch.toa.renew.plist`, run at 00:17 and 12:17, as soon as the Mac wakes if it slept through one, and when you sign in; it runs in your desktop session, where the Keychain that holds the key of the saved logins can be opened. toa 1.21 and earlier used a crontab line there, which cannot open the Keychain: the next `toa` replaces it with the LaunchAgent (macOS may ask once to let your terminal change the crontab; if you refuse, the line stays but does nothing). On Linux it adds the systemd user timer `toa-renew.timer` (with `toa-renew.service`, in `~/.config/systemd/user`), run at 00:17 and 12:17 and caught up as soon as the computer is on if a time was missed; while you are signed out your systemd user instance stops, unless lingering is on, and the timer catches up at the next sign-in. Where systemd is missing, as in WSL without systemd or in containers, it adds one crontab line instead, every 12 hours, marked `# toa: renew saved logins`; other crontab lines are left alone. The crontab line of toa 1.21 and earlier is replaced by the timer by the next `toa`. All of them run as you and need no administrator rights. The background run renews the same accounts as `toa ls`, prints nothing, and records its outcome in `~/.toa/renew.json` (shown by `toa schedule` and `toa doctor`) and failures in `~/.toa/renew.log`. `toa schedule off` and `toa uninstall` remove it.
- The tray icon (Windows) shows the toa logo next to the clock; Windows 11 first puts new icons under the ^ arrow, from where it can be dragged onto the taskbar. Its tooltip is the status line: the account in use, its session and weekly usage, and logins to sign in to again. Clicking it opens a menu of the saved accounts, the one in use checked, with their usage: choosing one runs `toa use` and shows the outcome as a notification; a refused login opens a console to sign in again. The menu also opens the toa menu in a console, turns starting with Windows on or off, and closes the icon. It reads files only and asks no server, so it uses no network and next to no memory. It is turned on without asking, like background renewal: by setup, by `toa update` (which also restarts a running icon on the new version), and once by the first `toa`, `toa ls` or `toa use` of an installed copy. Closing it from its menu keeps it closed until the next sign-in, or until you open **Toa** from the Start menu or run `toa`, which bring it back; `toa tray off` closes it for good and `toa tray on` brings it back. It starts at sign-in from the `Toa` value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, through `conhost --headless` so no window appears. `toa uninstall` closes it and removes that value.
- When the background run finds a login the server refuses, it shows one desktop notification naming the account and the `toa login` command to run: a Windows toast from "Toa", a macOS notification, or `notify-send` on Linux (where cron may lack access to the desktop session). On Windows the notification can be clicked: it opens a `toaswitch://login/<profile>` link, which toa registers for the current user (in `HKCU\Software\Classes\toaswitch`) to open a terminal that asks for confirmation, signs the account in again through the browser and switches back to the account in use. Several refused logins at once open the menu instead (`toaswitch://open`). Any web page can open such a link, so toa accepts only these two forms, a login only for a profile that is already saved, and always asks first. Refused logins are not tried again, so the notification is not repeated. Set `TOA_NO_NOTIFY=1` to turn it off; on Windows, Settings > System > Notifications > Toa can also turn it off.
- `toa run <name>` starts `claude` (or the command after `--`) with `CLAUDE_CONFIG_DIR` set to `~/.toa/run/<account UUID>`, so the account works next to the active one without switching it. On every start, `settings.json`, `CLAUDE.md` and the user MCP servers (`mcpServers` in `.claude.json`) are copied from the main Claude Code folder, and `skills`, `commands`, `agents`, `plugins`, `hooks` and `output-styles` are linked to it (directory junctions on Windows, which need no administrator rights; symbolic links elsewhere); the first start also copies `.claude.json` without the account, so Claude Code skips its first-run setup. The login, the session history and the per-project state stay the account's own. Without a name, toa reads the first word of the nearest `.toa` file in the current folder or a parent, so a project can name its account. Two Claude Code processes on one login would rotate each other's refresh token, so toa refuses `toa run` for the active account, a second `toa run` of the same account and `toa use` of an account open in a run (a marker file with the pid of toa tells, and one left by a closed terminal is taken over). Renewal skips an account open in a run; when the run ends, and on every `toa`, `toa ls` and background run, a token that Claude Code renewed in a run folder is saved back to the profile if it is newer. toa exits with the exit code of the command.
- `toa statusline on` sets `statusLine` in Claude Code's `settings.json` (in `~/.claude`, or in `CLAUDE_CONFIG_DIR`) to the installed toa and keeps every other setting. It never replaces a status line set up by another tool, and `toa statusline off` removes only its own. Claude Code then runs `toa statusline` while you work and passes the live 5-hour and weekly usage on standard input; the command only reads files, so it stays fast. The line also warns when the login expires within 7 days, when the account is not saved, and when saved logins need signing in again.
- `toa update` reads `/download/latest.json` from the website (`TOA_UPDATE_URL` overrides the address), downloads the build for this operating system and CPU, checks its size and SHA-256 against that manifest and installs it like `toa install`. `toa` and `toa ls` check for a new release at most once a day, waiting at most 2 seconds, and print one line when there is one; set `TOA_NO_UPDATE_CHECK=1` to turn this off. Development builds are never told to update.
- Claude reports a Pro or Max plan the same way whether a company or a person pays for it: as a one-person organization named after the email. toa therefore shows such accounts as **Individual plan**, and only Team and Enterprise accounts with the organization name. Use `toa label` to mark which accounts belong to which company; the label is kept in `label.txt` next to the profile, so renewing or syncing tokens never removes it.
- You do not need `toa logout` before `toa login`. Logging out may revoke the account's tokens, so `toa logout` also deletes its profile; use it only to remove an account from the machine for good.

## Development

### Building

Requires [Go](https://go.dev/dl/) 1.24 or later (`winget install GoLang.Go` on Windows).

```powershell
.\scripts\check.ps1     # check, test and build bin\toa.exe for this machine
.\scripts\release.ps1   # build dist\ for Windows, Linux and macOS (amd64, arm64) with SHA256SUMS.txt
```

Share `dist\windows-amd64\toa.exe` with Windows users (`dist\windows-arm64\toa.exe` for ARM devices). `-trimpath` in both scripts keeps local build paths out of the executables.

### Project layout

```
cmd/toa/              Entry point: main() and the version set at build time with -ldflags
internal/
  cli/                Command line: argument parsing, help, tables, menu, commands and
                      the English/Vietnamese message catalogs (messages_en.go, messages_vi.go)
  profile/            Profile store in ~/.toa (save, load, resolve, back up)
  claude/             Claude Code login files, settings.json, token renewal and 'claude auth ...' calls
  install/            Per-user install: copy the executable, edit the user PATH
  update/             Release manifest, verified download and version comparison for 'toa update'
  schedule/           Background renewal: Task Scheduler on Windows, LaunchAgent on macOS, systemd timer or crontab on Linux
  notify/             Desktop notifications: Windows toast, macOS Notification Center, notify-send
  link/               Folder links for 'toa run': directory junctions on Windows, symbolic links elsewhere
  proc/               Whether a process is still running, for the 'toa run' marker
  term/               Key-by-key terminal input and key decoding for the arrow-key menu
  tray/               Windows notification area icon, its menu and its start at sign-in
  secret/             Encryption of saved logins: DPAPI on Windows, a Keychain key on macOS
  i18n/               Supported languages and system language detection
  config/             Settings file (~/.toa/config.json)
  atomicfile/         Crash-safe file writes (temporary file plus rename)
scripts/check.ps1     gofmt -> go vet -> golangci-lint -> govulncheck -> go test -> build
scripts/release.ps1   Release binaries for Windows, Linux and macOS with checksums
.golangci.yml         Linter configuration
```

Dependencies point one way: `cli` -> `profile` / `install` -> `claude` / `atomicfile`. Packages under `internal/` cannot be imported by other modules.

To add a command, declare it in `internal/cli/commands.go` (help, argument checks and reserved names are generated from that table), implement a `cmdXxx` method in `internal/cli/actions.go`, and add a case to `runCommand` in `internal/cli/app.go`.

All user-facing text goes through `a.t(msgKey, args...)`. To add a text, declare a key in `internal/cli/messages.go` and add it to both `messages_en.go` and `messages_vi.go`. `TestCatalogsAreComplete` fails if a key is missing in either language or if a translation uses different format verbs than English. Errors from lower packages are typed (`profile.NotFoundError`, `claude.CommandError`, ...) so that `formatError` can translate them.

### Conventions

The code follows the common Go community guidelines:

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- [Google Go Style Guide](https://google.github.io/styleguide/go/)
- [Go Doc Comments](https://go.dev/doc/comment)

Key rules:

- **Formatting:** `gofumpt` (a stricter `gofmt`) and `goimports`. Imports form two groups: standard library, then `toa/...`.
- **Doc comments:** required on every exported identifier and every package. They are complete sentences that start with the identifier and end with a period.
- **Other comments:** only when they say something the code cannot: why, a constraint or an edge case. Never restate the name (`// hasHelpFlag reports whether args ask for help` adds nothing).
- **Errors:** lower-case strings without trailing punctuation, wrapped with `%w`, compared with `errors.Is`, sentinels named `ErrXxx`. Messages are capitalized only when printed (`formatError`).
- **Context:** functions that run external processes take `ctx context.Context` as the first parameter, so Ctrl+C cancels them.
- **Tests:** table-driven with `t.Run`, failure messages in the form `Func(input) = got, want want`, helpers call `t.Helper()`, and tests use `t.TempDir()` and `t.Context()`.
- **No mutable globals:** every dependency goes through the `App` struct.

### Tools

| Tool | Checks | Command |
|---|---|---|
| `gofmt` / `gofumpt` / `goimports` | Formatting and import order | `golangci-lint fmt` |
| `go vet` | Common mistakes (bad printf verbs, copied locks, ...) | `go vet ./...` |
| [golangci-lint](https://golangci-lint.run) | About 25 linters, including staticcheck, revive (golint), godot, godoclint, gocritic, gosec, errorlint and errname; configured in `.golangci.yml` | `golangci-lint run` |
| [govulncheck](https://go.dev/doc/security/vuln/) | Known vulnerabilities in the standard library and dependencies | `govulncheck ./...` |
| `go test` | Unit and end-to-end tests (temporary directories only; never touches the real login) | `go test ./...` |
| `go doc` | Doc comments as package users see them | `go doc -all ./internal/profile` |

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest   # once
go install golang.org/x/vuln/cmd/govulncheck@latest                        # once
.\scripts\check.ps1             # run every step above, then build
.\scripts\check.ps1 -Fix        # apply formatting first
.\scripts\check.ps1 -SkipBuild  # check only
```

Every `//nolint` directive must name the linter and give a reason (enforced by nolintlint).

### Releasing

The version comes from the latest git tag: run `git tag v1.5.0`, then `.\scripts\release.ps1`, and `toa -v` prints `v1.5.0`. Installed copies learn about a release from `/download/latest.json`, which `npm run deploy` publishes with the binaries.

## Limitations

- The macOS build is not notarized: install it with the `install.sh` command, or remove the quarantine mark as shown in [Installation](#macos-and-linux-manual).
- On macOS, a `CLAUDE_CONFIG_DIR` path with accented letters may name a different Keychain item than Claude Code expects (Claude Code normalizes the path to Unicode NFC first; toa does not).
- The executables are not code-signed, so Windows SmartScreen warns on first run (see [Installation](#windows)).
- On Linux, saved tokens are plain files with the same protection as the original `.credentials.json`. On Windows and macOS they are encrypted, but the logins Claude Code itself uses (`~/.claude/.credentials.json`, and the copies `toa run` gives it in `~/.toa/run`) stay plain, as Claude Code needs them, and so does the one-time copy in `~/.toa/backup`, kept so it can be restored by hand.
- Renewing rotates the refresh token, so if the same account is also signed in with the same saved token on another computer, that copy stops working. The renewal endpoint is not a documented API and may change; renewal then fails quietly and accounts behave as before.
- A running Claude Code session keeps the previous token in memory and may write it back when it refreshes, so start a new session after switching.

## License

[MIT](../../LICENSE) © 2026 TH Technology.
