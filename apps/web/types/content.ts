export type TopCard = {
  title: string
  excerpt: string
  tag: string
  articleSlug: string
}

export type SpotlightPost = {
  title: string
  desc: string
  label: string
  articleSlug: string
}

export type PostFeedItem = {
  slug: string
  title: string
  summary: string
  views: string
  comments: number
  category: string
  publishedAt: string
}

export type ArticleFaq = {
  question: string
  answer: string
}

export type ArticleDetail = {
  slug: string
  title: string
  summary: string
  content: string[]
  cover: string
  category: string
  categorySlug: string
  tags: string[]
  author: string
  publishedAt: string
  updatedAt: string
  readingTime: string
  views: number
  faq: ArticleFaq[]
}

export type HomePayload = {
  topCards: TopCard[]
  spotlightPosts: SpotlightPost[]
  postFeed: PostFeedItem[]
  latestList: string[]
  noticeItems: string[]
}
