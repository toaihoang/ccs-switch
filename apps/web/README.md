# toa landing page

Static site built with [Astro](https://astro.build) and hosted on [Cloudflare Pages](https://pages.cloudflare.com). English lives at `/`, Vietnamese at `/vi/`.

## Development

```powershell
npm run dev        # http://localhost:4321
npm run build      # writes dist/
npm run preview    # serves dist/ locally
```

`dev` and `build` first run `scripts/sync-release.mjs`, which copies the CLI binaries from `apps/cli/dist` into `public/download/` and writes `src/data/release.json` (version, sizes, SHA-256). Build the binaries before that with `apps/cli/scripts/release.ps1` (or `npm run cli:release` from the root).

## Content

All text is in `src/i18n/ui.ts`, typed so that both languages must provide the same fields. Inline `code` spans in the texts are rendered as `<code>`.

| File | Purpose |
|---|---|
| `src/components/Landing.astro` | Page sections |
| `src/components/Terminal.astro` | Terminal mock-up, drawn with the same table layout as the CLI |
| `src/layouts/Base.astro` | `<head>`, header, language switch and suggestion banner, footer |
| `public/_headers` | Security headers; forces downloads under `/download/` |
| `src/install/install.ps1`, `install.sh` | One-line installers served at `/install.ps1` and `/install.sh`; `__BASE__` is replaced with the site URL at build time |
| `functions/download/[[path]].ts` | Counts executable downloads in D1 (see [Download statistics](#download-statistics)) |

## Deployment

The site is deployed with Wrangler as a direct upload; Cloudflare does not need Go because the binaries are built locally.

```powershell
npx wrangler login     # once, opens the browser
npm run deploy         # build and upload to the Pages project "toa-switch"
```

The first deploy creates the project and prints its `*.pages.dev` URL.

## Page analytics

Set `webAnalyticsToken` in `src/i18n/ui.ts` to the site token from Cloudflare Web Analytics (**Analytics & Logs** > **Web Analytics** > **Add a site**, hostname `toa-switch.pages.dev`), then deploy. Production builds then load Cloudflare's cookieless beacon, which reports page views, referrers, countries and load times to the Web Analytics dashboard. The token is public by design. Leave it empty to turn analytics off.

## Download statistics

A Pages Function on `/download/*` serves each file unchanged and, for the toa executables, adds one row to the D1 database `toa-downloads` (binding `DB` in `wrangler.toml`). Each row holds only the time, platform, site version, channel (browser, PowerShell one-liner, or curl/wget), Cloudflare's country code and the host of the linking page. No IP address or full user agent is stored. Bots, `HEAD` requests, partial downloads that do not start at byte 0 and `SHA256SUMS.txt` are not counted.

```powershell
npm run stats              # totals, per day, platform, channel, version, country, referrer, latest 10
npm run db:migrate         # apply new files in migrations/ to the production database
```

To try it locally, apply the schema with `npx wrangler d1 migrations apply toa-downloads --local`, run `npx wrangler pages dev dist`, download a file from `http://localhost:8788/download/...`, then run `npm run stats -- --local`.

### Custom domain

1. Add the domain to Cloudflare (its DNS must be managed by Cloudflare).
2. In the Cloudflare dashboard: **Workers & Pages** → **toa-switch** → **Custom domains** → **Set up a custom domain**.
3. Rebuild with the new URL so canonical and hreflang links point to it:

   ```powershell
   $env:SITE_URL = "https://toa.example.com"; npm run deploy
   ```
