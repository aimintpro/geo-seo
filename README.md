# AI Nav Site - AI 导航站点

使用 Astro + Go 重构的 AI 导航站点项目，包含完整的博客系统、SEO/GEO 优化和后台管理功能。

## 项目结构

```
geo_seo/
├── apps/
│   ├── api/              # Go 后端 API
│   │   ├── cmd/server/   # 入口文件
│   │   └── internal/     # 业务逻辑
│   │
│   ├── web/              # Astro 前台
│   │   ├── src/          # 源代码
│   │   └── public/       # 静态资源
│   │
│   └── admin/            # Vue 后台管理
│       └── src/          # 源代码
│
├── docker-compose.yml    # Docker 编排
└── .github/              # GitHub Actions
```

## 技术栈

### 前端 (apps/web)
- **框架**: Astro 4.x
- **UI**: Vue 3 + Tailwind CSS
- **特性**: SSG + SSR

### 后端 (apps/api)
- **框架**: Go + Gin
- **ORM**: GORM
- **数据库**: SQLite (开发) / PostgreSQL (生产)

### 后台管理 (apps/admin)
- **框架**: Vue 3
- **路由**: Vue Router 4
- **状态**: Pinia

## 快速开始

### 环境要求
- Node.js 20+
- Go 1.21+
- Docker (可选)

### 开发模式

#### 1. 启动后端 API

```bash
cd apps/api
go mod tidy
go run cmd/server/main.go
```

#### 2. 启动前台 Web

```bash
cd apps/web
npm install
npm run dev
```

#### 3. 启动后台管理

```bash
cd apps/admin
npm install
npm run dev
```

访问：
- 前台: http://localhost:3000
- 后台: http://localhost:3001
- API: http://localhost:8080

### Docker 部署

```bash
docker-compose up -d
```

## 主要功能

### SEO 优化
- 动态 sitemap 生成
- robots.txt 配置
- RSS Feed
- OpenSearch 支持
- 结构化数据 (JSON-LD)
- AI 爬虫优化

### GEO (AI 优化)
- AI 内容摘要
- FAQ 自动生成
- 实体关键词识别
- 内容大纲生成
- GEO API 端点

### 后台管理
- 导航配置（支持多级菜单）
- Footer 配置
- 文章管理（SEO/GEO 字段）
- 分类和标签管理
- 用户管理

## 默认账号

- 用户名：admin
- 密码：admin123

## API 文档

### 公开 API
- `GET /api/v1/public/nav` - 获取导航
- `GET /api/v1/public/footer` - 获取 Footer
- `GET /api/v1/public/articles` - 获取文章列表
- `GET /api/v1/public/articles/:slug` - 获取文章详情
- `GET /api/v1/public/categories` - 获取分类
- `GET /api/v1/public/tags` - 获取标签

### 管理 API (需要 JWT)
- `/api/v1/admin/nav` - 导航管理
- `/api/v1/admin/footer` - Footer 管理
- `/api/v1/admin/articles` - 文章管理
- `/api/v1/admin/categories` - 分类管理
- `/api/v1/admin/tags` - 标签管理
- `/api/v1/admin/users` - 用户管理

## 环境变量

### 后端 (apps/api)
```env
SERVER_PORT=8080
DB_TYPE=sqlite
DB_PATH=./data/geo_seo.db
JWT_SECRET=your-secret-key
```

### 前台 (apps/web)
```env
PUBLIC_API_URL=http://localhost:8080/api/v1
PUBLIC_SITE_URL=https://yoursite.com
```

### 后台 (apps/admin)
```env
VITE_API_BASE_URL=http://localhost:8080/api/v1
```

## 部署

### Docker Compose

```bash
cp .env.example .env
docker-compose up -d
```

### 手动部署

1. 构建前端
```bash
cd apps/web && npm install && npm run build
cd apps/admin && npm install && npm run build
```

2. 构建后端
```bash
cd apps/api && go build -o server ./cmd/server
```

3. 配置 Nginx

## 许可证

MIT License
