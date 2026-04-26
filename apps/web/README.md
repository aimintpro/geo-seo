# AI Nav Site - Astro Frontend

AI 导航站点的前端部分，使用 Astro 框架构建。

## 技术栈

- **框架**: Astro 4.x
- **UI**: Vue 3 + Tailwind CSS
- **样式**: Tailwind CSS
- **类型**: TypeScript

## 开始使用

### 安装依赖

```bash
npm install
```

### 开发模式

```bash
npm run dev
```

### 构建生产版本

```bash
npm run build
```

### 预览生产版本

```bash
npm run preview
```

## 项目结构

```
src/
├── components/     # Astro 和 Vue 组件
│   ├── seo/        # SEO 相关组件
│   └── ...
├── layouts/        # 页面布局
├── pages/          # 页面路由
├── lib/            # 工具函数
├── styles/         # 全局样式
└── types/          # TypeScript 类型定义
```

## 环境变量

复制 `.env.example` 为 `.env` 并配置：

```
PUBLIC_API_URL=http://localhost:8080/api/v1
PUBLIC_SITE_URL=https://ai-nav-site.com
PUBLIC_SITE_NAME=AI Nav Site
PUBLIC_SITE_DESCRIPTION=Your AI Tools Navigation Hub
```

## 主要功能

- 响应式设计，支持移动端
- SEO 优化（sitemap、robots.txt、RSS）
- 结构化数据（JSON-LD）
- 完整的博客系统
- AI 工具导航
- 搜索功能

## 部署

项目可以部署到任何静态托管平台：

```bash
npm run build
```

将 `dist` 目录上传到托管平台即可。
