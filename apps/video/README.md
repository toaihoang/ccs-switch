# toa intro video

A 53-second introduction to toa in English and Vietnamese, built as an HTML animation and rendered frame by frame into WebM videos for the landing page.

| File | Purpose |
|---|---|
| `src/index.html`, `src/video.css` | The seven scenes at 1920x1080 |
| `src/video.js` | Texts in both languages and the time-driven animation (`seek(t)`) |
| `scripts/record.mjs` | Renders 30 frames per second in Chrome and encodes them with ffmpeg |

## Preview

```powershell
npm run video:preview          # from the repository root; plays the English version in a loop
```

Add `?lang=vi` to the page URL for the Vietnamese version.

## Render

```powershell
npm run video:record           # writes apps/web/public/video/toa-intro-{en,vi}.webm and .jpg posters
```

Needs Google Chrome and an ffmpeg build with libvpx. The script uses the ffmpeg that Playwright installs under `%LOCALAPPDATA%\ms-playwright`, or the one set in the `FFMPEG` environment variable.

Each element declares when it appears (`data-in`, in milliseconds) and, optionally, when it leaves (`data-out`); typing uses `data-type` and `data-cps`. Because every frame is computed from its timestamp, renders are exact and repeatable.

To get an MP4 (for example for social networks), open the WebM in Clipchamp and export it.
