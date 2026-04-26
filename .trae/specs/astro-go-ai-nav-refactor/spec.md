# Astro + Go AI 导航站点重构规范

## 一、项目概述

### 项目名称
AI Nav Site - Astro + Go 重构版

### 项目目标
使用 Astro 前端框架和 Go 后端重构现有项目，构建一个功能完善的 AI 导航站点，具备完整的 SEO 和 GEO 优化功能，以及强大的后台管理系统。

### 技术栈
- **前端框架**: Astro 4.x
- **后端框架**: Go + Gin
- **数据库**: SQLite (开发) / PostgreSQL (生产)
- **ORM**: GORM
- **认证**: JWT
- **部署**: Docker

### 项目结构
```
geo_seo/
├── apps/
│   ├── web/              # Astro 前端
│   │   ├── src/
│   │   │   ├── components/   # Astro 组件
│   │   │   ├── layouts/      # 页面布局
│   │   │   ├── pages/        # 页面路由
│   │   │   ├── content/      # 内容集合 (blog)
│   │   │   └── lib/          # 工具函数
│   │   ├── public/           # 静态资源
│   │   └── astro.config.mjs  # Astro 配置
│   ├── api/              # Go 后端 API
│   │   ├── cmd/server/   # 入口文件
│   │   ├── internal/
│   │   │   ├── config/      # 配置管理
│   │   │   ├── model/        # 数据模型
│   │   │   ├── repository/   # 数据访问层
│   │   │   ├── handler/      # 业务处理
│   │   │   ├── dto/          # 数据传输对象
│   │   │   ├── middleware/   # 中间件
│   │   │   ├── seo/          # SEO 服务
│   │   │   └── geo/          # GEO 服务
│   │   └── configs/          # 配置文件
│   └── admin/            # 后台管理前端 (Astro)
│       └── src/
│           ├── components/   # 管理组件
│           ├── pages/admin/  # 管理页面
│           └── layouts/      # 管理布局
```

---

## 二、功能需求

### 2.1 前台功能 (Web)

#### 2.1.1 首页
- 展示 AI 工具导航分类
- 展示最新博客文章列表
- 展示精选内容
- SEO 优化的 meta 标签
- GEO 结构化数据

#### 2.1.2 博客功能
- 博客文章列表页（支持分页）
- 博客文章详情页
- 分类浏览
- 标签浏览
- 搜索功能
- RSS Feed

#### 2.1.3 导航功能
- AI 工具分类导航
- 工具详情展示
- 导航类型配置展示

### 2.2 后台管理功能 (Admin)

#### 2.2.1 导航管理
- 顶部导航配置（支持多级菜单）
- 添加/编辑/删除导航项
- 拖拽排序
- 导航项类型配置（分类、链接、页面）

#### 2.2.2 Footer 配置
- 品牌信息配置
- Footer 列管理（链接分组）
- 社交媒体链接
- 版权和备案信息

#### 2.2.3 博客管理
- 文章列表（草稿/已发布）
- 富文本编辑器撰写文章
- 文章元数据配置（SEO、GEO）
- 分类和标签管理
- 批量操作（发布、下架、删除）

#### 2.2.4 导航类型管理
- 导航分类配置
- 工具链接管理
- 工具详情配置

#### 2.2.5 系统设置
- SEO 全局配置
- GEO 默认配置
- 用户管理
- 系统配置

### 2.3 SEO 功能

#### 2.3.1 核心 SEO
- [ ] 自动生成 sitemap.xml
- [ ] robots.txt 配置
- [ ] RSS Feed 生成
- [ ] Canonical URL
- [ ] Open Graph 标签
- [ ] Twitter Card 标签

#### 2.3.2 结构化数据 (JSON-LD)
- [ ] WebSite Schema
- [ ] Organization Schema
- [ ] Article Schema
- [ ] BreadcrumbList Schema
- [ ] FAQPage Schema
- [ ] CollectionPage Schema

#### 2.3.3 SEO 配置文件
- [ ] robots.txt
- [ ] sitemap.xml
- [ ] rss.xml
- [ ] opensearch.xml
- [ ] manifest.json
- [ ] security.txt

### 2.4 GEO 功能 (AI 优化)

#### 2.4.1 内容优化
- [ ] AI 内容摘要生成
- [ ] FAQ 自动生成
- [ ] 关键要点提取
- [ ] 实体关键词识别
- [ ] 内容大纲生成

