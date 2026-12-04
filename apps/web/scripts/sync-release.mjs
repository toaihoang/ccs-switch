// Copies the toa release binaries from apps/cli/dist into public/download and
// writes src/data/release.json, which the page uses for version, sizes and checksums.
// Build the binaries first with apps/cli/scripts/release.ps1.
import { execSync } from 'node:child_process';
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const web = join(dirname(fileURLToPath(import.meta.url)), '..');
const cliDist = join(web, '..', 'cli', 'dist');
const sums = join(cliDist, 'SHA256SUMS.txt');
const downloads = join(web, 'public', 'download');
const dataFile = join(web, 'src', 'data', 'release.json');

if (!existsSync(sums)) {
  console.error(`Missing ${sums}.\nBuild the binaries first: apps/cli/scripts/release.ps1`);
  process.exit(1);
}

function releaseVersion() {
  try {
    return execSync('git describe --tags --abbrev=0', { cwd: web, encoding: 'utf8' }).trim();
  } catch {
    return 'dev';
  }
}

rmSync(downloads, { recursive: true, force: true });

const files = readFileSync(sums, 'utf8')
  .split(/\r?\n/)
  .filter(Boolean)
  .map((line) => {
    const [sha256, path] = line.split(/\s+/);
    const [platform] = path.split('/');
    const [os, arch] = platform.split('-');
    const target = join(downloads, path);

    mkdirSync(dirname(target), { recursive: true });
    copyFileSync(join(cliDist, path), target);
    return { os, arch, path: `/download/${path}`, size: statSync(target).size, sha256 };
  });

copyFileSync(sums, join(downloads, 'SHA256SUMS.txt'));

// The same manifest is published for 'toa update' to find new releases.
const release = JSON.stringify({ version: releaseVersion(), files }, null, 2) + '\n';
writeFileSync(join(downloads, 'latest.json'), release);
mkdirSync(dirname(dataFile), { recursive: true });
writeFileSync(dataFile, release);
console.log(`Synced ${files.length} downloads for toa ${releaseVersion()}`);
