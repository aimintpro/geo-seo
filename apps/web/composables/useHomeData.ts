import { ref, computed } from 'vue'

interface Banner {
  id: number
  title: string
  description: string
  image: string
  link: string
  gradient: string
}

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
  title: string
  slug: string
  gradient: string
  description: string
  tags: string[]
  views: number
  articleCount: number
}

interface Notice {
  id: number
  content: string
}

export const useHomeData = () => {
  const config = useRuntimeConfig()
  const apiBase = config.public.apiBase || 'http://localhost:8080/api/v1'

  const banners = ref<Banner[]>([])
  const articles = ref<Article[]>([])
  const categories = ref<Category[]>([])
  const notices = ref<Notice[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  const fetchHomeData = async () => {
    loading.value = true
    error.value = null

    try {
      const [articlesRes, categoriesRes] = await Promise.all([
        $fetch<{ code: number; data: { items: Article[] } }>(`${apiBase}/articles`, {
          params: { page: 1, page_size: 10, status: 'published' }
        }),
        $fetch<{ code: number; data: { items: Category[] } }>(`${apiBase}/categories`, {
          params: { page: 1, page_size: 8 }
        })
      ])

      if (articlesRes.code === 200 && articlesRes.data?.items) {
        articles.value = articlesRes.data.items
      }

      if (categoriesRes.code === 200 && categoriesRes.data?.items) {
        categories.value = categoriesRes.data.items
      }

      banners.value = [
        {
          id: 1,
          title: '欢迎访问 AI Blog Platform',
          description: '探索最新的 AI 技术与最佳实践',
          image: '/banner-1.jpg',
          link: '/article/seo-geo-content-architecture',
          gradient: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)'
        },
        {
          id: 2,
          title: 'SEO 与 GEO 优化指南',
          description: '提升网站在搜索引擎和 AI 生成结果中的表现',
          image: '/banner-2.jpg',
          link: '/category/seo',
          gradient: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)'
        }
      ]

      notices.value = [
        { id: 1, content: '🎉 网站全新改版上线，欢迎体验！' }
      ]
    } catch (err: any) {
      console.error('获取首页数据失败:', err)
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

  return {
    banners,
    articles,
    categories,
    notices,
    loading,
    error,
    fetchHomeData,
    formatViews
  }
}