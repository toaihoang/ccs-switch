// Counts downloads of the toa executables in D1, then serves the file as usual.
// Only coarse, anonymous fields are stored: no IP address, no full user agent.
import release from '../../src/data/release.json';

interface D1Database {
  prepare(query: string): { bind(...values: unknown[]): { run(): Promise<unknown> } };
}

interface Context {
  request: Request & { cf?: { country?: string } };
  env: { DB?: D1Database };
  next(): Promise<Response>;
  waitUntil(promise: Promise<unknown>): void;
}

const executable = /^\/download\/((?:windows|darwin|linux)-(?:amd64|arm64))\/toa(?:\.exe)?$/;
const bot = /bot|crawl|spider|preview|scan|monitor/i;

export async function onRequest(context: Context): Promise<Response> {
  const { request, env } = context;
  const response = await context.next();

  const file = executable.exec(new URL(request.url).pathname)?.[1];
  if (file && env.DB && request.method === 'GET' && isFullDownload(request, response)) {
    // Logging must never break a download.
    context.waitUntil(record(env.DB, request, file).catch(() => undefined));
  }
  return response;
}

// Download managers fetch in ranges; only the part starting at byte 0 counts.
function isFullDownload(request: Request, response: Response): boolean {
  const range = request.headers.get('Range');
  if (range !== null && !/^bytes=0-/.test(range)) return false;
  return response.status === 200 || response.status === 206;
}

async function record(db: D1Database, request: Context['request'], file: string): Promise<void> {
  const agent = request.headers.get('User-Agent') ?? '';
  if (bot.test(agent)) return;

  await db
    .prepare('insert into downloads (at, file, version, channel, country, referrer) values (?, ?, ?, ?, ?, ?)')
    .bind(new Date().toISOString(), file, release.version, channel(agent), request.cf?.country ?? null, referrer(request))
    .run();
}

// The install one-liners download with PowerShell, curl or wget.
function channel(agent: string): string {
  if (/PowerShell/i.test(agent)) return 'powershell';
  if (/^(curl|wget)\//i.test(agent)) return 'terminal';
  return 'browser';
}

function referrer(request: Request): string | null {
  try {
    return new URL(request.headers.get('Referer') ?? '').host || null;
  } catch {
    return null;
  }
}
