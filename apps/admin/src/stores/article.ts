import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface Article {
  id: number
  title: string
  slug: string
  category: string
  status: 'draft' | 'published' | 'scheduled' | 'deleted'
  views: number
  comments: number
  publishedAt: string
  excerpt?: string
  coverImage?: string
  seoTitle?: string
  seoDescription?: string
  aiSummary?: string
  tags?: string[]
  faqItems?: { question: string; answer: string }[]
}

export const useArticleStore = defineStore('article', () => {
  const articles = ref<Article[]>([])
  const currentArticle = ref<Article | null>(null)
  const loading = ref(false)
  const pagination = ref({
    page: 1,
    pageSize: 10,
    total: 0
  })
  const filters = ref({
    search: '',
    category: '',
    status: ''
  })

  const filteredArticles = computed(() => {
    let result = [...articles.value]
    
    if (filters.value.search) {
      const search = filters.value.search.toLowerCase()
      result = result.filter(a => a.title.toLowerCase().includes(search))
    }
    
    if (filters.value.category) {
      result = result.filter(a => a.category === filters.value.category)
    }
    
    if (filters.value.status) {
      result = result.filter(a => a.status === filters.value.status)
    }
    
    return result
  })

  const paginatedArticles = computed(() => {
    const start = (pagination.value.page - 1) * pagination.value.pageSize
    const end = start + pagination.value.pageSize
    return filteredArticles.value.slice(start, end)
  })

  function setFilters(newFilters: Partial<typeof filters.value>) {
    filters.value = { ...filters.value, ...newFilters }
    pagination.value.page = 1
  }

  function setPage(page: number) {
    pagination.value.page = page
  }

  function setPageSize(size: number) {
    pagination.value.pageSize = size
    pagination.value.page = 1
  }

  function setArticles(list: Article[]) {
    articles.value = list
    pagination.value.total = list.length
  }

  function addArticle(article: Article) {
    articles.value.unshift(article)
    pagination.value.total++
  }

  function updateArticle(id: number, updates: Partial<Article>) {
    const idx = articles.value.findIndex(a => a.id === id)
    if (idx > -1) {
      articles.value[idx] = { ...articles.value[idx], ...updates }
    }
  }

  function deleteArticle(id: number) {
    const idx = articles.value.findIndex(a => a.id === id)
    if (idx > -1) {
      articles.value.splice(idx, 1)
      pagination.value.total--
    }
  }

  function setCurrentArticle(article: Article | null) {
    currentArticle.value = article
  }

  function setLoading(value: boolean) {
    loading.value = value
  }

  return {
    articles,
    currentArticle,
    loading,
    pagination,
    filters,
    filteredArticles,
    paginatedArticles,
    setFilters,
    setPage,
    setPageSize,
    setArticles,
    addArticle,
    updateArticle,
    deleteArticle,
    setCurrentArticle,
    setLoading
  }
})