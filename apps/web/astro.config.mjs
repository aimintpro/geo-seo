import { defineConfig } from 'astro/config';
import vue from '@astrojs/vue';
import mdx from '@astrojs/mdx';
import tailwind from '@astrojs/tailwind';
import sitemap from '@astrojs/sitemap';

export default defineConfig({
  site: 'https://ai-nav-site.com',
  base: '/',
  output: 'hybrid',
  integrations: [
    vue(),
    mdx(),
    tailwind({
      applyBaseStyles: false,
    }),
    sitemap({
      i18n: {
        defaultLocale: 'zh-CN',
        locales: {
          'zh-CN': 'zh-CN',
          en: 'en',
        },
      },
    }),
  ],
  vite: {
    ssr: {
      noExternal: ['@astrojs/vue'],
    },
  },
  server: {
    port: 3000,
    host: true,
  },
  prefetch: {
    prefetchAll: true,
    defaultStrategy: 'hover',
  },
});
