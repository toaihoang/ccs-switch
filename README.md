# ccs - Claude Code account switcher

`ccs` saves the logins of several Claude accounts and switches Claude Code (CLI and VS Code) between them instantly. One account is active at a time; settings, skills and memory stay shared.

## Installation

Requires [Go](https://go.dev/dl/) 1.24 or later (`winget install GoLang.Go` on Windows).

```powershell
cd <ccs source directory>
.\scripts\check.ps1          # check, test and build bin\ccs.exe
```

Or build manually:

```powershell
go build -trimpath -ldflags "-s -w -X main.version=1.3.0" -o bin\ccs.exe .\cmd\ccs
```

Add the `bin` directory to your user `PATH` to run `ccs` from anywhere. `-trimpath` keeps local build paths out of the executable.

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
| `ccs --help`, `ccs help <command>`, `ccs <command> -h` | Show general or per-command help |
| `ccs -v`, `ccs version` | Show the version |

Aliases: `list` = `ls`, `whoami` = `current`, `save` = `add`, `remove` = `rm`.

After switching, start a new Claude Code session, or run **Developer: Reload Window** in VS Code.

## How it works

- A Claude Code login consists of `~/.claude/.credentials.json` (tokens) and the `oauthAccount` key in `~/.claude.json` (email, organization). If `CLAUDE_CONFIG_DIR` is set, both live in that directory instead.
- `ccs add` copies both into `~/.claude-switch/profiles/<name>/`.
- `ccs <name>` first saves the active tokens back to their own profile (Claude Code rotates refresh tokens, so the saved copy must stay current), then writes the target profile. Only the `oauthAccount` key of `.claude.json` is replaced; all other keys are preserved. Every file is written atomically (temporary file plus rename).
- On first use, the original login is backed up to `~/.claude-switch/backup/`.
- `ccs login` and `ccs logout` run `claude auth login` and `claude auth logout` from the Claude Code CLI, which must be in `PATH`. Check the account in the browser before you click **Authorize**; if claude.ai is signed in to a different account, open the link in a private window.
- You do not need `ccs logout` before `ccs login`. Logging out may revoke the account's tokens, so `ccs logout` also deletes its profile; use it only to remove an account from the machine for good.

## Development

### Project layout

```
cmd/ccs/              Entry point: main() and the version set at build time with -ldflags
internal/
  cli/                Command line: argument parsing, help, tables, menu and commands
  profile/            Profile store in ~/.claude-switch (save, load, resolve, back up)
  claude/             Claude Code login files and 'claude auth ...' calls
  atomicfile/         Crash-safe file writes (temporary file plus rename)
scripts/check.ps1     gofmt -> go vet -> golangci-lint -> govulncheck -> go test -> build
.golangci.yml         Linter configuration
```

Dependencies point one way: `cli` -> `profile` -> `claude` -> `atomicfile`. Packages under `internal/` cannot be imported by other modules.

To add a command, declare it in `internal/cli/commands.go` (help, argument checks and reserved names are generated from that table), implement a `cmdXxx` method in `internal/cli/actions.go`, and add a case to `runCommand` in `internal/cli/app.go`.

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

The version comes from the latest git tag: run `git tag v1.4.0`, then `.\scripts\check.ps1`, and `ccs -v` prints `v1.4.0`.

## Limitations

- Windows and Linux only. macOS stores the tokens in the Keychain, which ccs does not support.
- Saved tokens are plain files with the same protection as the original `.credentials.json`.
- A running Claude Code session keeps the previous token in memory and may write it back when it refreshes, so start a new session after switching.
