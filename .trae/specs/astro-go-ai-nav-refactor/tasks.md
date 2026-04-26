# Astro + Go AI 导航站点重构任务清单

## 任务概览

本项目包含 5 个主要阶段，总计 50+ 个任务项。

---

## 阶段一：核心架构搭建

### 1.1 Astro 前端项目初始化
- [ ] 1.1.1 创建 Astro 项目结构
  - 初始化 `apps/web` 目录
  - 配置 `astro.config.mjs`
  - 配置 TypeScript (`tsconfig.json`)
  - 安装必要依赖 (Vue 集成、MDX、Tailwind)

- [ ] 1.1.2 配置项目目录结构
  - 创建 `src/components` 组件目录
  - 创建 `src/layouts` 布局目录
  - 创建 `src/pages` 页面目录
  - 创建 `src/content` 内容集合目录
  - 创建 `src/lib` 工具函数目录
  - 创建 `public` 静态资源目录

- [ ] 1.1.3 配置 Tailwind CSS
  - 安装 Tailwind 依赖
  - 配置 `tailwind.config.mjs`
  - 创建全局样式文件

### 1.2 Go 后端项目配置
- [ ] 1.2.1 初始化 Go 模块
  - 创建 `apps/api/go.mod`
  - 配置 Go 版本和依赖
  - 创建项目目录结构

- [ ] 1.2.2 配置数据库连接
  - 配置 GORM 连接 SQLite (开发)
  - 配置 PostgreSQL (生产)
  - 创建数据库连接文件

- [ ] 1.2.3 创建配置文件
  - 创建 `configs/config.yaml`
  - 创建环境变量加载器
  - 创建配置结构体

### 1.3 数据库模型实现
- [ ] 1.3.1 实现 NavItem 模型
  - 创建 `models/nav.go`
  - 定义字段和关系
  - 创建索引

- [ ] 1.3.2 实现 Footer 模型
  - 创建 `models/footer.go`
  - 定义 FooterConfig 结构
  - 定义 FooterColumn 结构
  - 配置 JSON 字段序列化

- [ ] 1.3.3 实现 Article 模型
  - 创建 `models/article.go`
  - 定义 SEO 字段
  - 定义 GEO 字段
  - 配置与 Category、Tag 的关系

- [ ] 1.3.4 实现 Category 和 Tag 模型
  - 创建 `models/category.go`
  - 创建 `models/tag.go`
  - 配置多对多关系

- [ ] 1.3.5 实现 NavType 和 NavLink 模型
  - 创建 `models/nav_type.go`
  - 定义导航类型结构
  - 定义导航链接结构

- [ ] 1.3.6 实现 User 模型
  - 创建 `models/user.go`
  - 定义用户结构
  - 配置密码加密

- [ ] 1.3.7 创建数据库迁移
  - 创建 `models/migration.go`
  - 实现自动迁移函数
  - 创建初始数据种子

---

## 阶段二：后台 API 开发

### 2.1 Repository 层实现
- [ ] 2.1.1 实现 NavRepository
  - 创建 `repository/nav_repo.go`
  - 实现 FindAll、FindByID
  - 实现 Create、Update、Delete
  - 实现批量更新排序

- [ ] 2.1.2 实现 FooterRepository
  - 创建 `repository/footer_repo.go`
  - 实现 Get、Update 单例模式
  - 实现 Columns 相关操作

- [ ] 2.1.3 实现 ArticleRepository
  - 创建 `repository/article_repo.go`
  - 实现分页查询
  - 实现搜索功能
  - 实现状态过滤

- [ ] 2.1.4 实现 CategoryRepository
  - 创建 `repository/category_repo.go`
  - 实现基础 CRUD

- [ ] 2.1.5 实现 TagRepository
  - 创建 `repository/tag_repo.go`
  - 实现基础 CRUD

- [ ] 2.1.6 实现 NavTypeRepository
  - 创建 `repository/nav_type_repo.go`
  - 实现基础 CRUD

- [ ] 2.1.7 实现 UserRepository
  - 创建 `repository/user_repo.go`
  - 实现用户查找和认证

### 2.2 DTO 层实现
- [ ] 2.2.1 创建 NavDTO
  - 定义请求和响应结构
  - 实现 JSON 序列化

- [ ] 2.2.2 创建 FooterDTO
  - 定义请求和响应结构

- [ ] 2.2.3 创建 ArticleDTO
  - 定义创建和更新请求
  - 定义列表和详情响应

- [ ] 2.2.4 创建通用 ResponseDTO
  - 定义统一响应格式
  - 实现分页响应结构

### 2.3 Handler 层实现
- [ ] 2.3.1 实现 NavHandler
  - 创建 `handler/nav_handler.go`
  - 实现导航 CRUD 接口
  - 实现排序更新接口

- [ ] 2.3.2 实现 FooterHandler
  - 创建 `handler/footer_handler.go`
  - 实现配置获取和更新
  - 实现列管理接口

