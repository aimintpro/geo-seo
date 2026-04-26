export interface Category {
  id: number
  name: string
  slug: string
  description: string
  cover: string
  gradient: string
  tags: string[]
  views: number
  articleCount: number
  created_at: string
  updated_at: string
}

export interface CreateCategoryRequest {
  name: string
  slug: string
  description?: string
  cover?: string
  gradient?: string
  tags?: string[]
}

export interface UpdateCategoryRequest extends Partial<CreateCategoryRequest> {
  id: number
}

export interface ApiResponse<T = any> {
  code: number
  message: string
  data?: T
}
