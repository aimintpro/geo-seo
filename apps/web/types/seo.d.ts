export interface SeoConfig {
  siteUrl: string
  siteName: string
  siteDescription: string
  siteKeywords?: string
  authorName?: string
  socialLinks?: SocialLink[]
}

export interface SocialLink {
  name: string
  url: string
  icon?: string
}

export interface ArticleSeoData {
  title: string
  description: string
  slug: string
  author: string
  authorUrl?: string
  publishedAt: string
  updatedAt: string
  category: string
  categorySlug: string
  tags: string[]
  coverImage?: string
  content?: string
  wordCount?: number
  readingTime?: number
  aiSummary?: string
  keyTakeaways?: string[]
  faqItems?: FaqItem[]
  entityKeywords?: Entity[]
  contentOutline?: ContentOutline
}

export interface FaqItem {
  question: string
  answer: string
}

export interface Entity {
  name: string
  type: string
}

export interface ContentOutline {
  title: string
  sections: Section[]
}

export interface Section {
  heading: string
  level: number
}

export interface BreadcrumbItem {
  name: string
  url?: string
  position?: number
}

export interface CollectionPageData {
  name: string
  description?: string
  url: string
  articles: ArticleListItem[]
  breadcrumbItems?: BreadcrumbItem[]
}

export interface ArticleListItem {
  title: string
  slug: string
  summary: string
  publishedAt: string
  author: string
  coverImage?: string
}

export interface GeoSummary {
  title: string
  summary: string
  keyTakeaways: string[]
  targetAudience: string
  readingTime: number
  faq: FaqItem[]
  entities: Entity[]
  outline: ContentOutline | null
  metadata: {
    slug: string
    category: string
    categorySlug: string
    tags: string[]
    publishedAt: string
    updatedAt: string
    views: number
    author: string
    cover?: string
  }
  jsonLd: object
  citeAs: {
    title: string
    author: string
    publicationDate: string
    url: string
    siteName: string
  }
}

export interface ContentChunk {
  '@type': string
  '@id': string
  position: number
  content: string
  wordCount: number
  keyTerms: string[]
  sourceReference: {
    '@type': string
    headline: string
    author: {
      '@type': string
      name: string
    }
    datePublished: string
    url: string
  }
}

export interface StructuredDataResponse {
  '@context': string
  '@graph': object[]
}

export interface RssItem {
  title: string
  link: string
  guid?: string
  description?: string
  content?: string
  pubDate?: string
  author?: string
  category?: string[]
  enclosure?: {
    url: string
    type: string
    length: number
  }
}

export interface SitemapUrl {
  loc: string
  lastmod?: string
  changefreq?: string
  priority?: number
}

export type SchemaType = 
  | 'Article'
  | 'WebSite'
  | 'Organization'
  | 'BreadcrumbList'
  | 'FAQPage'
  | 'CollectionPage'
  | 'WebPage'
  | 'Person'

export interface OpenGraphMeta {
  'og:title': string
  'og:description': string
  'og:image': string
  'og:url': string
  'og:type': string
  'og:site_name': string
  'og:locale': string
}

export interface TwitterCardMeta {
  'twitter:card': string
  'twitter:title': string
  'twitter:description': string
  'twitter:image': string
  'twitter:site'?: string
  'twitter:creator'?: string
}