- [ ] 2.3.3 实现 ArticleHandler
  - 创建 `handler/article_handler.go`
  - 实现文章 CRUD
  - 实现发布/下架
  - 实现 GEO 数据生成

- [ ] 2.3.4 实现 CategoryHandler
  - 创建 `handler/category_handler.go`
  - 实现分类 CRUD

- [ ] 2.3.5 实现 TagHandler
  - 创建 `handler/tag_handler.go`
  - 实现标签 CRUD

- [ ] 2.3.6 实现 NavTypeHandler
  - 创建 `handler/nav_type_handler.go`
  - 实现导航类型 CRUD

- [ ] 2.3.7 实现 AuthHandler
  - 创建 `handler/auth_handler.go`
  - 实现登录、登出
  - 实现 JWT 令牌生成和验证

- [ ] 2.3.8 实现 UserHandler
  - 创建 `handler/user_handler.go`
  - 实现用户管理

### 2.4 中间件实现
- [ ] 2.4.1 实现 JWT 中间件
  - 创建 `middleware/jwt.go`
  - 实现令牌验证
  - 实现用户信息注入

- [ ] 2.4.2 实现 CORS 中间件
  - 配置跨域资源共享

- [ ] 2.4.3 实现日志中间件
  - 记录请求日志
  - 记录错误日志

- [ ] 2.4.4 实现限流中间件
  - 实现请求频率限制

### 2.5 路由注册
- [ ] 2.5.1 注册公开 API 路由
  - 创建 `handler/router.go`
  - 注册导航、Footer、博客公开接口

- [ ] 2.5.2 注册管理 API 路由
  - 注册认证接口
  - 注册管理接口
  - 添加 JWT 中间件保护

- [ ] 2.5.3 创建主入口文件
  - 创建 `cmd/server/main.go`
  - 配置服务器启动
  - 配置优雅关闭

---

## 阶段三：前台 Astro 开发

### 3.1 基础组件开发
- [ ] 3.1.1 创建基础布局
  - 创建 `layouts/BaseLayout.astro`
  - 配置 HTML 结构和 meta 标签

- [ ] 3.1.2 创建导航组件
  - 创建 `components/Navbar.astro`
  - 创建 `components/MobileMenu.astro`
  - 实现响应式菜单

- [ ] 3.1.3 创建 Footer 组件
  - 创建 `components/Footer.astro`
  - 实现品牌信息展示
  - 实现链接列展示
  - 实现社交链接

- [ ] 3.1.4 创建卡片组件
  - 创建 `components/ArticleCard.astro`
  - 创建 `components/NavCard.astro`

### 3.2 SEO 组件开发
- [ ] 3.2.1 创建 SEO 组件
  - 创建 `components/seo/Head.astro`
  - 配置 Open Graph 标签
  - 配置 Twitter Card 标签

- [ ] 3.2.2 创建结构化数据组件
  - 创建 `components/seo/WebSiteSchema.astro`
  - 创建 `components/seo/OrganizationSchema.astro`
  - 创建 `components/seo/ArticleSchema.astro`
  - 创建 `components/seo/BreadcrumbSchema.astro`
  - 创建 `components/seo/FAQSchema.astro`

### 3.3 页面开发
- [ ] 3.3.1 开发首页
  - 创建 `pages/index.astro`
  - 展示导航分类
  - 展示最新文章
  - 配置 SEO meta

- [ ] 3.3.2 开发博客列表页
  - 创建 `pages/blog/index.astro`
  - 实现文章分页
  - 实现分类过滤

- [ ] 3.3.3 开发博客详情页
  - 创建 `pages/blog/[slug].astro`
  - 实现文章内容展示
  - 实现相关文章推荐
  - 注入结构化数据

- [ ] 3.3.4 开发分类页
  - 创建 `pages/category/[slug].astro`
  - 展示分类下的文章

- [ ] 3.3.5 开发标签页
  - 创建 `pages/tag/[slug].astro`
  - 展示标签下的文章

- [ ] 3.3.6 开发导航工具页
  - 创建 `pages/nav/index.astro`
  - 展示导航类型和链接

- [ ] 3.3.7 开发关于页面
  - 创建 `pages/about.astro`

- [ ] 3.3.8 开发搜索页面
  - 创建 `pages/search.astro`
  - 实现搜索功能

### 3.4 SEO 配置文件
- [ ] 3.4.1 创建 robots.txt
  - 配置爬虫规则
  - 添加 AI 爬虫指令

- [ ] 3.4.2 创建 sitemap.xml
  - 实现动态 sitemap 生成
  - 包含所有页面链接

- [ ] 3.4.3 创建 rss.xml
  - 实现 RSS feed 生成

- [ ] 3.4.4 创建 opensearch.xml
  - 配置搜索描述

- [ ] 3.4.5 创建 manifest.json
  - 配置 PWA 应用信息

- [ ] 3.4.6 创建 security.txt
  - 配置安全联系信息

