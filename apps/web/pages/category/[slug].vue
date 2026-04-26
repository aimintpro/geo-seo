<script setup lang="ts">
const route = useRoute()

const slug = computed(() => String(route.params.slug || 'unknown'))

type Article = {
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

const articles = ref<Article[]>([
  {
    slug: 'nuxt3-composition-api',
    title: 'Nuxt 3 Composition API 深入指南',
    summary: '全面解析 Nuxt 3 中的 Composition API 使用方法与最佳实践。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-15',
    readingTime: '8 分钟',
    views: 2340,
    cover: 'https://dummyimage.com/400x250/667eea/ffffff&text=Nuxt3'
  },
  {
    slug: 'pinia-state-management',
    title: 'Pinia 状态管理完全指南',
    summary: '深入理解 Pinia 的核心概念、Store 定义与模块化实践。',
    category: 'Vue',
    author: 'Editor',
    publishedAt: '2026-04-14',
    readingTime: '6 分钟',
    views: 1890,
    cover: 'https://dummyimage.com/400x250/764ba2/ffffff&text=Pinia'
  },
  {
    slug: 'nuxt-seo-optimization',
    title: 'Nuxt 项目 SEO 优化实战',
    summary: '从 meta 标签、结构化数据到 sitemap，全方位提升 Nuxt 站点 SEO。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-13',
    readingTime: '10 分钟',
    views: 3120,
    cover: 'https://dummyimage.com/400x250/4facfe/ffffff&text=SEO'
  },
  {
    slug: 'vue3-reactivity',
    title: 'Vue 3 响应式原理详解',
    summary: '深入理解 Vue 3 的响应式系统，包括 ref、reactive 与 computed。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-12',
    readingTime: '7 分钟',
    views: 2560,
    cover: 'https://dummyimage.com/400x250/667eea/ffffff&text=Reactivity'
  },
  {
    slug: 'nuxt3-server-components',
    title: 'Nuxt 3 服务端组件开发',
    summary: '探索 Nuxt 3 的服务端渲染与 API 路由开发模式。',
    category: 'Vue',
    author: 'Editor',
    publishedAt: '2026-04-11',
    readingTime: '9 分钟',
    views: 1780,
    cover: 'https://dummyimage.com/400x250/764ba2/ffffff&text=Server'
  },
  {
    slug: 'vue3-composables',
    title: 'Vue 3 Composables 最佳实践',
    summary: '使用 Composables 构建可复用逻辑，提升代码组织能力。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-10',
    readingTime: '5 分钟',
    views: 1450,
    cover: 'https://dummyimage.com/400x250/4facfe/ffffff&text=Composables'
  },
  {
    slug: 'nuxt3-deployment',
    title: 'Nuxt 3 项目部署完全指南',
    summary: '从开发到生产环境：Vercel、Netlify、Docker 多种部署方案。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-09',
    readingTime: '12 分钟',
    views: 2890,
    cover: 'https://dummyimage.com/400x250/667eea/ffffff&text=Deploy'
  },
  {
    slug: 'vue3-performance',
    title: 'Vue 3 性能优化技巧',
    summary: '减少包体积、提升渲染性能、懒加载与代码分割实战。',
    category: 'Vue',
    author: 'Editor',
    publishedAt: '2026-04-08',
    readingTime: '8 分钟',
    views: 2210,
    cover: 'https://dummyimage.com/400x250/764ba2/ffffff&text=Performance'
  },
  {
    slug: 'nuxt-modules',
    title: 'Nuxt 模块系统与生态',
    summary: '常用 Nuxt 模块推荐：Pinia、Axios、Image 等核心模块使用。',
    category: 'Vue',
    author: 'Admin',
    publishedAt: '2026-04-07',
    readingTime: '6 分钟',
    views: 1670,
    cover: 'https://dummyimage.com/400x250/4facfe/ffffff&text=Modules'
  }
])

const categoryTitles: Record<string, string> = {
  vue: 'Vue 生态',
  golang: 'Go 后端',
  seo: 'SEO 与 GEO',
  devops: 'DevOps 实践',
  source: 'X站源码',
  tutorial: 'X站教程',
  operation: 'X站运营',
  ai: 'AI 内容'
}

const categoryGradients: Record<string, string> = {
  vue: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
  golang: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
  seo: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
  devops: 'linear-gradient(135deg, #fa709a 0%, #fee140 100%)',
  source: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
  tutorial: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
  operation: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
  ai: 'linear-gradient(135deg, #fa709a 0%, #fee140 100%)'
}

const currentTitle = computed(() => categoryTitles[slug.value] || slug.value)

const currentGradient = computed(() => categoryGradients[slug.value] || 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)')

const currentPage = ref(1)
const itemsPerPage = 6

const totalPages = computed(() => Math.ceil(articles.value.length / itemsPerPage))

const paginatedArticles = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage
  const end = start + itemsPerPage
  return articles.value.slice(start, end)
})

const formatViews = (num: number) => {
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'k'
  }
  return num.toString()
}

