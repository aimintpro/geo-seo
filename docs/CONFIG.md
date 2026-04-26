# 配置说明文档

## 环境变量配置

### 前台应用 (apps/web)

在 `apps/web/.env` 文件中配置：

```bash
# 站点信息
NUXT_PUBLIC_SITE_URL=http://localhost:3000

# API 基础地址
NUXT_PUBLIC_API_BASE=http://localhost:8080/api/v1

# Google OAuth（可选）
NUXT_PUBLIC_GOOGLE_CLIENT_ID=your-google-client-id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=your-google-client-secret

# Telegram Bot（可选）
NUXT_PUBLIC_TELEGRAM_BOT_USERNAME=YourTelegramBot
```

### 后台应用 (apps/admin)

在 `apps/admin/.env` 文件中配置：

```bash
# API 基础地址
VITE_API_BASE=http://localhost:8080/api/v1

# 是否使用 Mock API（开发环境为 true）
VITE_USE_MOCK=true

# 是否启用 Mock
VITE_MOCK_ENABLE=true
```

### 后端服务 (apps/server)

在 `apps/server/.env` 文件中配置：

```bash
# 服务器端口
PORT=8080

# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your-password
DB_NAME=ai_blog

# JWT 密钥
JWT_SECRET=your-jwt-secret-key

# CORS 配置
CORS_ORIGIN=http://localhost:3000
```

---

## Mock API 配置

### 启用/禁用 Mock

**开发环境**（默认启用）：

```bash
VITE_USE_MOCK=true
VITE_MOCK_ENABLE=true
```

**生产环境**（禁用）：

```bash
VITE_USE_MOCK=false
VITE_MOCK_ENABLE=false
```

### Mock 数据文件

- `apps/admin/src/mock/articles.ts` - 文章 Mock 数据
- `apps/admin/src/mock/categories.ts` - 分类 Mock 数据
- `apps/admin/src/mock/config.ts` - 站点配置 Mock 数据

### 添加自定义 Mock 数据

1. 在对应的 mock 文件中添加数据
2. 修改 mock API 的响应逻辑
3. 重启开发服务器

---

## 数据库配置

### MySQL 配置

```typescript
// apps/server/src/config/database.ts
export const database = {
  host: process.env.DB_HOST || 'localhost',
  port: parseInt(process.env.DB_PORT || '3306'),
  user: process.env.DB_USER || 'root',
  password: process.env.DB_PASSWORD || '',
  database: process.env.DB_NAME || 'ai_blog',
  charset: 'utf8mb4',
  timezone: '+08:00'
}
```

### 创建数据库

```sql
CREATE DATABASE ai_blog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

---

## OAuth 配置

### Google OAuth

1. 访问 [Google Cloud Console](https://console.cloud.google.com/apis/credentials)
2. 创建 OAuth 2.0 Client ID
3. 设置授权重定向 URI：
   - 开发环境：`http://localhost:3000/login`
   - 生产环境：`https://yourdomain.com/login`
4. 获取 Client ID 和 Client Secret
5. 配置环境变量

### Telegram Bot

1. 在 Telegram 中搜索 [@BotFather](https://t.me/BotFather)
2. 发送 `/newbot` 创建新机器人
3. 获取机器人 Token
4. 配置环境变量

---

## 部署配置

### 构建生产版本

```bash
# 前台应用
cd apps/web
npm run build

# 后台应用
cd apps/admin
npm run build

# 后端服务
cd apps/server
npm run build
```

### PM2 部署配置

```javascript
// ecosystem.config.js
module.exports = {
  apps: [
    {
      name: 'ai-blog-web',
      script: 'apps/web/.output/server/index.mjs',
      cwd: './',
      instances: 1,
      autorestart: true,
      watch: false,
      max_memory_restart: '1G',
      env: {
        NODE_ENV: 'production',
        PORT: 3000
      }
    },
    {
      name: 'ai-blog-api',
      script: 'apps/server/dist/index.js',
      cwd: './',
      instances: 1,
      autorestart: true,
      watch: false,
      max_memory_restart: '1G',
      env: {
        NODE_ENV: 'production',
        PORT: 8080
      }
    }
  ]
}
```

### Nginx 配置

```nginx
upstream ai_blog_web {
    server 127.0.0.1:3000;
}

upstream ai_blog_api {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name yourdomain.com;
    
    # 前台静态资源
    location / {
        proxy_pass http://ai_blog_web;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
    
    # API 代理
    location /api/ {
        proxy_pass http://ai_blog_api;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}

# HTTPS 配置（推荐）
server {
    listen 443 ssl http2;
    server_name yourdomain.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    # ... 其他配置同上
}
```

---

## SEO 配置

### sitemap.xml

访问 `/sitemap.xml` 获取站点地图

### robots.txt

访问 `/robots.txt` 查看爬虫规则

### 结构化数据

系统自动生成以下 JSON-LD 结构化数据：

- `WebSite` - 网站整体信息
- `Article` - 文章详情页
- `FAQPage` - 常见问题页面

---

## 常见问题

### 1. Mock 数据不生效

检查环境变量配置：

```bash
VITE_USE_MOCK=true
VITE_MOCK_ENABLE=true
```

确保 `vite.config.ts` 中已正确配置 `vite-plugin-mock`。

### 2. API 请求跨域错误

确保后端已配置 CORS：

```typescript
// apps/server/src/middleware/cors.ts
app.use(cors({
  origin: process.env.CORS_ORIGIN || 'http://localhost:3000',
  credentials: true
}))
```

### 3. 无法连接到数据库

检查数据库配置：

```bash
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your-password
DB_NAME=ai_blog
```

确保 MySQL 服务已启动。

---

## 联系方式

如有问题，请提交 Issue 或联系开发团队。
