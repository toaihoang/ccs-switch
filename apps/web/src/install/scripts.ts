import ps1 from './install.ps1?raw';
import sh from './install.sh?raw';

/** Returns the installer with the site origin filled in, e.g. https://toa-switch.pages.dev. */
export function installScript(kind: 'ps1' | 'sh', site: URL | undefined): string {
  if (!site) throw new Error('astro.config site is required to build the install scripts');
  const base = site.origin;
  return (kind === 'ps1' ? ps1 : sh).replaceAll('__BASE__', base);
}

/**
 * A command as HTML that wraps only at sensible places: after the program and its flags,
 * and between the site and the path, which keeps "/install.sh | sh" together. Nothing
 * invisible is added, so text selected by hand still copies as the exact command.
 */
export function commandHtml(command: string): string {
  const escape = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  const parts = command.match(/^(.*?)(https?:\/\/[^/\s]+)(\/.*)$/);
  if (!parts) return escape(command);
  const [, program, origin, rest] = parts;
  const keep = (s: string) => `<span class="nowrap">${escape(s)}</span>`;
  return `${escape(program)}${keep(origin)}<wbr>${keep(rest)}`;
}

/** The one-line commands shown on the page. */
export function installCommands(site: URL | undefined): { windows: string; linux: string } {
  const base = site?.origin ?? '';
  return {
    windows: `irm ${base}/install.ps1 | iex`,
    linux: `curl -fsSL ${base}/install.sh | sh`,
  };
}
