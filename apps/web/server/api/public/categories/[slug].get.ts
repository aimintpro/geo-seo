import { createError } from 'h3'

export default defineEventHandler(async (event) => {
  const slug = getRouterParam(event, 'slug')

  const mockCategories: Record<string, any> = {
    tutorial: {
      slug: 'tutorial',
      name: '教程',
      description: '各类技术教程文章',
      articles: [
        { title: 'Nuxt 3 完全指南', slug: 'nuxt3-guide', summary: '从入门到精通的 Nuxt 3 教程', views: 2341, publishedAt: '2026-04-15' },
        { title: 'Vue 3 组合式 API', slug: 'vue3-composition', summary: '深入理解 Vue 3 组合式 API', views: 1890, publishedAt: '2026-04-10' }
      ],
      total: 2
    },
    resource: {
      slug: 'resource',
      name: '资源',
      description: '开发资源和工具推荐',
      articles: [
        { title: '优质开发工具汇总', slug: 'dev-tools', summary: '精选开发工具推荐', views: 1567, publishedAt: '2026-04-08' }
      ],
      total: 1
    },
    operation: {
      slug: 'operation',
      name: '运营',
      description: '内容运营和增长策略',
      articles: [
        { title: '内容运营实战指南', slug: 'content-ops', summary: '从零开始的内容运营指南', views: 1234, publishedAt: '2026-04-12' }
      ],
      total: 1
    },
    source: {
      slug: 'source',
      name: '资源',
      description: '开发资源和工具推荐',
      articles: [
        { title: '优质开发工具汇总', slug: 'dev-tools', summary: '精选开发工具推荐', views: 1567, publishedAt: '2026-04-08' }
      ],
      total: 1
    }
  }

  const category = mockCategories[slug || '']

  if (!category) {
    throw createError({ statusCode: 404, statusMessage: 'Category not found' })
  }

  return {
    code: 0,
    message: 'ok',
    data: category
  }
})
