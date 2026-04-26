export function generateSlug(text: string): string {
  return text
    .toLowerCase()
    .trim()
    .replace(/[^\w\s-]/g, '')
    .replace(/[\s_-]+/g, '-')
    .replace(/^-+|-+$/g, '')
}

export function generateSeoUrl(baseUrl: string, type: string, slug: string): string {
  return `${baseUrl}/${type}/${slug}`
}

export function truncateText(text: string, maxLength: number = 160): string {
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength - 3).trim() + '...'
}

export function generateMetaDescription(content: string, maxLength: number = 160): string {
  const cleaned = content
    .replace(/<[^>]*>/g, '')
    .replace(/\s+/g, ' ')
    .trim()
  
  return truncateText(cleaned, maxLength)
}

export function calculateReadingTime(content: string, wordsPerMinute: number = 200): number {
  const words = content.split(/\s+/).length
  return Math.ceil(words / wordsPerMinute)
}

export function generateKeywords(tags: string[], count: number = 10): string[] {
  return tags.slice(0, count)
}

export function formatDate(date: string | Date, format: 'full' | 'short' | 'iso' = 'short'): string {
  const d = typeof date === 'string' ? new Date(date) : date
  
  switch (format) {
    case 'full':
      return d.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
      })
    case 'iso':
      return d.toISOString()
    case 'short':
    default:
      return d.toLocaleDateString('zh-CN', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
      })
  }
}

export function generateCanonicalUrl(baseUrl: string, path: string): string {
  const cleanPath = path.startsWith('/') ? path : `/${path}`
  const cleanBase = baseUrl.endsWith('/') ? baseUrl.slice(0, -1) : baseUrl
  return `${cleanBase}${cleanPath}`
}

export function generateBreadcrumbData(items: Array<{ name: string; url?: string }>, siteUrl: string) {
  return items.map((item, index) => ({
    '@type': 'ListItem',
    position: index + 1,
    name: item.name,
    item: item.url || `${siteUrl}`
  }))
}

export function validateSchemaOrg(schema: any): { valid: boolean; errors: string[] } {
  const errors: string[] = []
  
  if (!schema['@context']) {
    errors.push('Missing @context property')
  } else if (schema['@context'] !== 'https://schema.org') {
    errors.push('@context should be "https://schema.org"')
  }
  
  if (!schema['@type']) {
    errors.push('Missing @type property')
  }
  
  const requiredFields: Record<string, string[]> = {
    'Article': ['headline', 'author', 'datePublished'],
    'WebSite': ['name', 'url'],
    'Organization': ['name', 'url'],
    'FAQPage': ['mainEntity']
  }
  
  const schemaType = schema['@type']
  if (schemaType && requiredFields[schemaType]) {
    for (const field of requiredFields[schemaType]) {
      if (!schema[field]) {
        errors.push(`Missing required field: ${field} for ${schemaType}`)
      }
    }
  }
  
  return {
    valid: errors.length === 0,
    errors
  }
}

export function generateJsonLd(schema: any): string {
  return JSON.stringify(schema, null, 2)
}

export function escapeHtml(text: string): string {
  const map: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#039;'
  }
  return text.replace(/[&<>"']/g, char => map[char])
}

export function unescapeHtml(text: string): string {
  const map: Record<string, string> = {
    '&amp;': '&',
    '&lt;': '<',
    '&gt;': '>',
    '&quot;': '"',
    '&#039;': "'"
  }
  return text.replace(/&amp;|&lt;|&gt;|&quot;|&#039;/g, entity => map[entity])
}

export function extractHeadings(content: string): Array<{ level: number; text: string }> {
  const headings: Array<{ level: number; text: string }> = []
  const regex = /^(#{1,6})\s+(.+)$/gm
  let match
  
  while ((match = regex.exec(content)) !== null) {
    headings.push({
      level: match[1].length,
      text: match[2].trim()
    })
  }
  
  return headings
}

export function generateTableOfContents(headings: Array<{ level: number; text: string }>): Array<{ id: string; text: string; level: number }> {
  return headings
    .filter(h => h.level <= 3)
    .map(h => ({
      id: generateSlug(h.text),
      text: h.text,
      level: h.level
    }))
}

export const SEO_DEFAULTS = {
  maxTitleLength: 60,
  maxDescriptionLength: 160,
  maxKeywordsCount: 10,
  minContentLength: 300,
  recommendedWordCount: 1500,
  wordsPerMinute: 200
} as const

export const SOCIAL_META_TAGS = [
  'og:title',
  'og:description',
  'og:image',
  'og:url',
  'og:type',
  'og:site_name',
  'og:locale',
  'twitter:card',
  'twitter:title',
  'twitter:description',
  'twitter:image',
  'twitter:site',
  'twitter:creator'
] as const
