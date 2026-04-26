# SEO 和 GEO 优化实施计划

## 一、现状分析

### 已有的 SEO 实现
- ✅ Sitemap 生成（@nuxtjs/sitemap + 后端 Go 实现）
- ✅ Robots.txt 动态生成
- ✅ RSS Feed（后端 Go 实现，需要前端路由）
- ✅ JSON-LD 结构化数据（WebSite, Article, FAQPage）
- ✅ Open Graph, Twitter Card meta 标签
- ✅ Canonical URL 支持
- ✅ 文章级 SEO 配置（seo_title, seo_description）

### 已有的 GEO 实现
- ✅ GEO 字段（ai_summary, key_takeaways, entity_keywords, faq_items, content_outline）
- ✅ GEO 服务（自动生成摘要、FAQ、关键要点、实体识别）
- ✅ FAQPage 结构化数据

### 需要补充的内容
- ❌ OpenSearch 描述文件
- ❌ RSS Feed 前端路由
- ❌ 更多结构化数据类型（Organization, BreadcrumbList, CollectionPage）
- ❌ 安全和 AI 爬虫配置文件（security.txt, AI-Bot 指令）
- ❌ 专门的 GEO API 端点（供 AI 引用）
- ❌ 内容切片和知识聚合 API
- ❌ .well-known 目录配置文件
- ❌ Article 页面 BreadcrumbList 结构化数据

---

## 二、实施步骤

### 阶段 1：SEO 核心配置文件（前端 Nuxt）

#### 1.1 添加 OpenSearch 描述文件
- **文件**: `apps/web/public/opensearch.xml`
- **内容**: 
  - 搜索表单描述
  - 搜索建议
  - 站点名称和描述
- **目的**: 允许浏览器将站点搜索添加到搜索栏

#### 1.2 完善 robots.txt
- **文件**: `apps/web/server/routes/robots.txt.get.ts`
- **增强内容**:
  - 添加 AI 爬虫指令（GPTBot, ClaudeBot, Google-Extended, CCBot）
  - 添加 Bing 的 AI 爬虫指令
  - 更详细的爬虫延迟和抓取规则
  - 添加站点地图引用

#### 1.3 创建安全配置文件
- **文件**: `apps/web/public/.well-known/security.txt`
- **内容**:
  - 联系信息
  - 安全政策链接
  - PGP 密钥（可选）
- **路由**: `apps/web/server/routes/.well-known/security.txt.get.ts`

#### 1.4 创建 AI 使用政策文件
- **文件**: `apps/web/public/ai-content-policy.txt` 或 `.well-known/ai-content-policy.txt`
- **内容**:
  - 明确 AI 爬虫的访问权限
  - 内容使用条款
  - 引用的规范要求

### 阶段 2：结构化数据增强（前端）

#### 2.1 添加 Organization 结构化数据
- **组件**: `apps/web/components/seo/OrganizationSchema.vue`
- **内容**:
  - 组织信息（名称、Logo、联系方式）
  - 社交媒体链接
  - 版权信息
- **注入位置**: layout 的 default.vue

#### 2.2 添加 BreadcrumbList 结构化数据
- **组件**: `apps/web/components/seo/BreadcrumbSchema.vue`
- **内容**:
  - 首页 > 分类 > 文章标题
  - 支持分类页、标签页、专题页
- **注入位置**: 各页面的 Head

#### 2.3 添加 CollectionPage 结构化数据
- **组件**: `apps/web/components/seo/CollectionPageSchema.vue`
- **内容**:
  - 分类页和专题页的内容列表
  - 文章排序信息
- **注入位置**: 分类页、专题页

#### 2.4 增强 ArticleSchema 组件
- **文件**: `apps/web/components/seo/ArticleSchema.vue`
- **增强内容**:
  - 添加 `articleBody` 字段（可选，根据内容长度）
  - 添加 `wordCount` 字段
  - 添加 `timeRequired` 字段
  - 添加 `keywords` 字段
  - 添加 `about` 实体识别

