const config = useRuntimeConfig()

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

export interface Article {
  id: number
  title: string
  slug: string
  excerpt: string
  cover_image: string
  status: string
  published_at: string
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

export interface Category {
  id: number
  name: string
  slug: string
  sort: number
  parent_id: number | null
  count: number
}

export interface Tag {
  id: number
  name: string
  slug: string
  count: number
}

export interface SiteStats {
  total_articles: number
  published_articles: number
  draft_articles: number
  total_views: number
  total_categories: number
  total_tags: number
  total_users: number
  total_page_views: number
  total_searches: number
}

export interface TopArticle {
  id: number
  title: string
  views: number
}

export interface TopSearch {
  keyword: string
  count: number
}

export interface AnalyticsSummary {
  site_stats: SiteStats
  top_articles: TopArticle[]
  top_searches: TopSearch[]
  daily_stats: any[]
  source_stats: any[]
}

export const apiClient = {
  async get<T>(url: string, params?: Record<string, any>): Promise<ApiResponse<T>> {
    return $fetch<ApiResponse<T>>(`${config.public.apiBase}${url}`, {
      method: 'GET',
      params
    })
  },

  async post<T>(url: string, body?: any): Promise<ApiResponse<T>> {
    return $fetch<ApiResponse<T>>(`${config.public.apiBase}${url}`, {
      method: 'POST',
      body
    })
  },

  async put<T>(url: string, body?: any): Promise<ApiResponse<T>> {
    return $fetch<ApiResponse<T>>(`${config.public.apiBase}${url}`, {
      method: 'PUT',
      body
    })
  },

  async delete<T>(url: string): Promise<ApiResponse<T>> {
    return $fetch<ApiResponse<T>>(`${config.public.apiBase}${url}`, {
      method: 'DELETE'
    })
  },

  articles: {
    list: (params?: { page?: number; page_size?: number; status?: string; category_id?: number; search?: string }) =>
      apiClient.get<PageResponse<Article>>('/public/articles', params),
    get: (id: number) => apiClient.get<Article>(`/public/articles/${id}`),
    create: (data: Partial<Article>) => apiClient.post<Article>('/public/articles', data),
    update: (id: number, data: Partial<Article>) => apiClient.put<Article>(`/public/articles/${id}`, data),
    delete: (id: number) => apiClient.delete(`/public/articles/${id}`)
  },

  categories: {
    list: () => apiClient.get<Category[]>('/public/categories'),
    get: (id: number) => apiClient.get<Category>(`/public/categories/${id}`),
    create: (data: Partial<Category>) => apiClient.post<Category>('/public/categories', data),
    update: (id: number, data: Partial<Category>) => apiClient.put<Category>(`/public/categories/${id}`, data),
    delete: (id: number) => apiClient.delete(`/public/categories/${id}`)
  },

  tags: {
    list: () => apiClient.get<Tag[]>('/public/tags'),
    get: (id: number) => apiClient.get<Tag>(`/public/tags/${id}`),
    create: (data: Partial<Tag>) => apiClient.post<Tag>('/public/tags', data),
    update: (id: number, data: Partial<Tag>) => apiClient.put<Tag>(`/public/tags/${id}`, data),
    delete: (id: number) => apiClient.delete(`/public/tags/${id}`)
  },

  analytics: {
    summary: () => apiClient.get<AnalyticsSummary>('/public/analytics/summary'),
    stats: () => apiClient.get<SiteStats>('/public/analytics/stats'),
    topArticles: (limit?: number) => apiClient.get<TopArticle[]>('/public/analytics/top-articles', { limit }),
    topSearches: (limit?: number) => apiClient.get<TopSearch[]>('/public/analytics/top-searches', { limit })
  },

  geo: {
    analyze: (data: { title: string; content: string; excerpt?: string }) =>
      apiClient.post('/public/geo/analyze', data),
    generateSummary: (data: { title: string; content: string; excerpt?: string }) =>
      apiClient.post('/public/geo/summary', data),
    generateFAQ: (data: { content: string; count?: number }) =>
      apiClient.post('/public/geo/faq', data)
  },

  auth: {
    login: (data: { username: string; password: string }) =>
      apiClient.post('/auth/login', data),
    register: (data: { username: string; email: string; password: string; nickname?: string }) =>
      apiClient.post('/auth/register', data),
    refresh: (data: { refresh_token: string }) =>
      apiClient.post('/auth/refresh', data)
  }
}