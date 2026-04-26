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
    const faqItems = article.faq_items ? JSON.parse(article.faq_items) : []

    const faqData = {
      '@context': 'https://schema.org',
      '@type': 'FAQPage',
      mainEntity: faqItems.map((faq: any) => ({
        '@type': 'Question',
        name: faq.question || faq.name,
        acceptedAnswer: {
          '@type': 'Answer',
          text: faq.answer || faq.text
        }
      }))
    }

    const faq = {
      articleSlug: slug,
      articleTitle: article.title,
      items: faqItems,
      jsonLd: faqData,
      metadata: {
        count: faqItems.length,
        sourceUrl: `${config.public.siteUrl}/article/${slug}`,
        lastUpdated: article.updatedAt
      }
    }

    setHeader(event, 'Content-Type', 'application/json')
    setHeader(event, 'Cache-Control', 'public, max-age=7200')
    setHeader(event, 'X-Robots-Tag', 'index, follow')

    return {
      success: true,
      data: faq
    }
  } catch (error: any) {
    console.error('Error fetching article FAQ:', error)
    
    if (error.statusCode) {
      throw error
    }
    
    throw createError({
      statusCode: 500,
      message: 'Failed to fetch article FAQ'
    })
  }
})