#### 2.5 创建 WebSite Schema 增强版
- **文件**: `apps/web/components/seo/WebSiteSchema.vue`
- **增强内容**:
  - 添加 `potentialAction` 搜索操作
  - 添加 `sameAs` 社交链接
  - 添加站点分析工具集成

### 阶段 3：RSS Feed 和 Sitemap 路由

#### 3.1 添加 RSS Feed API 路由
- **文件**: `apps/web/server/routes/rss.xml.get.ts`
- **功能**:
  - 调用后端 RSS API
  - 缓存机制（1小时）
  - 正确的 content-type
- **端点**: `/rss.xml`

#### 3.2 增强 Sitemap 路由
- **文件**: `apps/web/server/routes/sitemap.xml.get.ts`
- **增强内容**:
  - 分类页面链接
  - 标签页面链接
  - 专题页面链接
  - 关于页面
  - 确保与后端 sitemap 生成一致

#### 3.3 创建 sitemap 源数据路由
- **文件**: `apps/web/server/routes/api/sitemap/urls.get.ts`
- **功能**:
  - 提供动态 sitemap 所需的 URL 列表
  - 支持 @nuxtjs/sitemap 模块

### 阶段 4：GEO API 端点（供 AI 使用）

#### 4.1 创建 AI 可读内容 API
- **文件**: `apps/web/server/routes/api/public/articles/[slug]/summary.get.ts`
- **端点**: `/api/public/articles/:slug/summary`
- **响应格式**:
  ```json
  {
    "title": "文章标题",
    "summary": "150-200字的AI摘要",
    "keyTakeaways": ["要点1", "要点2", "要点3"],
    "targetAudience": "目标读者",
    "readingTime": 5,
    "faq": [
      {"question": "问题1", "answer": "答案1"}
    ],
    "entities": [
      {"name": "技术名词", "type": "技术"},
      {"name": "工具名称", "type": "工具"}
    ],
    "outline": {
      "title": "目录",
      "sections": [
        {"heading": "章节1", "level": 2},
        {"heading": "子章节1.1", "level": 3}
      ]
    }
  }
  ```

#### 4.2 创建结构化内容 API
- **文件**: `apps/web/server/routes/api/public/articles/[slug]/structured.get.ts`
- **端点**: `/api/public/articles/:slug/structured`
- **功能**:
  - 返回完整的 JSON-LD 结构
  - 返回 Schema.org 兼容格式
  - 便于 AI 解析和引用

#### 4.3 创建内容切片 API
- **文件**: `apps/web/server/routes/api/public/articles/[slug]/chunks.get.ts`
- **端点**: `/api/public/articles/:slug/chunks`
- **功能**:
  - 按段落或主题切片
  - 返回可独立引用的内容块
  - 便于 RAG 和知识库构建

#### 4.4 创建 FAQ API
- **文件**: `apps/web/server/routes/api/public/articles/[slug]/faq.get.ts`
- **端点**: `/api/public/articles/:slug/faq`
- **功能**:
  - 返回文章关联的 FAQ
  - JSON-LD 格式
  - 支持 AMP 和结构化数据

#### 4.5 创建分类内容聚合 API
- **文件**: `apps/web/server/routes/api/public/categories/[slug]/feed.get.ts`
- **端点**: `/api/public/categories/:slug/feed`
- **功能**:
  - 返回分类下的最新文章
  - 统一摘要格式
  - 便于 AI 理解主题权威性

### 阶段 5：Meta 标签和 Head 优化

#### 5.1 创建 SEO Meta 组件
- **组件**: `apps/web/components/seo/ArticleMeta.vue`
- **功能**:
  - 自动生成 Open Graph 标签
  - 自动生成 Twitter Card
  - 自动生成 article:author, article:published_time 等
  - 添加 GEO 相关的 meta 标签

