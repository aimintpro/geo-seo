export default defineEventHandler(async (event) => {
  const slug = getRouterParam(event, 'slug')
  const query = getQuery(event)
  const maxChunks = Number(query.maxChunks) || 10
  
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
    const contentChunks = chunkContent(article.content || article.summary, maxChunks)

    const chunks = {
      article: {
        title: article.title,
        slug: article.slug,
        url: `${config.public.siteUrl}/article/${slug}`
      },
      chunks: contentChunks.map((chunk: any, index: number) => ({
        '@type': 'Chunk',
        '@id': `${config.public.siteUrl}/article/${slug}#chunk-${index + 1}`,
        position: index + 1,
        content: chunk.content,
        wordCount: chunk.wordCount,
        keyTerms: extractKeyTerms(chunk.content),
        sourceReference: {
          '@type': 'CreativeWork',
          headline: article.title,
          author: {
            '@type': 'Person',
            name: article.author
          },
          datePublished: article.publishedAt,
          url: `${config.public.siteUrl}/article/${slug}`
        }
      })),
      metadata: {
        totalChunks: contentChunks.length,
        articleWordCount: estimateTotalWordCount(article.content),
        createdAt: new Date().toISOString()
      }
    }

    setHeader(event, 'Content-Type', 'application/json')
    setHeader(event, 'Cache-Control', 'public, max-age=3600')
    setHeader(event, 'X-Robots-Tag', 'index, follow')

    return {
      success: true,
      data: chunks
    }
  } catch (error: any) {
    console.error('Error fetching content chunks:', error)
    
    if (error.statusCode) {
      throw error
    }
    
    throw createError({
      statusCode: 500,
      message: 'Failed to fetch content chunks'
    })
  }
})

function chunkContent(content: any, maxChunks: number): Array<{ content: string; wordCount: number }> {
  if (!content) {
    return []
  }

  const text = Array.isArray(content) ? content.join('\n\n') : String(content)
  const paragraphs = text.split(/\n+/).filter(p => p.trim().length > 0)
  
  const chunks: Array<{ content: string; wordCount: number }> = []
  let currentChunk = ''
  let currentWordCount = 0
  const targetWordCount = Math.ceil(text.split(/\s+/).length / maxChunks)

  for (const paragraph of paragraphs) {
    const paragraphWords = paragraph.split(/\s+/).filter(w => w.length > 0).length
    
    if (currentWordCount + paragraphWords > targetWordCount && currentChunk.length > 0) {
      chunks.push({
        content: currentChunk.trim(),
        wordCount: currentWordCount
      })
      currentChunk = ''
      currentWordCount = 0
    }
    
    currentChunk += (currentChunk.length > 0 ? '\n\n' : '') + paragraph
    currentWordCount += paragraphWords
  }

  if (currentChunk.length > 0) {
    chunks.push({
      content: currentChunk.trim(),
      wordCount: currentWordCount
    })
  }

  return chunks.slice(0, maxChunks)
}

function extractKeyTerms(content: string): string[] {
  const stopWords = new Set([
    '的', '了', '在', '是', '我', '有', '和', '就', '不', '人', '都', '一', '一个', '上', '也', '很', '到', '说', '要', '去', '你', '会', '着', '没有', '看', '好', '自己', '这', '那', '么', '但是', '如果', '因为', '所以', '而', '而且', '或者', '还是', '虽然', '只是', '可是', '然后', '并且', '以及', '此外', '除非', '关于', '对于', '根据', '通过', '经过', '沿着', '随着', '按照', '依据', '由于', '为了', '以便', '只要', '只有', '无论', '不管', '尽管', '即使', '即便', '假如', '假若', '倘若', '要是', '万一', '不然', '否则'
  ])

  const words = content.split(/\s+/)
    .map(w => w.replace(/[^\u4e00-\u9fa5a-zA-Z0-9]/g, ''))
    .filter(w => w.length >= 2 && !stopWords.has(w))
  
  const wordCount = new Map<string, number>()
  words.forEach(word => {
    wordCount.set(word, (wordCount.get(word) || 0) + 1)
  })

  return Array.from(wordCount.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, 5)
    .map(([word]) => word)
}

function estimateTotalWordCount(content: any): number {
  if (!content) return 0
  
  if (typeof content === 'string') {
    return content.split(/\s+/).filter((w: string) => w.length > 0).length
  }
  
  if (Array.isArray(content)) {
    return content.join(' ').split(/\s+/).filter((w: string) => w.length > 0).length
  }
  
  return 0
}
