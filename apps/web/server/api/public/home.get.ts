import type { HomePayload } from '../../types/content'

export default defineEventHandler(async (event) => {
  return {
    code: 0,
    message: 'ok',
    data: getMockPayload()
  }
})

function getMockPayload(): HomePayload {
  return {
    topCards: [
      {
        title: 'SEO 与 GEO 双优化内容架构实战',
        excerpt: '从 meta 到结构化数据，再到 AI 摘要输出，搭建可被搜索与生成式引擎同时理解的网站。',
        tag: 'SEO / GEO',
        articleSlug: 'seo-geo-content-architecture'
      },
      {
        title: 'AI 自动内容增强工作流',
        excerpt: '后台一键生成摘要、FAQ、要点结论，提升内容生产效率并强化页面可读性。',
        tag: 'AI 内容',
        articleSlug: 'ai-content-enhancement-workflow'
      },
      {
        title: 'Go + Vue 后台系统从 0 到 1',
        excerpt: '完整覆盖文章发布、权限体系、媒体库和流量分析模块。',
        tag: 'CMS',
        articleSlug: 'go-vue-admin-from-zero'
      }
    ],
    spotlightPosts: [
      {
        label: 'SEO',
        title: 'SEO 与 GEO 双优化内容架构实战',
        desc: '从 meta 到结构化数据，搭建可被搜索与生成式引擎同时理解的网站。',
        articleSlug: 'seo-geo-content-architecture'
      },
      {
        label: 'AI 内容',
        title: 'AI 自动内容增强工作流',
        desc: '后台一键生成摘要、FAQ、要点结论。',
        articleSlug: 'ai-content-enhancement-workflow'
      },
      {
        label: 'CMS',
        title: 'Go + Vue 后台系统从 0 到 1',
        desc: '完整覆盖文章发布、权限体系、媒体库和流量分析模块。',
        articleSlug: 'go-vue-admin-from-zero'
      }
    ],
    postFeed: [
      {
        title: 'SEO 与 GEO 双优化内容架构实战',
        slug: 'seo-geo-content-architecture',
        category: 'SEO',
        summary: '从 meta 到结构化数据，再到 AI 摘要输出。',
        views: 2321,
        comments: 8,
        publishedAt: '2026-04-18'
      },
      {
        title: 'AI 自动内容增强工作流',
        slug: 'ai-content-enhancement-workflow',
        category: 'AI 内容',
        summary: '后台一键生成摘要、FAQ、要点结论。',
        views: 1890,
        comments: 5,
        publishedAt: '2026-04-17'
      },
      {
        title: 'Go + Vue 后台系统从 0 到 1',
        slug: 'go-vue-admin-from-zero',
        category: 'CMS',
        summary: '完整覆盖文章发布、权限体系、媒体库和流量分析。',
        views: 1468,
        comments: 3,
        publishedAt: '2026-04-16'
      }
    ],
    latestList: [
      'SEO 与 GEO 双优化内容架构实战',
      'AI 自动内容增强工作流',
      'Go + Vue 后台系统从 0 到 1'
    ],
    noticeItems: [
      '系统已更新至 v2.0，支持 GEO AI 摘要生成',
      '新增文章标签管理和专题聚合功能',
      '修复了若干 SEO 结构化数据问题'
    ]
  }
}
