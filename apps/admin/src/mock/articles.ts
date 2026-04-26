import { MockMethod } from 'vite-plugin-mock'
import type { Article, CreateArticleRequest, UpdateArticleRequest } from '../types/content'

const articles: Article[] = [
  {
    id: 1,
    title: 'SEO 与 GEO 双优化内容架构实战',
    slug: 'seo-geo-content-architecture',
    excerpt: '从 meta 到结构化数据，再到 AI 摘要输出，搭建可被搜索与生成式引擎同时理解的网站。',
    content: '首先要明确站点内容的核心主题边界，避免栏目混乱导致收录质量下降。\n\n文章页面建议同时输出 title、description、canonical、Open Graph 与 Article JSON-LD。\n\n在 GEO 维度，需要提供 AI Summary、FAQ、Key Takeaways 等机器可理解结构。\n\n内容更新策略建议按专题维度推进，形成高密度、可互链的知识网络。',
    cover_image: 'https://dummyimage.com/1200x675/f97316/ffffff&text=SEO+GEO',
    status: 'published',
    published_at: '2026-04-18T10:00:00Z',
    views: 2321,
    comments: 45,
    reading_time: 8,
    seo_title: 'SEO与GEO双优化内容架构实战指南',
    seo_description: '深入探讨如何同时优化传统SEO和生成式引擎优化(GEO)，提升网站在搜索引擎和AI平台的双重可见性。',
    ai_summary: '本文介绍了SEO与GEO双优化的内容架构实战方法，强调了结构化数据、AI摘要和FAQ的重要性。',
    category_id: 1,
    category_name: 'SEO',
    tags: ['SEO', 'GEO', '结构化数据', '内容优化'],
    created_at: '2026-04-15T08:00:00Z',
    updated_at: '2026-04-18T10:00:00Z'
  },
  {
    id: 2,
    title: 'AI 自动内容增强工作流',
    slug: 'ai-content-enhancement-workflow',
    excerpt: '后台一键生成摘要、FAQ、要点结论，提升内容生产效率并强化页面可读性。',
    content: '内容增强工作流分为素材收集、初稿生成、事实校验、结构化输出四个阶段。\n\n在后台编辑器中应保留人工审核入口，确保生成内容符合站点风格与合规要求。\n\n建议记录每次增强操作日志，为后续效果分析和优化提供依据。',
    cover_image: 'https://dummyimage.com/1200x675/7c3aed/ffffff&text=AI+Content',
    status: 'published',
    published_at: '2026-04-17T14:30:00Z',
    views: 1890,
    comments: 32,
    reading_time: 6,
    seo_title: 'AI自动内容增强工作流完整指南',
    seo_description: '了解如何利用AI技术自动化内容增强流程，包括摘要生成、FAQ创建和结构化数据输出。',
    ai_summary: '本文详细介绍了AI驱动的内容增强工作流，覆盖从素材收集到结构化输出的完整流程。',
    category_id: 2,
    category_name: 'AI内容',
    tags: ['AI', '内容生产', '运营效率'],
    created_at: '2026-04-14T09:00:00Z',
    updated_at: '2026-04-17T14:30:00Z'
  },
  {
    id: 3,
    title: 'Go + Vue 后台系统从 0 到 1',
    slug: 'go-vue-admin-from-zero',
    excerpt: '完整覆盖文章发布、权限体系、媒体库和流量分析模块。',
    content: '后台系统建议采用模块化设计，内容中心、SEO中心、用户权限中心解耦开发。\n\n接口层采用统一响应结构，便于前端构建一致的数据处理逻辑。\n\n统计模块建议先做 PV/UV 与来源渠道，再逐步扩展转化漏斗分析。',
    cover_image: 'https://dummyimage.com/1200x675/0f172a/ffffff&text=Go+Vue+Admin',
    status: 'published',
    published_at: '2026-04-16T16:00:00Z',
    views: 1468,
    comments: 28,
    reading_time: 9,
    seo_title: 'Go + Vue 后台管理系统开发实战',
    seo_description: '使用Go和Vue从零开始构建完整的CMS后台系统，包含文章管理、权限控制和数据分析功能。',
    ai_summary: '本文记录了使用Go后端和Vue前端构建后台管理系统的完整过程。',
    category_id: 3,
    category_name: 'CMS',
    tags: ['Go', 'Vue', '后台系统', 'CMS'],
    created_at: '2026-04-13T10:30:00Z',
    updated_at: '2026-04-16T16:00:00Z'
  },
  {
    id: 4,
    title: 'Vue 3 Composition API 最佳实践',
    slug: 'vue3-composition-api-best-practices',
    excerpt: '深入理解 Vue 3 Composition API 的设计理念，掌握组件逻辑复用的新方式。',
    content: 'Composition API 提供了更好的逻辑复用能力，通过 composables 可以轻松共享状态逻辑。\n\nsetup 函数是 Composition API 的核心，所有的组件逻辑都在这里定义。\n\n响应式系统基于 Proxy 实现，比 Vue 2 的 Object.defineProperty 更强大。',
    cover_image: 'https://dummyimage.com/1200x675/42b883/ffffff&text=Vue3+API',
    status: 'draft',
    published_at: null,
    views: 0,
    comments: 0,
    reading_time: 10,
    seo_title: 'Vue 3 Composition API 最佳实践指南',
    seo_description: '深入探索 Vue 3 Composition API 的使用技巧和最佳实践。',
    ai_summary: '本文总结了 Vue 3 Composition API 的核心概念和使用技巧。',
    category_id: 4,
    category_name: '前端开发',
    tags: ['Vue', '前端', 'JavaScript'],
    created_at: '2026-04-19T08:00:00Z',
    updated_at: '2026-04-19T08:00:00Z'
  },
  {
    id: 5,
    title: 'TypeScript 类型体操入门',
    slug: 'typescript-type manipulation-basics',
    excerpt: '掌握 TypeScript 高级类型技巧，提升代码类型安全性和可维护性。',
    content: 'TypeScript 的类型系统是图灵完备的，可以实现复杂的类型计算。\n\n条件类型、映射类型、模板字面量类型是三个最强大的类型工具。\n\n合理的类型设计可以让 IDE 提供更好的智能提示。',
    cover_image: 'https://dummyimage.com/1200x675/3178c6/ffffff&text=TypeScript',
    status: 'scheduled',
    published_at: '2026-04-25T09:00:00Z',
    views: 0,
    comments: 0,
    reading_time: 12,
    seo_title: 'TypeScript 类型体操完全指南',
    seo_description: '学习 TypeScript 高级类型技巧，掌握类型系统的强大能力。',
    ai_summary: '本文介绍了 TypeScript 高级类型的核心概念和实用技巧。',
    category_id: 4,
    category_name: '前端开发',
    tags: ['TypeScript', '前端', '类型系统'],
    created_at: '2026-04-18T11:00:00Z',
    updated_at: '2026-04-19T08:30:00Z'
  },
  {
    id: 6,
    title: 'Docker 容器化部署实战',
    slug: 'docker-container-deployment-guide',
    excerpt: '从镜像构建到容器编排，全面掌握 Docker 在生产环境的使用。',
    content: 'Docker 简化了应用的打包、分发和运行流程。\n\n多阶段构建可以显著减小镜像体积。\n\nDocker Compose 适合本地开发和测试环境。',
    cover_image: 'https://dummyimage.com/1200x675/2496ed/ffffff&text=Docker',
    status: 'published',
    published_at: '2026-04-12T10:00:00Z',
    views: 2156,
    comments: 38,
    reading_time: 11,
    seo_title: 'Docker 容器化部署完整指南',
    seo_description: '详细介绍 Docker 的使用方法，包括镜像构建、容器管理和编排工具。',
    ai_summary: '本文全面介绍了 Docker 容器化技术的实战应用。',
    category_id: 5,
    category_name: 'DevOps',
    tags: ['Docker', 'DevOps', '容器化'],
    created_at: '2026-04-10T09:00:00Z',
    updated_at: '2026-04-12T10:00:00Z'
  }
]

