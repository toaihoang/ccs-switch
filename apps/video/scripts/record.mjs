// Renders src/index.html frame by frame in Chrome and encodes WebM videos plus
// poster images into apps/web/public/video. Usage: npm run record [-- --fps 30]
import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { chromium } from 'playwright-core';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const out = join(root, '..', 'web', 'public', 'video');
const page = pathToFileURL(join(root, 'src', 'index.html')).href;
const fps = Number(process.argv[process.argv.indexOf('--fps') + 1]) || 30;
const posterAt = 15800; // The terminal with the account table.

function findFfmpeg() {
  if (process.env.FFMPEG) return process.env.FFMPEG;
  const dir = join(process.env.LOCALAPPDATA ?? '', 'ms-playwright');
  for (const entry of existsSync(dir) ? readdirSync(dir) : []) {
    const exe = join(dir, entry, 'ffmpeg-win64.exe');
    if (entry.startsWith('ffmpeg') && existsSync(exe)) return exe;
  }
  throw new Error('ffmpeg not found; set FFMPEG to an ffmpeg executable with libvpx');
}

function encoder(file) {
  // JPEG frames in, VP8 WebM out; high bitrate keeps small text sharp.
  const ffmpeg = spawn(findFfmpeg(), [
    '-y', '-loglevel', 'error',
    // Playwright's minimal ffmpeg knows the pipe protocol but not the "-" shorthand.
    '-f', 'image2pipe', '-c:v', 'mjpeg', '-framerate', String(fps), '-i', 'pipe:0',
    '-c:v', 'libvpx', '-b:v', '6M', '-qmin', '4', '-qmax', '24', '-deadline', 'good', '-cpu-used', '2',
    '-pix_fmt', 'yuv420p', '-an', file,
  ], { stdio: ['pipe', 'inherit', 'inherit'] });
  const done = new Promise((resolve, reject) =>
    ffmpeg.on('close', (code) => (code === 0 ? resolve() : reject(new Error(`ffmpeg exited with ${code}`)))));
  return { stdin: ffmpeg.stdin, done };
}

function write(stream, data) {
  return stream.write(data) ? Promise.resolve() : new Promise((resolve) => stream.once('drain', resolve));
}

mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ channel: 'chrome' });

for (const lang of ['en', 'vi']) {
  const tab = await browser.newPage({ viewport: { width: 1920, height: 1080 }, deviceScaleFactor: 1 });
  await tab.goto(`${page}?render&lang=${lang}`);
  const duration = await tab.evaluate(async () => {
    await window.TOA_VIDEO.ready;
    return window.TOA_VIDEO.duration;
  });

  const file = join(out, `toa-intro-${lang}.webm`);
  const { stdin, done } = encoder(file);
  const frames = Math.ceil((duration / 1000) * fps);
  const started = Date.now();

  for (let i = 0; i < frames; i++) {
    await tab.evaluate((t) => window.TOA_VIDEO.seek(t), (i * 1000) / fps);
    await write(stdin, await tab.screenshot({ type: 'jpeg', quality: 95 }));
    if (i % (fps * 5) === 0) process.stdout.write(`\r${lang}: ${Math.round((i / frames) * 100)}%`);
  }
  stdin.end();
  await done;

  await tab.evaluate((t) => window.TOA_VIDEO.seek(t), posterAt);
  await tab.screenshot({ type: 'jpeg', quality: 90, path: join(out, `toa-intro-${lang}.jpg`) });
  console.log(`\r${lang}: ${frames} frames in ${Math.round((Date.now() - started) / 1000)} s -> ${file}`);
  await tab.close();
}

await browser.close();
