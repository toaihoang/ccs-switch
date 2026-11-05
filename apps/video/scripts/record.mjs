// Renders src/index.html frame by frame in Chrome and encodes WebM videos with
// background music plus poster images into apps/web/public/video.
// Usage: npm run record [-- --fps 30] [-- --music track.mp3 | --no-music]
import { spawn } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { chromium } from 'playwright-core';
import { opusWebm } from './webm.mjs';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const out = join(root, '..', 'web', 'public', 'video');
const page = pathToFileURL(join(root, 'src', 'index.html')).href;
const option = (name) => (process.argv.includes(name) ? process.argv[process.argv.indexOf(name) + 1] : undefined);
const fps = Number(option('--fps')) || 30;
const musicFile = option('--music');
const withMusic = !process.argv.includes('--no-music');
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

function encoder(file, audio) {
  // JPEG frames in, VP8 WebM out; high bitrate keeps small text sharp.
  // The audio is already Opus, so it is copied as is.
  const audioArgs = audio ? ['-i', audio, '-map', '0:v', '-map', '1:a', '-c:a', 'copy'] : ['-an'];
  const ffmpeg = spawn(findFfmpeg(), [
    '-y', '-loglevel', 'error',
    // Playwright's minimal ffmpeg knows the pipe protocol but not the "-" shorthand.
    '-f', 'image2pipe', '-c:v', 'mjpeg', '-framerate', String(fps), '-i', 'pipe:0',
    ...audioArgs,
    '-c:v', 'libvpx', '-b:v', '6M', '-qmin', '4', '-qmax', '24', '-deadline', 'good', '-cpu-used', '2',
    '-pix_fmt', 'yuv420p', file,
  ], { stdio: ['pipe', 'inherit', 'inherit'] });
  const done = new Promise((resolve, reject) =>
    ffmpeg.on('close', (code) => (code === 0 ? resolve() : reject(new Error(`ffmpeg exited with ${code}`)))));
  return { stdin: ffmpeg.stdin, done };
}

function write(stream, data) {
  return stream.write(data) ? Promise.resolve() : new Promise((resolve) => stream.once('drain', resolve));
}

// Runs in the page: renders the music (or decodes the given track) and encodes it with WebCodecs.
async function encodeMusic(track) {
  const music = window.TOA_MUSIC;
  const buffer = track
    ? await music.fromFile(Uint8Array.from(atob(track), (c) => c.charCodeAt(0)).buffer)
    : await music.render(48000);

  const packets = [];
  let description = null;
  let failure = null;
  const encoder = new AudioEncoder({
    output: (chunk, meta) => {
      const data = new Uint8Array(chunk.byteLength);
      chunk.copyTo(data);
      packets.push({ timestamp: chunk.timestamp, data });
      const d = meta?.decoderConfig?.description;
      if (d) description = ArrayBuffer.isView(d) ? new Uint8Array(d.buffer, d.byteOffset, d.byteLength).slice() : new Uint8Array(d).slice();
    },
    error: (e) => (failure = e),
  });
  encoder.configure({ codec: 'opus', sampleRate: buffer.sampleRate, numberOfChannels: 2, bitrate: 192000 });

  const step = 4800;
  for (let i = 0; i < buffer.length; i += step) {
    const frames = Math.min(step, buffer.length - i);
    const planar = new Float32Array(frames * 2);
    planar.set(buffer.getChannelData(0).subarray(i, i + frames), 0);
    planar.set(buffer.getChannelData(1).subarray(i, i + frames), frames);
    const data = new AudioData({
      format: 'f32-planar', sampleRate: buffer.sampleRate, numberOfFrames: frames, numberOfChannels: 2,
      timestamp: Math.round((i / buffer.sampleRate) * 1e6), data: planar,
    });
    encoder.encode(data);
    data.close();
  }
  await encoder.flush();
  if (failure) throw failure;

  const base64 = (bytes) => {
    let s = '';
    for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000));
    return btoa(s);
  };
  return {
    description: description && base64(description),
    packets: packets.map((p) => ({ timestamp: p.timestamp, data: base64(p.data) })),
    durationMs: buffer.duration * 1000,
  };
}

async function renderMusic(browser) {
  const tab = await browser.newPage();
  await tab.goto(`${page}?render`);
  const track = musicFile ? readFileSync(resolve(musicFile)).toString('base64') : null;
  const encoded = await tab.evaluate(encodeMusic, track);
  await tab.close();

  const file = join(tmpdir(), `toa-music-${process.pid}.webm`);
  writeFileSync(file, opusWebm({
    packets: encoded.packets.map((p) => ({ timestamp: p.timestamp, data: Buffer.from(p.data, 'base64') })),
    codecPrivate: encoded.description && Buffer.from(encoded.description, 'base64'),
    durationMs: encoded.durationMs,
  }));
  console.log(`music: ${musicFile ?? 'built-in track'}, ${(encoded.durationMs / 1000).toFixed(1)} s`);
  return file;
}

mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ channel: 'chrome' });
const audio = withMusic ? await renderMusic(browser) : null;

for (const lang of ['en', 'vi']) {
  const tab = await browser.newPage({ viewport: { width: 1920, height: 1080 }, deviceScaleFactor: 1 });
  await tab.goto(`${page}?render&lang=${lang}`);
  const duration = await tab.evaluate(async () => {
    await window.TOA_VIDEO.ready;
    return window.TOA_VIDEO.duration;
  });

  const file = join(out, `toa-intro-${lang}.webm`);
  const { stdin, done } = encoder(file, audio);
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
if (audio) rmSync(audio, { force: true });