#### 5.2 创建 GEO Meta 组件
- **组件**: `apps/web/components/seo/GeoMeta.vue`
- **功能**:
  - 添加 `ai-content-type` 等自定义标签（可选）
  - 添加结构化引用标记
  - 添加可提取的元数据

#### 5.3 增强 Nuxt 配置
- **文件**: `apps/web/nuxt.config.ts`
- **增强内容**:
  - 添加 link rel="alternate" type="application/rss+xml"
  - 添加 link rel="search" type="application/opensearchdescription+xml"
  - 添加 link rel="canonical"
  - 配置默认的 meta 标签

### 阶段 6：性能和安全优化

#### 6.1 添加 HTML lang 属性
- 确保 `htmlAttrs: { lang: 'zh-CN' }`
- 文章页可设置为具体语言

#### 6.2 添加 Viewport 优化
- 验证 viewport meta 标签
- 支持移动端 SEO

#### 6.3 添加 DNS 预取
- 预取 CDN 和外部资源域名
- 提升页面加载速度

#### 6.4 创建浏览器配置文件
- **文件**: `apps/web/public/browserconfig.xml`
- **内容**: MS 磁贴颜色和图标
- **文件**: `apps/web/public/manifest.json`
- **内容**: PWA 配置

### 阶段 7：文档和配置

#### 7.1 创建 SEO 配置文档
- **文件**: `docs/seo-guide.md`
- **内容**:
  - SEO 最佳实践
  - GEO 优化指南
  - 结构化数据使用说明
  - API 文档

#### 7.2 更新环境变量配置
- **文件**: `apps/web/.env.example`
- **添加**:
  - `NUXT_PUBLIC_SITE_DESCRIPTION` - 站点描述
  - `NUXT_PUBLIC_SITE_KEYWORDS` - 站点关键词
  - `NUXT_PUBLIC_GEO_ENABLED` - 是否启用 GEO 功能

#### 7.3 创建 SEO 工具类
- **文件**: `apps/web/utils/seo.ts`
- **功能**:
  - 生成 SEO 友好的 URL
  - 生成 meta 标签
  - 验证结构化数据

---

## 三、实施优先级

### 高优先级（必须实现）
1. ✅ 增强 robots.txt（添加 AI 爬虫指令）
2. ✅ 添加 Organization 结构化数据
3. ✅ 增强 Article 结构化数据
4. ✅ 创建 AI 可读内容 API
5. ✅ 增强 Nuxt meta 配置

### 中优先级（重要）
1. ✅ 添加 BreadcrumbList 结构化数据
2. ✅ 完善 RSS Feed 路由
3. ✅ 创建 FAQ API
4. ✅ 添加 OpenSearch
5. ✅ 创建 security.txt

### 低优先级（可选）
1. ✅ 创建 CollectionPage 结构化数据
2. ✅ 内容切片 API
3. ✅ PWA manifest 配置
4. ✅ SEO 工具类
5. ✅ 完整文档

---

## 四、测试和验证

### 工具清单
1. **Google Rich Results Test**: https://search.google.com/test/rich-results
2. **Schema.org Validator**: https://validator.schema.org/
3. **Google PageSpeed Insights**: https://pagespeed.web.dev/
4. **GTmetrix**: https://gtmetrix.com/
5. **Yandex Webmaster**: https://webmaster.yandex.com/

### 测试步骤
1. 部署后使用 Google Rich Results Test 验证结构化数据
2. 使用 Schema.org Validator 检查所有 JSON-LD
3. 检查 robots.txt 是否正确
4. 验证 sitemap.xml 是否完整
5. 测试 RSS feed 是否可用
6. 测试 AI API 端点响应

---

## 五、预期效果

### SEO 效果
- ✅ 提升搜索引擎索引覆盖率
- ✅ 增强搜索结果展示效果（富媒体卡片）
- ✅ 提高页面加载速度
- ✅ 改善移动端 SEO

### GEO 效果
- ✅ AI 爬虫能够更好地理解和引用内容
- ✅ 提供结构化的、可验证的内容格式
- ✅ 支持 RAG 和知识库构建
- ✅ 增强内容的可发现性

