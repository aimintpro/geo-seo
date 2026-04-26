export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const siteUrl = config.public.siteUrl || 'http://localhost:3000'
  
  const robotsTxt = `
# AI Blog Platform - Robots.txt
# SEO and GEO Optimized Configuration

User-agent: *
Allow: /

# Disallow sensitive paths
Disallow: /api/
Disallow: /login
Disallow: /register
Disallow: /admin/
Disallow: /private/
Disallow: /dashboard/
Disallow: /settings/

# Allow AI search engines to access public content
User-agent: GPTBot
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: ChatGPT-User
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: Claude-Web
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: anthropic-ai
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: Google-Extended
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: CCBot
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: OAI-SearchBot
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

User-agent: PerplexityBot
Allow: /
Allow: /article/
Allow: /category/
Allow: /tag/
Allow: /topic/
Allow: /about/
Disallow: /api/
Disallow: /admin/

# Sitemap location
Sitemap: ${siteUrl}/sitemap.xml

# Crawl delay for standard crawlers
Crawl-delay: 1

# Special instructions for search engine bots
User-agent: Googlebot
Allow: /
Crawl-delay: 1

User-agent: Googlebot-Image
Allow: /images/
Crawl-delay: 1

User-agent: Bingbot
Allow: /
Crawl-delay: 2

User-agent: Slurp
Allow: /
Crawl-delay: 3

User-agent: DuckDuckBot
Allow: /
Crawl-delay: 1

User-agent: Baiduspider
Allow: /
Crawl-delay: 2

User-agent: YandexBot
Allow: /
Crawl-delay: 2

User-agent: Sogou Spider
Allow: /
Crawl-delay: 3

# Prevent AI training on specific sensitive content
User-agent: GPTBot
Disallow: /api/v1/geo/summary

# Allow structured data access for AI
Allow: /api/public/articles/*/summary
Allow: /api/public/articles/*/faq
Allow: /api/public/articles/*/structured

# Rate limiting hints for AI crawlers
User-agent: GPTBot
Crawl-delay: 5

User-agent: Claude-Web
Crawl-delay: 5
`.trim()

  setHeader(event, 'Content-Type', 'text/plain; charset=utf-8')
  setHeader(event, 'Cache-Control', 'public, max-age=86400')
  return robotsTxt
})