#### 2.4.2 GEO API
- [ ] 文章摘要 API
- [ ] 结构化内容 API
- [ ] FAQ API
- [ ] 内容切片 API

---

## 三、数据模型

### 3.1 导航模型 (NavItem)
```go
type NavItem struct {
    ID        uint      `gorm:"primaryKey"`
    Label     string    `gorm:"size:100;not null"`
    Path      string    `gorm:"size:255"`
    Icon      string    `gorm:"size:100"`
    Order     int       `gorm:"default:0"`
    Status    string    `gorm:"size:20;default:'active'"`
    ParentID  *uint     `gorm:"index"`
    Type      string    `gorm:"size:50;default:'link'"` // link, category, page
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

### 3.2 Footer 模型 (FooterConfig)
```go
type FooterConfig struct {
    ID              uint      `gorm:"primaryKey"`
    BrandName       string    `gorm:"size:100"`
    BrandLogo       string    `gorm:"size:255"`
    BrandDesc       string    `gorm:"size:500"`
    Copyright       string    `gorm:"size:200"`
    IcpNumber       string    `gorm:"size:100"`
    PoliceNumber    string    `gorm:"size:100"`
    SocialLinks     string    `gorm:"type:text"` // JSON
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

type FooterColumn struct {
    ID         uint   `gorm:"primaryKey"`
    Title      string `gorm:"size:100;not null"`
    Order      int    `gorm:"default:0"`
    FooterID   uint   `gorm:"index"`
    Links      string `gorm:"type:text"` // JSON: [{title, url, icon}]
    CreatedAt  time.Time
    UpdatedAt   time.Time
}
```

### 3.3 文章模型 (Article)
```go
type Article struct {
    ID              uint      `gorm:"primaryKey"`
    Title           string    `gorm:"size:200;not null"`
    Slug            string    `gorm:"size:200;uniqueIndex"`
    Content         string    `gorm:"type:text"`
    Excerpt         string    `gorm:"size:500"`
    CoverImage      string    `gorm:"size:255"`
    Status          string    `gorm:"size:20;default:'draft'"`
    CategoryID      uint      `gorm:"index"`
    ViewCount       int       `gorm:"default:0"`
    PublishedAt     *time.Time
    CreatedAt       time.Time
    UpdatedAt       time.Time
    
    // SEO 字段
    SeoTitle        string    `gorm:"size:200"`
    SeoDescription   string    `gorm:"size:300"`
    
    // GEO 字段
    AiSummary       string    `gorm:"type:text"`
    KeyTakeaways    string    `gorm:"type:text"` // JSON array
    EntityKeywords  string    `gorm:"type:text"` // JSON array
    FaqItems        string    `gorm:"type:text"` // JSON array
    ContentOutline  string    `gorm:"type:text"` // JSON object
    
    Category        Category  `gorm:"foreignKey:CategoryID"`
    Tags            []Tag     `gorm:"many2many:article_tags"`
}
```

### 3.4 分类模型 (Category)
```go
type Category struct {
    ID          uint      `gorm:"primaryKey"`
    Name        string    `gorm:"size:100;not null"`
    Slug        string    `gorm:"size:100;uniqueIndex"`
    Description string    `gorm:"size:300"`
    Icon        string    `gorm:"size:100"`
    Order       int       `gorm:"default:0"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### 3.5 标签模型 (Tag)
```go
type Tag struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"size:50;not null;uniqueIndex"`
    Slug      string    `gorm:"size:50;uniqueIndex"`
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

### 3.6 导航类型模型 (NavType)
```go
type NavType struct {
    ID          uint      `gorm:"primaryKey"`
    Name        string    `gorm:"size:100;not null"`
    Slug        string    `gorm:"size:100;uniqueIndex"`
    Description string    `gorm:"size:300"`
    Icon        string    `gorm:"size:100"`
    Color       string    `gorm:"size:20"`
    Order       int       `gorm:"default:0"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

type NavLink struct {
    ID          uint      `gorm:"primaryKey"`
    Title       string    `gorm:"size:200;not null"`
    Description string    `gorm:"size:500"`
    URL         string    `gorm:"size:255;not null"`
    Logo        string    `gorm:"size:255"`
    NavTypeID   uint      `gorm:"index"`
    Status      string    `gorm:"size:20;default:'active'"`
    Order       int       `gorm:"default:0"`
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

### 3.7 用户模型 (User)
```go
type User struct {
    ID        uint      `gorm:"primaryKey"`
    Username  string    `gorm:"size:50;uniqueIndex"`
    Email     string    `gorm:"size:100;uniqueIndex"`
    Password  string    `gorm:"size:255"`
    Nickname  string    `gorm:"size:50"`
    Avatar    string    `gorm:"size:255"`
    Role      string    `gorm:"size:20;default:'editor'"` // admin, editor
    Status    string    `gorm:"size:20;default:'active'"`
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

---

## 四、API 设计

### 4.1 公开 API (Public)

#### 导航和 Footer
- `GET /api/v1/public/nav` - 获取导航配置
- `GET /api/v1/public/footer` - 获取 Footer 配置

#### 博客
- `GET /api/v1/public/articles` - 获取文章列表
- `GET /api/v1/public/articles/:slug` - 获取文章详情
- `GET /api/v1/public/categories` - 获取分类列表
- `GET /api/v1/public/categories/:slug` - 获取分类下的文章
- `GET /api/v1/public/tags` - 获取标签列表
- `GET /api/v1/public/tags/:slug` - 获取标签下的文章

#### SEO/GEO API
- `GET /api/v1/public/sitemap` - 获取 sitemap
- `GET /api/v1/public/rss` - 获取 RSS feed
- `GET /api/v1/public/articles/:slug/geo` - 获取 GEO 数据

### 4.2 管理 API (Admin) - 需要 JWT 认证

#### 导航管理
- `GET /api/v1/admin/nav` - 获取导航列表
- `POST /api/v1/admin/nav` - 创建导航项
- `PUT /api/v1/admin/nav/:id` - 更新导航项
- `DELETE /api/v1/admin/nav/:id` - 删除导航项
- `PUT /api/v1/admin/nav/reorder` - 批量更新排序

#### Footer 管理
- `GET /api/v1/admin/footer` - 获取 Footer 配置
- `PUT /api/v1/admin/footer` - 更新 Footer 配置
- `GET /api/v1/admin/footer/columns` - 获取 Footer 列
- `POST /api/v1/admin/footer/columns` - 创建 Footer 列
- `PUT /api/v1/admin/footer/columns/:id` - 更新 Footer 列
- `DELETE /api/v1/admin/footer/columns/:id` - 删除 Footer 列

#### 文章管理
- `GET /api/v1/admin/articles` - 获取文章列表
- `POST /api/v1/admin/articles` - 创建文章
- `GET /api/v1/admin/articles/:id` - 获取文章详情
- `PUT /api/v1/admin/articles/:id` - 更新文章
- `DELETE /api/v1/admin/articles/:id` - 删除文章
- `POST /api/v1/admin/articles/:id/publish` - 发布文章
- `POST /api/v1/admin/articles/:id/unpublish` - 下架文章

#### 分类管理
- `GET /api/v1/admin/categories` - 获取分类列表
- `POST /api/v1/admin/categories` - 创建分类
- `PUT /api/v1/admin/categories/:id` - 更新分类
- `DELETE /api/v1/admin/categories/:id` - 删除分类

#### 标签管理
- `GET /api/v1/admin/tags` - 获取标签列表
- `POST /api/v1/admin/tags` - 创建标签
- `PUT /api/v1/admin/tags/:id` - 更新标签
- `DELETE /api/v1/admin/tags/:id` - 删除标签

#### 导航类型管理
- `GET /api/v1/admin/nav-types` - 获取导航类型
- `POST /api/v1/admin/nav-types` - 创建导航类型
- `PUT /api/v1/admin/nav-types/:id` - 更新导航类型
- `DELETE /api/v1/admin/nav-types/:id` - 删除导航类型
- `GET /api/v1/admin/nav-links` - 获取导航链接
- `POST /api/v1/admin/nav-links` - 创建导航链接
- `PUT /api/v1/admin/nav-links/:id` - 更新导航链接
- `DELETE /api/v1/admin/nav-links/:id` - 删除导航链接

#### 用户管理
- `POST /api/v1/admin/auth/login` - 登录
- `POST /api/v1/admin/auth/logout` - 登出
- `GET /api/v1/admin/users` - 获取用户列表
- `POST /api/v1/admin/users` - 创建用户
- `PUT /api/v1/admin/users/:id` - 更新用户
- `DELETE /api/v1/admin/users/:id` - 删除用户

---

## 五、SEO 和 GEO 配置文件清单

### 5.1 必须的 SEO 配置文件

#### robots.txt
```
User-agent: *
Allow: /
Disallow: /admin/
Disallow: /api/v1/admin/

User-agent: GPTBot
Allow: /
Disallow: /admin/

User-agent: ClaudeBot
Allow: /
Disallow: /admin/

User-agent: Google-Extended
Allow: /

Sitemap: https://yoursite.com/sitemap.xml
```

#### sitemap.xml
- 自动生成所有页面链接
- 包含文章、分类、标签页面
- 支持 lastmod、changefreq、priority

#### rss.xml
- 文章 RSS Feed
- 支持分类 RSS

#### opensearch.xml
- 站点搜索描述
- 支持浏览器搜索栏集成

#### manifest.json
- PWA 配置
- 应用图标和名称

#### security.txt
- 安全联系信息
- PGP 密钥（可选）

### 5.2 必须的 GEO 配置文件

#### ai-content-policy.txt
```
AI Content Usage Policy

This document outlines how AI systems can access and use content from this site.
- AI crawlers are allowed to access public content
- Content must be attributed when used
- Hotlinking is prohibited
```

#### GEO API 端点
- `/api/v1/public/articles/:slug/geo` - GEO 摘要数据
- `/api/v1/public/articles/:slug/structured` - 结构化内容
- `/api/v1/public/articles/:slug/faq` - FAQ 数据

---

## 六、页面路由设计

### 6.1 前台页面 (Astro)

```
/                           # 首页
/blog                       # 博客列表
/blog/[slug]                # 博客详情
/category/[slug]            # 分类页
/tag/[slug]                 # 标签页
/nav                        # 导航工具页
/about                      # 关于页面
/search                     # 搜索页
/robots.txt                 # robots.txt
/sitemap.xml                # sitemap
/rss.xml                    # RSS feed
/.well-known/security.txt   # 安全配置
```

### 6.2 后台页面 (Astro Admin)

```
/admin                      # 管理仪表盘
/admin/login                # 登录页
/admin/nav                  # 导航管理
/admin/footer               # Footer 管理
/admin/articles             # 文章列表
/admin/articles/new         # 创建文章
/admin/articles/[id]/edit   # 编辑文章
/admin/categories           # 分类管理
/admin/tags                 # 标签管理
/admin/nav-types            # 导航类型管理
/admin/nav-links            # 导航链接管理
/admin/users                # 用户管理
/admin/settings             # 系统设置
```

---

## 七、实现优先级

### 第一阶段：核心架构搭建
1. 初始化 Astro 项目结构
2. 配置 Go 后端项目结构
3. 实现数据库模型和迁移
4. 实现基础的 CRUD API

### 第二阶段：前台功能开发
1. 实现首页和博客列表页
2. 实现博客详情页
3. 实现分类和标签页
4. 集成 SEO 功能
5. 集成 GEO 功能

### 第三阶段：后台管理开发
1. 实现后台登录认证
2. 实现导航管理
3. 实现 Footer 管理
4. 实现文章管理
5. 实现分类和标签管理

### 第四阶段：SEO/GEO 优化
1. 完善 SEO 配置文件
2. 实现结构化数据
3. 实现 GEO API
4. 性能优化

### 第五阶段：测试和部署
1. 单元测试和集成测试
2. Docker 容器化
3. CI/CD 流程配置
4. 部署文档

---

## 八、技术规范

### 代码规范
- 使用 TypeScript 进行前端开发
- 使用 Go 1.21+ 进行后端开发
- 遵循 ESLint 和 Prettier 格式化代码
- 遵循 Go 的官方代码规范

### 命名规范
- 数据库表名：snake_case (nav_items, footer_configs)
- API 路由：kebab-case (/nav-items, /footer-configs)
- 文件名：kebab-case (nav-item.ts, footer-config.go)

### 安全规范
- 所有管理 API 需要 JWT 认证
- 使用 bcrypt 进行密码加密
- 实现请求频率限制
- 实现 CORS 配置
- 实现输入验证和 SQL 注入防护

### 性能规范
- 前台页面使用静态生成 (SSG)
- API 响应添加缓存头
- 图片使用懒加载
- 实现分页和无限滚动
