export default defineEventHandler(async (event) => {
  const slug = getRouterParam(event, 'slug')
  
  if (!slug) {
    throw createError({
      statusCode: 400,
      message: 'Article slug is required'
    })
  }

  try {
    const config = useRuntimeConfig()
    const apiBase = config.public.apiBase

    const response = await $fetch<{ code: number; data: any }>(`${apiBase}/public/articles/${slug}`)
    
    if (response.code !== 200 || !response.data) {
      throw createError({
        statusCode: 404,
        message: 'Article not found'
      })
    }

    const article = response.data

    const aiSummary = {
      '@context': 'https://schema.org',
      '@type': 'Article',
      headline: article.title,
      description: article.summary,
      image: article.cover,
      url: `${config.public.siteUrl}/article/${slug}`,
      datePublished: article.publishedAt,
      dateModified: article.updatedAt,
      author: {
        '@type': 'Person',
        name: article.author,
        url: `${config.public.siteUrl}/author/${encodeURIComponent(article.author)}`
      },
      publisher: {
        '@type': 'Organization',
        name: config.public.siteName,
        url: config.public.siteUrl
      },
      articleSection: article.category,
      keywords: (article.tags || []).join(', '),
      wordCount: article.summary?.split(/\s+/).length * 10 || 0,
      timeRequired: article.readingTime ? `PT${article.readingTime}M` : undefined,
      mainEntityOfPage: {
        '@type': 'WebPage',
        '@id': `${config.public.siteUrl}/article/${slug}`
      }
    }

    const summary = {
      title: article.title,
      summary: article.ai_summary || article.summary,
      keyTakeaways: article.key_takeaways ? JSON.parse(article.key_takeaways) : [],
      targetAudience: detectTargetAudience(article.content || article.summary),
      readingTime: article.readingTime || Math.ceil((article.content?.length || 0) / 500),
      faq: article.faq_items ? JSON.parse(article.faq_items) : [],
      entities: article.entity_keywords ? extractEntities(article.entity_keywords) : [],
      outline: article.content_outline ? JSON.parse(article.content_outline) : null,
      metadata: {
        slug: article.slug,
        category: article.category,
        categorySlug: article.categorySlug,
        tags: article.tags || [],
        publishedAt: article.publishedAt,
        updatedAt: article.updatedAt,
        views: article.views,
        author: article.author,
        cover: article.cover
      },
      jsonLd: aiSummary,
      citeAs: {
        title: article.title,
        author: article.author,
        publicationDate: article.publishedAt,
        url: `${config.public.siteUrl}/article/${slug}`,
        siteName: config.public.siteName
      }
    }

    setHeader(event, 'Content-Type', 'application/json')
    setHeader(event, 'Cache-Control', 'public, max-age=3600')
    setHeader(event, 'X-Robots-Tag', 'index, follow')

    return {
      success: true,
      data: summary
    }
  } catch (error: any) {
    console.error('Error fetching article summary:', error)
    
    if (error.statusCode) {
      throw error
    }
    
    throw createError({
      statusCode: 500,
      message: 'Failed to fetch article summary'
    })
  }
})

function detectTargetAudience(content: string): string {
  const audiences = {
    '初学者': ['入门', '基础', '初学者', '开始', '第一步', '介绍', '概念'],
    '进阶用户': ['高级', '深入', '优化', '扩展', '进阶', '进阶技巧'],
    '开发者': ['API', '代码', '函数', '实现', '开发', '编程'],
    '运维人员': ['部署', '配置', '服务器', '监控', '运维', 'Docker']
  }

  const contentLower = (content || '').toLowerCase()
  let maxCount = 0
  let audience = '通用'

  for (const [aud, keywords] of Object.entries(audiences)) {
    const count = keywords.reduce((sum, kw) => 
      sum + (contentLower.includes(kw.toLowerCase()) ? 1 : 0), 0)
    if (count > maxCount) {
      maxCount = count
      audience = aud
    }
  }

  return audience
}

function extractEntities(keywords: string): Array<{ name: string; type: string }> {
  try {
    const parsed = JSON.parse(keywords)
    if (Array.isArray(parsed)) {
      return parsed.map((item: any) => ({
        name: typeof item === 'string' ? item : item.name,
        type: typeof item === 'object' ? item.type : '实体'
      }))
    }
    return []
  } catch {
    return []
  }
}
