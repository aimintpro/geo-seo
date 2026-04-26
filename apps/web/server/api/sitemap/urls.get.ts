export default defineEventHandler(async () => {
  const config = useRuntimeConfig()
  const baseUrl = config.public.siteUrl || 'http://localhost:3000'

  const staticPages = [
    { loc: '/', priority: '1.0', changefreq: 'daily' },
    { loc: '/nav', priority: '0.9', changefreq: 'weekly' },
    { loc: '/topic', priority: '0.8', changefreq: 'weekly' },
    { loc: '/about', priority: '0.7', changefreq: 'monthly' },
    { loc: '/category/source', priority: '0.8', changefreq: 'daily' },
    { loc: '/category/tutorial', priority: '0.8', changefreq: 'daily' },
    { loc: '/category/operation', priority: '0.8', changefreq: 'daily' },
    { loc: '/login', priority: '0.5', changefreq: 'yearly' },
    { loc: '/register', priority: '0.5', changefreq: 'yearly' }
  ]

  const articles = [
    { slug: 'seo-geo-content-architecture', updatedAt: '2026-04-18' },
    { slug: 'ai-content-enhancement-workflow', updatedAt: '2026-04-17' },
    { slug: 'go-vue-admin-from-zero', updatedAt: '2026-04-16' }
  ]

  const urls: Array<{
    loc: string
    lastmod: string
    priority: string
    changefreq: string
  }> = []

  staticPages.forEach(page => {
    urls.push({
      loc: `${baseUrl}${page.loc}`,
      lastmod: new Date().toISOString().split('T')[0],
      priority: page.priority,
      changefreq: page.changefreq
    })
  })

  articles.forEach(article => {
    urls.push({
      loc: `${baseUrl}/article/${article.slug}`,
      lastmod: article.updatedAt,
      priority: '0.9',
      changefreq: 'weekly'
    })
  })

  return urls
})