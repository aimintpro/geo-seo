import { ref } from 'vue'

interface Article {
  slug: string
  title: string
  summary: string
  category: string
  author: string
  publishedAt: string
  readingTime: string
  views: number
  cover: string
}

interface Category {
  id: number
  name: string
  slug: string
  description: string
  gradient: string
  tags: string[]
  views: number
  articleCount: number
}

export const useCategoryData = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase || 'http://localhost:8080/api/v1'

  const articles = ref<Article[]>([])
  const category = ref<Category | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const currentPage = ref(1)
  const totalPages = ref(1)
  const pageSize = ref(6)

  const fetchCategoryArticles = async (slug: string, page: number = 1) => {
    loading.value = true
    error.value = null
    currentPage.value = page

    try {
      const [categoryRes, articlesRes] = await Promise.all([
        $fetch<{ code: number; data: Category }>(`${apiBase}/categories/${slug}`),
        $fetch<{ code: number; data: { items: Article[]; total_pages: number } }>(
          `${apiBase}/articles`,
          {
            params: {
              page,
              page_size: pageSize.value,
              category: slug,
              status: 'published'
            }
          }
        )
      ])

      if (categoryRes.code === 200) {
        category.value = categoryRes.data
      }

      if (articlesRes.code === 200 && articlesRes.data) {
        articles.value = articlesRes.data.items
        totalPages.value = articlesRes.data.total_pages || 1
      }
    } catch (err: any) {
      console.error('获取分类数据失败:', err)
      error.value = err.message || '获取数据失败'
    } finally {
      loading.value = false
    }
  }

  const formatViews = (num: number): string => {
    if (num >= 1000) {
      return (num / 1000).toFixed(1) + 'k'
    }
    return num.toString()
  }

  const changePage = (page: number) => {
    if (category.value) {
      fetchCategoryArticles(category.value.slug, page)
      if (import.meta.client) {
        window.scrollTo({ top: 0, behavior: 'smooth' })
      }
    }
  }

  return {
    articles,
    category,
    loading,
    error,
    currentPage,
    totalPages,
    pageSize,
    fetchCategoryArticles,
    formatViews,
    changePage
  }
}
