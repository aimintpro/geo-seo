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

    const structuredData = {
      '@context': 'https://schema.org',
      '@graph': [
        {
          '@type': 'Article',
          '@id': `${config.public.siteUrl}/article/${slug}`,
          headline: article.title,
          description: article.summary,
          image: article.cover,
          url: `${config.public.siteUrl}/article/${slug}`,
          datePublished: article.publishedAt,
          dateModified: article.updatedAt,
          author: {
            '@type': 'Person',
            '@id': `${config.public.siteUrl}/author/${encodeURIComponent(article.author)}`,
            name: article.author
          },
          publisher: {
            '@type': 'Organization',
            '@id': `${config.public.siteUrl}/#organization`,
            name: config.public.siteName
          },
          articleSection: article.category,
          keywords: (article.tags || []).join(', '),
          wordCount: estimateWordCount(article.content),
          timeRequired: article.readingTime ? `PT${article.readingTime}M` : undefined,
          mainEntityOfPage: {
            '@type': 'WebPage',
            '@id': `${config.public.siteUrl}/article/${slug}`
          }
        },
        {
          '@type': 'BreadcrumbList',
          '@id': `${config.public.siteUrl}/article/${slug}#breadcrumb`,
          itemListElement: [
            {
              '@type': 'ListItem',
              position: 1,
              name: '首页',
              item: config.public.siteUrl
            },
            {
              '@type': 'ListItem',
              position: 2,
              name: article.category,
              item: `${config.public.siteUrl}/category/${article.categorySlug}`
            },
            {
              '@type': 'ListItem',
              position: 3,
              name: article.title
            }
          ]
        },
        {
          '@type': 'WebPage',
          '@id': `${config.public.siteUrl}/article/${slug}`,
          url: `${config.public.siteUrl}/article/${slug}`,
          name: article.title,
          isPartOf: {
            '@type': 'WebSite',
            '@id': `${config.public.siteUrl}/#website`
          },
          about: {
            '@type': 'Article',
            '@id': `${config.public.siteUrl}/article/${slug}`
          }
        }
      ]
    }

    setHeader(event, 'Content-Type', 'application/ld+json')
    setHeader(event, 'Cache-Control', 'public, max-age=3600')
    setHeader(event, 'X-Robots-Tag', 'index, follow')

    return structuredData
  } catch (error: any) {
    console.error('Error fetching structured data:', error)
    
    if (error.statusCode) {
      throw error
    }
    
    throw createError({
      statusCode: 500,
      message: 'Failed to fetch structured data'
    })
  }
})

function estimateWordCount(content: any): number {
  if (!content) return 0
  
  if (typeof content === 'string') {
    return content.split(/\s+/).filter((w: string) => w.length > 0).length
  }
  
  if (Array.isArray(content)) {
    return content.join(' ').split(/\s+/).filter((w: string) => w.length > 0).length
  }
  
  return 0
}
