// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: true },
  css: ['~/assets/css/main.css'],
  modules: ['@nuxtjs/sitemap'],
  runtimeConfig: {
    public: {
      siteName: 'AI Blog Platform',
      siteDescription: '基于 Vue 与 Go 构建的 SEO / GEO 友好型博客平台',
      siteKeywords: process.env.NUXT_PUBLIC_SITE_KEYWORDS || '博客系统,SEO,GEO,Vue,Nuxt,Go,CMS',
      siteUrl: process.env.NUXT_PUBLIC_SITE_URL || 'http://localhost:3000',
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api/v1',
      googleClientId: process.env.NUXT_PUBLIC_GOOGLE_CLIENT_ID || '',
      googleClientSecret: process.env.GOOGLE_CLIENT_SECRET || '',
      telegramBotUsername: process.env.NUXT_PUBLIC_TELEGRAM_BOT_USERNAME || '',
      geoEnabled: process.env.NUXT_PUBLIC_GEO_ENABLED || 'true'
    }
  },
  app: {
    head: {
      htmlAttrs: {
        lang: 'zh-CN'
      },
      titleTemplate: '%s | AI Blog Platform',
      meta: [
        { charset: 'utf-8' },
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: '一个面向内容发布、SEO 优化和 AI 检索优化的现代博客平台。' },
        { name: 'keywords', content: '博客系统,SEO,GEO,Vue,Nuxt,Go,CMS' },
        { name: 'author', content: 'AI Blog Platform' },
        { name: 'robots', content: 'index, follow, max-image-preview:large, max-snippet:-1, max-video-preview:-1' },
        { name: 'googlebot', content: 'index, follow' },
        { name: 'geo.region', content: 'CN' },
        { name: 'geo.placename', content: 'China' },
        { property: 'og:type', content: 'website' },
        { property: 'og:site_name', content: 'AI Blog Platform' },
        { property: 'og:locale', content: 'zh_CN' },
        { property: 'og:locale:alternate', content: 'en_US' },
        { name: 'twitter:card', content: 'summary_large_image' },
        { name: 'twitter:site', content: '@ai-blog-platform' },
        { name: 'twitter:creator', content: '@ai-blog-platform' },
        { name: 'theme-color', content: '#2563eb' },
        { name: 'color-scheme', content: 'light dark' },
        { name: 'format-detection', content: 'telephone=no' }
      ],
      link: [
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' },
        { rel: 'icon', type: 'image/png', sizes: '32x32', href: '/favicon-32x32.png' },
        { rel: 'icon', type: 'image/png', sizes: '16x16', href: '/favicon-16x16.png' },
        { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
        { rel: 'alternate', type: 'application/rss+xml', title: 'RSS Feed', href: '/rss.xml' },
        { rel: 'search', type: 'application/opensearchdescription+xml', title: 'AI Blog Platform', href: '/opensearch.xml' },
        { rel: 'manifest', href: '/manifest.json' }
      ]
    }
  },
  nitro: {
    prerender: {
      crawlLinks: true,
      routes: ['/', '/rss.xml', '/sitemap.xml', '/robots.txt', '/topic', '/nav', '/about', '/login', '/register', '/search']
    },
    routeRules: {
      '/': { prerender: true },
      '/api/health': { cors: true },
      '/api/public/articles/**': { cors: true },
      '/api/public/categories/**': { cors: true },
      '/rss.xml': { headers: { 'content-type': 'application/xml' } },
      '/sitemap.xml': { headers: { 'content-type': 'application/xml' } },
      '/article/**': { headers: { 'cache-control': 's-maxage=3600' } }
    }
  },
  sitemap: {
    hostname: process.env.NUXT_PUBLIC_SITE_URL || 'http://localhost:3000',
    exclude: [
      '/login',
      '/register',
      '/api/**',
      '/admin/**',
      '/dashboard/**'
    ],
    sources: [
      '/api/sitemap/urls'
    ],
    defaults: {
      changefreq: 'weekly',
      priority: 0.7
    }
  }
})