let articleIdCounter = 7

export default [
  {
    url: '/api/v1/articles',
    method: 'get',
    response: ({ query }: { query: { page?: string; page_size?: string; search?: string; category?: string; status?: string } }) => {
      const page = parseInt(query.page || '1')
      const pageSize = parseInt(query.page_size || '10')
      const search = query.search?.toLowerCase()
      const category = query.category
      const status = query.status

      let filteredArticles = [...articles]

      if (search) {
        filteredArticles = filteredArticles.filter(a =>
          a.title.toLowerCase().includes(search) ||
          a.excerpt.toLowerCase().includes(search) ||
          a.content.toLowerCase().includes(search)
        )
      }

      if (category) {
        filteredArticles = filteredArticles.filter(a => a.category_id === parseInt(category))
      }

      if (status) {
        filteredArticles = filteredArticles.filter(a => a.status === status)
      }

      const total = filteredArticles.length
      const totalPages = Math.ceil(total / pageSize)
      const start = (page - 1) * pageSize
      const end = start + pageSize
      const items = filteredArticles.slice(start, end)

      return {
        code: 200,
        message: '获取文章列表成功',
        data: {
          items,
          total,
          page,
          page_size: pageSize,
          total_pages: totalPages
        }
      }
    }
  },
  {
    url: '/api/v1/articles/:id',
    method: 'get',
    response: ({ params }: { params: { id: string } }) => {
      const id = parseInt(params.id)
      const article = articles.find(a => a.id === id)

      if (!article) {
        return {
          code: 404,
          message: '文章不存在',
          data: null
        }
      }

      return {
        code: 200,
        message: '获取文章详情成功',
        data: article
      }
    }
  },
  {
    url: '/api/v1/articles',
    method: 'post',
    response: ({ body }: { body: CreateArticleRequest }) => {
      const newArticle: Article = {
        id: articleIdCounter++,
        title: body.title,
        slug: body.slug || body.title.toLowerCase().replace(/\s+/g, '-'),
        excerpt: body.excerpt || '',
        content: body.content || '',
        cover_image: body.cover_image || '',
        status: body.status || 'draft',
        published_at: body.status === 'published' ? new Date().toISOString() : null,
        views: 0,
        comments: 0,
        reading_time: Math.ceil((body.content?.length || 0) / 500),
        seo_title: body.seo_title || body.title,
        seo_description: body.seo_description || body.excerpt || '',
        ai_summary: body.ai_summary || '',
        category_id: body.category_id || 1,
        category_name: '未分类',
        tags: [],
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }

      articles.unshift(newArticle)

      return {
        code: 201,
        message: '创建文章成功',
        data: newArticle
      }
    }
  },
  {
    url: '/api/v1/articles/:id',
    method: 'put',
    response: ({ params, body }: { params: { id: string }; body: UpdateArticleRequest }) => {
      const id = parseInt(params.id)
      const index = articles.findIndex(a => a.id === id)

      if (index === -1) {
        return {
          code: 404,
          message: '文章不存在',
          data: null
        }
      }

      const article = articles[index]
      const updatedArticle: Article = {
        ...article,
        ...body,
        reading_time: body.content ? Math.ceil(body.content.length / 500) : article.reading_time,
        updated_at: new Date().toISOString()
      }

      if (body.status === 'published' && !article.published_at) {
        updatedArticle.published_at = new Date().toISOString()
      }

      articles[index] = updatedArticle

      return {
        code: 200,
        message: '更新文章成功',
        data: updatedArticle
      }
    }
  },
  {
    url: '/api/v1/articles/:id',
    method: 'delete',
    response: ({ params }: { params: { id: string } }) => {
      const id = parseInt(params.id)
      const index = articles.findIndex(a => a.id === id)

      if (index === -1) {
        return {
          code: 404,
          message: '文章不存在',
          data: null
        }
      }

      articles.splice(index, 1)

      return {
        code: 200,
        message: '删除文章成功',
        data: null
      }
    }
  }
] as MockMethod[]
