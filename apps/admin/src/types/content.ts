export interface Article {
  id: number
  title: string
  slug: string
  excerpt: string
  content: string
  cover_image: string
  status: 'draft' | 'published' | 'scheduled'
  published_at: string | null
  views: number
  comments: number
  reading_time: number
  seo_title: string
  seo_description: string
  ai_summary: string
  category_id: number
  category_name: string
  tags: string[]
  created_at: string
  updated_at: string
}

export interface CreateArticleRequest {
  title: string
  slug: string
  excerpt?: string
  content?: string
  cover_image?: string
  status?: 'draft' | 'published'
  category_id?: number
  seo_title?: string
  seo_description?: string
  ai_summary?: string
}

export interface UpdateArticleRequest {
  title?: string
  slug?: string
  excerpt?: string
  content?: string
  cover_image?: string
  status?: string
  category_id?: number
  seo_title?: string
  seo_description?: string
  ai_summary?: string
}

export interface Category {
  id: number
  name: string
  slug: string
  sort: number
  parent_id: number | null
  count: number
  created_at: string
}

export interface CreateCategoryRequest {
  name: string
  slug: string
  sort?: number
  parent_id?: number
}

export interface Tag {
  id: number
  name: string
  slug: string
  count: number
  created_at: string
}

export interface CreateTagRequest {
  name: string
  slug: string
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data?: T
}

export interface PageResponse<T> {
  items: T[]
  total: number
  page: number
  page_size: number
  total_pages: number
}
