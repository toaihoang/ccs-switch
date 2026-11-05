// @ts-check
import { defineConfig } from 'astro/config';

// SITE_URL sets canonical and hreflang links. Change it after attaching a custom domain.
export default defineConfig({
  site: process.env.SITE_URL ?? 'https://toa-switch.pages.dev',
  i18n: {
    defaultLocale: 'en',
    locales: ['en', 'vi'],
    routing: { prefixDefaultLocale: false },
  },
});
