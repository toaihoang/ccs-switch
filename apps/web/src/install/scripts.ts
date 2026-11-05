import ps1 from './install.ps1?raw';
import sh from './install.sh?raw';

/** Returns the installer with the site origin filled in, e.g. https://toa-switch.pages.dev. */
export function installScript(kind: 'ps1' | 'sh', site: URL | undefined): string {
  if (!site) throw new Error('astro.config site is required to build the install scripts');
  const base = site.origin;
  return (kind === 'ps1' ? ps1 : sh).replaceAll('__BASE__', base);
}

/** The one-line commands shown on the page. */
export function installCommands(site: URL | undefined): { windows: string; linux: string } {
  const base = site?.origin ?? '';
  return {
    windows: `irm ${base}/install.ps1 | iex`,
    linux: `curl -fsSL ${base}/install.sh | sh`,
  };
}
