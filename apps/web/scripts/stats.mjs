// Prints download statistics from the toa-downloads D1 database.
// Usage: npm run stats [-- --local]   (--local reads the database of `wrangler pages dev`)
import { spawnSync } from 'node:child_process';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';

const local = process.argv.includes('--local');
// The package exports only its library entry (wrangler-dist/cli.js); bin/ sits next to it.
const wrangler = join(dirname(createRequire(import.meta.url).resolve('wrangler')), '..', 'bin', 'wrangler.js');
const since = (days) => `strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-${days} days')`;
const top = (column, limit = 10) =>
  `select coalesce(${column}, '(none)') as label, count(*) as n from downloads group by label order by n desc limit ${limit}`;

const queries = {
  totals: `select count(*) as total,
    coalesce(sum(at >= ${since(1)}), 0) as day,
    coalesce(sum(at >= ${since(7)}), 0) as week,
    coalesce(sum(at >= ${since(30)}), 0) as month
    from downloads`,
  days: `select substr(at, 1, 10) as label, count(*) as n from downloads
    where at >= ${since(14)} group by label order by label`,
  files: top('file'),
  channels: top('channel'),
  versions: top('version'),
  countries: top('country'),
  referrers: top('referrer'),
  recent: `select at, file, version, channel, country from downloads order by id desc limit 10`,
};

const run = spawnSync(
  process.execPath,
  [wrangler, 'd1', 'execute', 'toa-downloads', local ? '--local' : '--remote', '--json', '--command', Object.values(queries).join(';\n')],
  { encoding: 'utf8', maxBuffer: 16 * 1024 * 1024 },
);
if (run.status !== 0) {
  console.error(run.stderr || run.stdout);
  process.exit(run.status ?? 1);
}

const results = JSON.parse(run.stdout).map((r) => r.results);
const data = Object.fromEntries(Object.keys(queries).map((key, i) => [key, results[i] ?? []]));

function section(title, rows) {
  console.log(`\n${title}`);
  if (rows.length === 0) {
    console.log('  (no downloads yet)');
    return;
  }
  const width = Math.max(...rows.map((r) => String(r.label).length));
  const most = Math.max(...rows.map((r) => r.n));
  for (const r of rows) {
    const bar = '█'.repeat(Math.max(1, Math.round((r.n / most) * 30)));
    console.log(`  ${String(r.label).padEnd(width)}  ${String(r.n).padStart(5)}  ${bar}`);
  }
}

const t = data.totals[0] ?? { total: 0, day: 0, week: 0, month: 0 };
console.log(`toa downloads (${local ? 'local' : 'production'} database)`);
console.log(`  Total ${t.total} · last 24 h ${t.day} · 7 days ${t.week} · 30 days ${t.month}`);

section('Per day, last 14 days (UTC)', data.days);
section('Platform', data.files);
section('Channel (browser, powershell = Windows one-liner, terminal = curl/wget)', data.channels);
section('Version', data.versions);
section('Country', data.countries);
section('Linked from', data.referrers);

console.log('\nLatest downloads (UTC)');
if (data.recent.length === 0) console.log('  (no downloads yet)');
for (const r of data.recent) {
  console.log(`  ${r.at.slice(0, 19).replace('T', ' ')}  ${r.file.padEnd(13)}  ${r.version.padEnd(8)}  ${r.channel.padEnd(10)}  ${r.country ?? ''}`);
}