### 3.5 API 客户端
- [ ] 3.5.1 创建 API 客户端
  - 创建 `lib/api.ts`
  - 实现请求封装
  - 实现错误处理

- [ ] 3.5.2 创建数据获取函数
  - 创建 `lib/getNav.ts`
  - 创建 `lib/getFooter.ts`
  - 创建 `lib/getArticles.ts`

---

## 阶段四：后台管理开发

### 4.1 管理后台布局
- [ ] 4.1.1 创建管理布局
  - 创建 `layouts/AdminLayout.astro`
  - 实现侧边栏导航
  - 实现顶部导航

- [ ] 4.1.2 创建管理组件
  - 创建 `components/admin/Sidebar.astro`
  - 创建 `components/admin/Header.astro`
  - 创建 `components/admin/Table.astro`
  - 创建 `components/admin/Form.astro`

### 4.2 登录页面
- [ ] 4.2.1 开发登录页
  - 创建 `pages/admin/login.astro`
  - 实现登录表单
  - 实现 JWT 存储

### 4.3 仪表盘
- [ ] 4.3.1 开发仪表盘
  - 创建 `pages/admin/index.astro`
  - 展示统计信息
  - 展示快捷操作

### 4.4 导航管理
- [ ] 4.4.1 开发导航列表页
  - 创建 `pages/admin/nav/index.astro`
  - 实现导航列表展示
  - 实现添加/编辑/删除

- [ ] 4.4.2 开发导航编辑表单
  - 创建 `components/admin/NavForm.astro`
  - 实现多级菜单支持
  - 实现拖拽排序

### 4.5 Footer 管理
- [ ] 4.5.1 开发 Footer 配置页
  - 创建 `pages/admin/footer/index.astro`
  - 实现品牌信息编辑
  - 实现链接列管理

### 4.6 文章管理
- [ ] 4.6.1 开发文章列表页
  - 创建 `pages/admin/articles/index.astro`
  - 实现文章列表
  - 实现筛选和搜索
  - 实现批量操作

- [ ] 4.6.2 开发文章编辑器
  - 创建 `pages/admin/articles/new.astro`
  - 创建 `pages/admin/articles/[id]/edit.astro`
  - 集成富文本编辑器
  - 实现 SEO 字段配置
  - 实现 GEO 字段配置

### 4.7 分类和标签管理
- [ ] 4.7.1 开发分类管理页
  - 创建 `pages/admin/categories/index.astro`
  - 实现分类 CRUD

- [ ] 4.7.2 开发标签管理页
  - 创建 `pages/admin/tags/index.astro`
  - 实现标签 CRUD

### 4.8 导航类型管理
- [ ] 4.8.1 开发导航类型页
  - 创建 `pages/admin/nav-types/index.astro`
  - 实现导航类型 CRUD

- [ ] 4.8.2 开发导航链接页
  - 创建 `pages/admin/nav-links/index.astro`
  - 实现导航链接 CRUD

### 4.9 系统设置
- [ ] 4.9.1 开发用户管理页
  - 创建 `pages/admin/users/index.astro`
  - 实现用户 CRUD

- [ ] 4.9.2 开发 SEO 设置页
  - 创建 `pages/admin/settings/seo.astro`
  - 配置全局 SEO

---

## 阶段五：测试和部署

### 5.1 后端测试
- [ ] 5.1.1 编写单元测试
  - 为 Repository 层编写测试
  - 为 Handler 层编写测试
  - 为中间件编写测试

- [ ] 5.1.2 编写集成测试
  - 测试 API 端点
  - 测试认证流程

### 5.2 前端测试
- [ ] 5.2.1 配置测试框架
  - 安装 Playwright
  - 配置测试环境

- [ ] 5.2.2 编写 E2E 测试
  - 测试页面渲染
  - 测试用户交互
  - 测试 SEO 标签

### 5.3 部署准备
- [ ] 5.3.1 Docker 配置
  - 创建 Go 后端 Dockerfile
  - 创建 Astro 前端 Dockerfile
  - 创建 docker-compose.yml

- [ ] 5.3.2 CI/CD 配置
  - 创建 GitHub Actions 配置
  - 配置自动构建
  - 配置自动部署

### 5.4 文档编写
- [ ] 5.4.1 编写 README
  - 项目介绍
  - 安装说明
  - 使用说明

- [ ] 5.4.2 编写 API 文档
  - 接口说明
  - 参数说明
  - 示例

---

## 任务依赖关系

### 阶段一依赖
- 阶段一完成后才能开始阶段二

### 阶段二依赖
- 阶段一完成后才能开始阶段二
- Repository 层完成后才能开始 Handler 层

### 阶段三依赖
- 阶段二完成后才能开始阶段三
- API 端点完成后才能开发前台页面

### 阶段四依赖
- 阶段二完成后才能开始阶段四
- 管理 API 完成后才能开发管理页面

### 阶段五依赖
- 所有阶段完成后才能开始阶段五
