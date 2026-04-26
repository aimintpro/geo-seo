import type { ArticleDetail, HomePayload } from '../../types/content'

const articles: ArticleDetail[] = [
  {
    slug: 'seo-geo-content-architecture',
    title: 'SEO 与 GEO 双优化内容架构实战',
    summary: '从 meta 到结构化数据，再到 AI 摘要输出，搭建可被搜索与生成式引擎同时理解的网站。',
    content: [
      '首先要明确站点内容的核心主题边界，避免栏目混乱导致收录质量下降。',
      '文章页面建议同时输出 title、description、canonical、Open Graph 与 Article JSON-LD。',
      '在 GEO 维度，需要提供 AI Summary、FAQ、Key Takeaways 等机器可理解结构。',
      '内容更新策略建议按专题维度推进，形成高密度、可互链的知识网络。'
    ],
    cover: 'https://dummyimage.com/1200x675/f97316/ffffff&text=SEO+GEO',
    category: 'SEO',
    categorySlug: 'seo',
    tags: ['SEO', 'GEO', '结构化数据'],
    author: 'Admin',
    publishedAt: '2026-04-18',
    updatedAt: '2026-04-18',
    readingTime: '8 分钟',
    views: 2321,
    faq: [
      {
        question: 'GEO 和传统 SEO 有什么区别？',
        answer: 'SEO 主要面向搜索引擎排名，GEO 更强调内容被 AI 引擎理解、摘要和引用的能力。'
      },
      {
        question: '博客站点如何快速实现 GEO？',
        answer: '优先补齐文章摘要、FAQ、结论段、作者与更新时间，再输出标准 JSON-LD。'
      }
    ]
  },
  {
    slug: 'ai-content-enhancement-workflow',
    title: 'AI 自动内容增强工作流',
    summary: '后台一键生成摘要、FAQ、要点结论，提升内容生产效率并强化页面可读性。',
    content: [
      '内容增强工作流分为素材收集、初稿生成、事实校验、结构化输出四个阶段。',
      '在后台编辑器中应保留人工审核入口，确保生成内容符合站点风格与合规要求。',
      '建议记录每次增强操作日志，为后续效果分析和优化提供依据。'
    ],
    cover: 'https://dummyimage.com/1200x675/7c3aed/ffffff&text=AI+Content',
    category: 'AI 内容',
    categorySlug: 'ai',
    tags: ['AI', '内容生产', '运营'],
    author: 'Editor',
    publishedAt: '2026-04-17',
    updatedAt: '2026-04-18',
    readingTime: '6 分钟',
    views: 1890,
    faq: [
      {
        question: 'AI 生成内容需要人工审核吗？',
        answer: '需要。建议把事实核验、术语统一和语气一致性作为审核重点。'
      }
    ]
  },
  {
    slug: 'go-vue-admin-from-zero',
    title: 'Go + Vue 后台系统从 0 到 1',
    summary: '完整覆盖文章发布、权限体系、媒体库和流量分析模块。',
    content: [
      '后台系统建议采用模块化设计，内容中心、SEO 中心、用户权限中心解耦开发。',
      '接口层采用统一响应结构，便于前端构建一致的数据处理逻辑。',
      '统计模块建议先做 PV/UV 与来源渠道，再逐步扩展转化漏斗分析。'
    ],
    cover: 'https://dummyimage.com/1200x675/0f172a/ffffff&text=Go+Vue+Admin',
    category: 'CMS',
    categorySlug: 'cms',
    tags: ['Go', 'Vue', '后台系统'],
    author: 'System',
    publishedAt: '2026-04-16',
    updatedAt: '2026-04-17',
    readingTime: '9 分钟',
    views: 1468,
    faq: [
      {
        question: '为什么后台建议独立于前台站点？',
        answer: '因为后台交互复杂、权限要求高，独立部署更利于维护和团队协作。'
      }
    ]
  }
]

const homePayload: HomePayload = {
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
      title: '【首发】X 站公告：站点全面升级 AI 内容生成中心',
      desc: '全新后台支持批量内容增强，自动生成摘要、FAQ 与结构化数据。',
      label: '公告',
      articleSlug: 'ai-content-enhancement-workflow'
    },
    {
      title: '【新手必看】从 0 配置可收录首页与文章页',
      desc: '一步步完成栏目配置、meta 设置、canonical 策略与 sitemap 输出。',
      label: '教程',
      articleSlug: 'seo-geo-content-architecture'
    }
  ],
  postFeed: [
    {
      slug: 'seo-geo-content-architecture',
      title: '【X站长公告】X站最新地址改版通知',
      summary: '这是一篇用于演示首页文章流的样例内容，后续将由 Go API 驱动。',
      views: '1.9k',
      comments: 32,
      category: '公告',
      publishedAt: '1 小时前'
    },
    {
      slug: 'go-vue-admin-from-zero',
      title: '【开干教程】招财联盟，返利 70%，试做 SEO + 站群',
      summary: '该区域用于展示文章摘要、关键词和内部推荐链接。',
      views: '1.7k',
      comments: 25,
      category: '教程',
      publishedAt: '3 小时前'
    },
    {
      slug: 'ai-content-enhancement-workflow',
      title: 'AI 驱动的站内搜索实践：关键词日志到推荐链路',
      summary: '通过日志分析与内容标签体系提升站内搜索体验。',
      views: '1.4k',
      comments: 18,
      category: 'SEO',
      publishedAt: '5 小时前'
    }
  ],
  latestList: [
    '这项内容发布 SOP 让编辑效率提升 3 倍',
    '深度解读：GEO 与传统 SEO 的协同策略',
    '文章详情页应包含哪些结构化字段',
    '提升首屏速度的 8 条实战建议',
    '构建站群专题时必须规避的风险'
  ],
  noticeItems: [
    'X站公告：防丢失请收藏备用网址，避免访问中断。',
    '本周新增 GEO 教程专区，持续更新 AI 内容优化案例。',
    '后台文章系统已支持草稿自动保存和定时发布。'
  ]
}

export function getHomePayload(): HomePayload {
  return homePayload
}

export function getArticleBySlug(slug: string): ArticleDetail | undefined {
  return articles.find((item) => item.slug === slug)
}
