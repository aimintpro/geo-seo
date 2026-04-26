export default defineEventHandler(async (event) => {
  try {
    const config = useRuntimeConfig()
    const apiBase = config.public.apiBase

    const response = await $fetch<{ code: number; data?: string }>(`${apiBase}/rss.xml`)
    
    let rssContent = ''
    
    if (response.code === 200 && response.data) {
      rssContent = response.data
    } else {
      const articlesResponse = await $fetch<{ code: number; data: any[] }>(`${apiBase}/public/articles`)
      
      if (articlesResponse.code === 200 && articlesResponse.data) {
        rssContent = generateRSS(articlesResponse.data, config)
      } else {
        rssContent = generateEmptyRSS(config)
      }
    }

    setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
    setHeader(event, 'Cache-Control', 'public, max-age=3600')
    setHeader(event, 'X-Robots-Tag', 'index, follow')
    
    return rssContent
  } catch (error) {
    console.error('Error fetching RSS feed:', error)
    
    const config = useRuntimeConfig()
    const siteName = config.public.siteName || 'AI Blog Platform'
    const siteUrl = config.public.siteUrl || 'http://localhost:3000'
    
    const errorRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>${escapeXml(siteName)}</title>
    <link>${escapeXml(siteUrl)}</link>
    <description>RSS Feed - Temporarily unavailable</description>
    <language>zh-CN</language>
    <lastBuildDate>${new Date().toUTCString()}</lastBuildDate>
    <atom:link href="${escapeXml(siteUrl)}/rss.xml" rel="self" type="application/rss+xml" />
  </channel>
</rss>`

    setHeader(event, 'Content-Type', 'application/xml; charset=utf-8')
    setHeader(event, 'Cache-Control', 'public, max-age=300')
    
    return errorRSS
  }
})

function generateRSS(articles: any[], config: any): string {
  const siteName = config.public.siteName || 'AI Blog Platform'
  const siteUrl = config.public.siteUrl || 'http://localhost:3000'
  const siteDescription = config.public.siteDescription || 'A SEO/GEO friendly blog platform'

  let rss = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/">
  <channel>
    <title>${escapeXml(siteName)}</title>
    <link>${escapeXml(siteUrl)}</link>
    <description>${escapeXml(siteDescription)}</description>
    <language>zh-CN</language>
    <lastBuildDate>${new Date().toUTCString()}</lastBuildDate>
    <atom:link href="${escapeXml(siteUrl)}/rss.xml" rel="self" type="application/rss+xml" />
    <image>
      <url>${escapeXml(siteUrl)}/logo.png</url>
      <title>${escapeXml(siteName)}</title>
      <link>${escapeXml(siteUrl)}</link>
    </image>`

  articles.slice(0, 20).forEach((article) => {
    const articleUrl = `${siteUrl}/article/${article.slug}`
    
    rss += `
    <item>
      <title>${escapeXml(article.title)}</title>
      <link>${escapeXml(articleUrl)}</link>
      <guid isPermaLink="true">${escapeXml(articleUrl)}</guid>
      <description>${escapeXml(article.summary || article.excerpt || '')}</description>
      <content:encoded><![CDATA[${article.content || article.summary || ''}]]></content:encoded>`

    if (article.publishedAt) {
      rss += `
      <pubDate>${new Date(article.publishedAt).toUTCString()}</pubDate>
      <dc:date>${new Date(article.publishedAt).toISOString()}</dc:date>`
    }

    if (article.updatedAt) {
      rss += `
      <lastBuildDate>${new Date(article.updatedAt).toUTCString()}</lastBuildDate>`
    }

    if (article.author) {
      rss += `
      <author>${escapeXml(article.author)}</author>
      <dc:creator>${escapeXml(article.author)}</dc:creator>`
    }

    if (article.category) {
      rss += `
      <category>${escapeXml(article.category)}</category>`
    }

    if (article.tags && article.tags.length > 0) {
      article.tags.forEach((tag: string) => {
        rss += `
      <category>${escapeXml(tag)}</category>`
      })
    }

    if (article.cover) {
      rss += `
      <enclosure url="${escapeXml(article.cover)}" type="image/jpeg" length="0" />`
    }

    rss += `
    </item>`
  })

  rss += `
  </channel>
</rss>`

  return rss
}

function generateEmptyRSS(config: any): string {
  const siteName = config.public.siteName || 'AI Blog Platform'
  const siteUrl = config.public.siteUrl || 'http://localhost:3000'

  return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>${escapeXml(siteName)}</title>
    <link>${escapeXml(siteUrl)}</link>
    <description>RSS Feed - No articles available yet</description>
    <language>zh-CN</language>
    <lastBuildDate>${new Date().toUTCString()}</lastBuildDate>
    <atom:link href="${escapeXml(siteUrl)}/rss.xml" rel="self" type="application/rss+xml" />
  </channel>
</rss>`
}

function escapeXml(unsafe: string): string {
  if (!unsafe) return ''
  return unsafe
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;')
}