---

## 六、文件清单

### 新增文件
```
apps/web/
├── public/
│   ├── opensearch.xml
│   ├── browserconfig.xml
│   ├── manifest.json
│   └── .well-known/
│       └── security.txt
├── components/
│   └── seo/
│       ├── OrganizationSchema.vue
│       ├── BreadcrumbSchema.vue
│       ├── CollectionPageSchema.vue
│       ├── ArticleMeta.vue
│       └── GeoMeta.vue
├── server/
│   └── routes/
│       ├── rss.xml.get.ts
│       ├── sitemap.xml.get.ts
│       ├── api/
│       │   ├── sitemap/
│       │   │   └── urls.get.ts
│       │   └── public/
│       │       └── articles/
│       │           └── [slug]/
│       │               ├── summary.get.ts
│       │               ├── structured.get.ts
│       │               ├── chunks.get.ts
│       │               └── faq.get.ts
│       └── .well-known/
│           └── security.txt.get.ts
├── utils/
│   └── seo.ts
└── types/
    └── seo.d.ts
```

### 修改文件
```
apps/web/
├── nuxt.config.ts
├── components/
│   └── seo/
│       ├── ArticleSchema.vue (增强)
│       └── WebSiteSchema.vue (增强)
├── layouts/
│   └── default.vue (注入 Organization Schema)
├── pages/
│   ├── article/[slug].vue (注入 Breadcrumb Schema)
│   └── category/[slug].vue (添加 CollectionPage Schema)
└── server/
    └── routes/
        └── robots.txt.get.ts (增强 AI 爬虫指令)
```

---

## 七、注意事项

1. **渐进式实施**: 建议按照优先级分阶段实施
2. **测试驱动**: 每个改动都要在测试工具中验证
3. **向后兼容**: 确保不影响现有功能
4. **性能考虑**: 避免添加过多的客户端 JavaScript
5. **持续优化**: 根据 AI 爬虫的反馈持续调整
6. **监控**: 使用日志和监控跟踪 SEO 和 GEO 效果

---

## 八、后端配合需求

虽然大部分工作可以在前端完成，但以下功能需要后端配合：

1. **完善 GEO 字段存储**: 确保 ai_summary, faq_items 等字段正确存储和返回
2. **API 路由暴露**: 暴露 GEO 相关的 API 端点供前端调用
3. **内容切片逻辑**: 在后端实现内容切片和实体识别逻辑
4. **缓存策略**: 为 GEO API 添加适当的缓存

建议后端实现：
- `GET /api/v1/public/articles/:slug/geo` - 返回完整的 GEO 数据
- `GET /api/v1/public/categories/:slug/feed` - 返回分类内容聚合
- 考虑添加向量数据库支持用于高级内容推荐

---

## 九、参考资料

### SEO 资源
- [Google SEO 指南](https://developers.google.com/search/docs)
- [Bing SEO 指南](https://www.bing.com/webmasters/help)
- [Schema.org 文档](https://schema.org/docs/documents.html)
- [Google Rich Results Test](https://search.google.com/test/rich-results)

### GEO 资源
- [Google SGE (Search Generative Experience)](https://blog.google/products/search/google-ai-search/)
- [Bing Chat / Copilot](https://www.bing.com/new)
- [OpenAI Bot 信息](https://platform.openai.com/docs/gptbot)
- [Anthropic Bot 信息](https://docs.anthropic.com/claude/reference/bot)
- [Common Crawl](https://commoncrawl.org/)

### 结构化数据
- [Google 结构化数据类型](https://developers.google.com/search/docs/appearance/structured-data/search-gallery)
- [Article 结构化数据](https://developers.google.com/search/docs/appearance/structured-data/article)
- [FAQ 结构化数据](https://developers.google.com/search/docs/appearance/structured-data/faqpage)
- [BreadcrumbList 结构化数据](https://developers.google.com/search/docs/appearance/structured-data/breadcrumb)
