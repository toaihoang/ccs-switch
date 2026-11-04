# ccs - Claude Code account switcher

English | [Tiếng Việt](README.vi.md)

`ccs` saves the logins of several Claude accounts and switches Claude Code (CLI and VS Code) between them instantly. One account is active at a time; settings, skills and memory stay shared.

## Installation

You need [Claude Code](https://claude.com/claude-code) installed first. No programming tools and no administrator rights are required.

### Windows

1. Get the file `ccs.exe` from the person who shared it with you.
2. Double-click `ccs.exe`.
   - If Windows shows **Windows protected your PC**, click **More info**, then **Run anyway**. Windows shows this for any program that is not code-signed.
3. Press **Enter** to install. ccs copies itself to `%LOCALAPPDATA%\Programs\ccs` and adds that folder to your `PATH`. If you are logged in to Claude Code, it also offers to save that account.
4. Open a **new** terminal window (PowerShell, Command Prompt or the VS Code terminal) and run:

   ```
   ccs login you@example.com
   ```

   Repeat for each account. From then on, run `ccs` to switch.

You can delete the downloaded `ccs.exe` after installing. To update, double-click the new `ccs.exe` and install again.

### Linux

```sh
chmod +x ccs
./ccs install    # copies ccs to ~/.local/bin
```

### Uninstalling

Run `ccs uninstall`. Your saved accounts stay in `~/.claude-switch` (`%USERPROFILE%\.claude-switch` on Windows); delete that folder to remove them as well.

## Adding accounts

Repeat for each account.

**Quick way:** run `ccs login <email>`. It opens the browser with the email pre-filled and, after you log in, saves a profile named after the email. The account that was active before is saved first.

**Manual way:**

1. In Claude Code, run `/login` with the account.
2. Run `ccs add` to save it under its email (for example `alice@example.com`), or `ccs add <name>` to choose a name.

## Usage

| Command | Description |
|---|---|
| `ccs` | Open the menu: type a number to switch, or press Enter to quit |
| `ccs alice@example.com` or `ccs alice` | Switch immediately (a unique prefix of the name is enough) |
| `ccs ls` | List saved accounts (`*` marks the active one) |
| `ccs current` | Show the active account |
| `ccs rm alice` | Delete a saved account |
| `ccs login [email]` | Log in to a new account through `claude auth login` and save it |
| `ccs logout` | Log out of the active account (`claude auth logout`) and delete its profile |
| `ccs install` | Install or update ccs for the current user (same as double-clicking `ccs.exe`) |
| `ccs uninstall` | Remove ccs; saved accounts are kept |
| `ccs lang [en\|vi\|auto]` | Show or change the display language |
| `ccs --help`, `ccs help <command>`, `ccs <command> -h` | Show general or per-command help |
| `ccs -v`, `ccs version` | Show the version |

Aliases: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`, `language` = `lang`.

After switching, start a new Claude Code session, or run **Developer: Reload Window** in VS Code.

## Language

ccs speaks English and Vietnamese. It picks the language in this order:

1. The `CCS_LANG` environment variable (`en` or `vi`), for one run or one machine.
2. The choice saved with `ccs lang vi` or `ccs lang en` (stored in `~/.claude-switch/config.json`).
3. The system language. On Windows, ccs uses Vietnamese when either the display language or the regional format is Vietnamese; on Linux it reads `LC_ALL`, `LC_MESSAGES` and `LANG`.
4. English.

Run `ccs lang` to see the current language and where it comes from, and `ccs lang auto` to follow the system again.

## How it works

- A Claude Code login consists of `~/.claude/.credentials.json` (tokens) and the `oauthAccount` key in `~/.claude.json` (email, organization). If `CLAUDE_CONFIG_DIR` is set, both live in that directory instead.
- `ccs add` copies both into `~/.claude-switch/profiles/<name>/`.
- `ccs <name>` first saves the active tokens back to their own profile (Claude Code rotates refresh tokens, so the saved copy must stay current), then writes the target profile. Only the `oauthAccount` key of `.claude.json` is replaced; all other keys are preserved. Every file is written atomically (temporary file plus rename).
- On first use, the original login is backed up to `~/.claude-switch/backup/`.
- `ccs login` and `ccs logout` run `claude auth login` and `claude auth logout` from the Claude Code CLI, which must be in `PATH`. Check the account in the browser before you click **Authorize**; if claude.ai is signed in to a different account, open the link in a private window.
- You do not need `ccs logout` before `ccs login`. Logging out may revoke the account's tokens, so `ccs logout` also deletes its profile; use it only to remove an account from the machine for good.

## Development

### Building

Requires [Go](https://go.dev/dl/) 1.24 or later (`winget install GoLang.Go` on Windows).

```powershell
.\scripts\check.ps1     # check, test and build bin\ccs.exe for this machine
.\scripts\release.ps1   # build dist\ for Windows and Linux (amd64, arm64) with SHA256SUMS.txt
```

Share `dist\windows-amd64\ccs.exe` with Windows users (`dist\windows-arm64\ccs.exe` for ARM devices). `-trimpath` in both scripts keeps local build paths out of the executables.

### Project layout

```
cmd/ccs/              Entry point: main() and the version set at build time with -ldflags
internal/
  cli/                Command line: argument parsing, help, tables, menu, commands and
                      the English/Vietnamese message catalogs (messages_en.go, messages_vi.go)
  profile/            Profile store in ~/.claude-switch (save, load, resolve, back up)
  claude/             Claude Code login files and 'claude auth ...' calls
  install/            Per-user install: copy the executable, edit the user PATH
  i18n/               Supported languages and system language detection
  config/             Settings file (~/.claude-switch/config.json)
  atomicfile/         Crash-safe file writes (temporary file plus rename)
scripts/check.ps1     gofmt -> go vet -> golangci-lint -> govulncheck -> go test -> build
scripts/release.ps1   Release binaries for Windows and Linux with checksums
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

- **Formatting:** `gofumpt` (a stricter `gofmt`) and `goimports`. Imports form two groups: standard library, then `claude-switch/...`.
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

The version comes from the latest git tag: run `git tag v1.5.0`, then `.\scripts\release.ps1`, and `ccs -v` prints `v1.5.0`.

## Limitations

- Windows and Linux only. macOS stores the tokens in the Keychain, which ccs does not support.
- The executables are not code-signed, so Windows SmartScreen warns on first run (see [Installation](#windows)).
- Saved tokens are plain files with the same protection as the original `.credentials.json`.
- A running Claude Code session keeps the previous token in memory and may write it back when it refreshes, so start a new session after switching.

## License

[MIT](../../LICENSE) © 2026 ToaiHV.