const changePage = (page: number) => {
  if (page >= 1 && page <= totalPages.value) {
    currentPage.value = page
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

useSeoMeta({
  title: () => `${currentTitle.value} 专题`,
  description: () => `${currentTitle.value}专题内容，汇总相关文章与教程。`
})
</script>

<template>
  <div class="category-page">
    <section class="category-header" :style="{ background: currentGradient }">
      <div class="header-content">
        <h1>{{ currentTitle }}</h1>
        <p>专题内容聚合</p>
      </div>
    </section>

    <section class="articles-section">
      <div class="articles-list">
        <article v-for="article in paginatedArticles" :key="article.slug" class="article-card">
          <div class="article-cover">
            <NuxtLink :to="`/article/${article.slug}`">
              <img :src="article.cover" :alt="article.title" loading="lazy" />
            </NuxtLink>
          </div>
          <div class="article-content">
            <span class="article-category">{{ article.category }}</span>
            <h2>
              <NuxtLink :to="`/article/${article.slug}`">{{ article.title }}</NuxtLink>
            </h2>
            <p>{{ article.summary }}</p>
            <div class="article-meta">
              <span class="meta-author">{{ article.author }}</span>
              <span class="meta-dot">·</span>
              <span class="meta-date">{{ article.publishedAt }}</span>
              <span class="meta-dot">·</span>
              <span class="meta-views">
                <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
                {{ formatViews(article.views) }}
              </span>
              <span class="meta-dot">·</span>
              <span class="meta-time">{{ article.readingTime }}</span>
            </div>
          </div>
        </article>
      </div>

      <nav v-if="totalPages > 1" class="pagination">
        <button 
          class="page-btn prev" 
          :disabled="currentPage === 1"
          @click="changePage(currentPage - 1)"
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="15 18 9 12 15 6"/>
          </svg>
        </button>
        
        <button
          v-for="page in totalPages"
          :key="page"
          class="page-btn"
          :class="{ active: page === currentPage }"
          @click="changePage(page)"
        >
          {{ page }}
        </button>
        
        <button 
          class="page-btn next" 
          :disabled="currentPage === totalPages"
          @click="changePage(currentPage + 1)"
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline points="9 18 15 12 9 6"/>
          </svg>
        </button>
      </nav>
    </section>
  </div>
</template>

<style scoped>
.category-page {
  padding-bottom: 40px;
}

.category-header {
  padding: 48px 24px;
  text-align: center;
  color: white;
  margin-bottom: 32px;
}

.header-content h1 {
  margin: 0 0 8px;
  font-size: 32px;
  font-weight: 600;
}

.header-content p {
  margin: 0;
  opacity: 0.9;
  font-size: 16px;
}

.articles-section {
  max-width: 1100px;
  margin: 0 auto;
  padding: 0 24px;
}

.articles-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.article-card {
  display: flex;
  gap: 20px;
  padding: 20px;
  background: white;
  border: 1px solid rgba(229, 231, 235, 0.8);
  border-radius: 12px;
  transition: all 0.2s;
}

.article-card:hover {
  border-color: #fed7aa;
  box-shadow: 0 8px 24px rgba(255, 122, 24, 0.1);
  transform: translateY(-2px);
}

.article-cover {
  width: 200px;
  height: 140px;
  border-radius: 10px;
  overflow: hidden;
  flex-shrink: 0;
}

.article-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.2s;
}

.article-card:hover .article-cover img {
  transform: scale(1.05);
}

.article-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.article-category {
  display: inline-block;
  padding: 4px 10px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  font-size: 12px;
  font-weight: 500;
  border-radius: 6px;
  width: fit-content;
  margin-bottom: 10px;
}

.article-content h2 {
  margin: 0 0 8px;
  font-size: 18px;
  line-height: 1.4;
}

.article-content h2 a {
  color: #1f2937;
  text-decoration: none;
  transition: color 0.2s;
}

.article-content h2 a:hover {
  color: #f35334;
}

.article-content p {
  margin: 0 0 12px;
  flex: 1;
  font-size: 14px;
  color: #6b7280;
  line-height: 1.6;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.article-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 13px;
  color: #9ca3af;
}

.meta-dot {
  color: #d1d5db;
}

.meta-views {
  display: flex;
  align-items: center;
  gap: 4px;
}

.meta-views svg {
  color: #d1d5db;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  margin-top: 40px;
}

.page-btn {
  min-width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 12px;
  border: 1px solid rgba(229, 231, 235, 0.9);
  background: white;
  border-radius: 10px;
  font-size: 14px;
  color: #6b7280;
  cursor: pointer;
  transition: all 0.2s;
}

.page-btn:hover:not(:disabled) {
  border-color: #ff7a18;
  color: #ff7a18;
}

.page-btn.active {
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  border-color: transparent;
  color: white;
  font-weight: 600;
}

.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.page-btn.prev,
.page-btn.next {
  padding: 0;
}

@media (max-width: 767px) {
  .category-header {
    padding: 32px 16px;
  }

  .header-content h1 {
    font-size: 24px;
  }

  .articles-section {
    padding: 0 16px;
  }

  .article-card {
    flex-direction: column;
    padding: 14px;
  }

  .article-cover {
    width: 100%;
    height: 160px;
  }

  .article-content h2 {
    font-size: 16px;
  }

  .article-meta {
    font-size: 12px;
    gap: 4px;
  }

  .pagination {
    gap: 6px;
  }

  .page-btn {
    min-width: 36px;
    height: 36px;
    font-size: 13px;
  }
}
</style>