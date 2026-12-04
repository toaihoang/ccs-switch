# toa monorepo

`toa` switches Claude Code (CLI and VS Code) between saved Claude accounts, from a command, an arrow-key menu or the Windows notification area. It renews saved logins in the background, shows each account's usage, encrypts saved logins on Windows and can run a second account next to the active one. This repository holds the tool, its website and its intro video.

Source: <https://github.com/toaihoang/ccs-switch> · Issues: <https://github.com/toaihoang/ccs-switch/issues>

toa is an independent tool. It is not affiliated with, endorsed by or supported by Anthropic.

| Project | Path | Stack | Docs |
|---|---|---|---|
| CLI | [`apps/cli`](apps/cli) | Go 1.24+ | [README](apps/cli/README.md) · [Tiếng Việt](apps/cli/README.vi.md) |
| Landing page | [`apps/web`](apps/web) | Astro 7, Cloudflare Pages | [README](apps/web/README.md) |
| Intro video | [`apps/video`](apps/video) | HTML animation and Web Audio music rendered with Chrome + ffmpeg | [README](apps/video/README.md) |

## Requirements

- [Go](https://go.dev/dl/) 1.24 or later
- [Node.js](https://nodejs.org/) 22.23.4 or later (npm workspaces)
- Windows PowerShell for the build scripts

## Common tasks

Run from the repository root:

```powershell
npm install            # once: installs the web dependencies
npm run cli:check      # format, vet, lint, test and build the CLI (apps/cli/bin/toa.exe)
npm run web:dev        # landing page at http://localhost:4321 (uses the last CLI release build)
npm run build          # build CLI release binaries, then the landing page that serves them
npm run deploy         # build everything and deploy the landing page to Cloudflare Pages
npm run video:preview  # play the intro video in the browser (add ?lang=vi for Vietnamese)
npm run video:record   # render the intro videos into apps/web/public/video
```

## Releasing

1. Tag the version: `git tag v1.7.0`.
2. Run `npm run deploy`. The CLI binaries are built with that version, copied into the site under `/download/`, and published together with the page.

## License

[MIT](LICENSE) © 2026 TH Technology. You may use, modify and distribute toa, including commercially, as long as the copyright and license notice are kept. The software comes without warranty.
