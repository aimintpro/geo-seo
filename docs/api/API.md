# API 文档

## 基础信息

- **Base URL**: `http://localhost:8080/api/v1`
- **响应格式**: 所有接口返回统一的 JSON 格式

### 统一响应格式

```json
{
  "code": 200,
  "message": "操作成功",
  "data": { ... }
}
```

### 响应码说明

| Code | 说明 |
|------|------|
| 200 | 成功 |
| 201 | 创建成功 |
| 400 | 请求参数错误 |
| 401 | 未授权 |
| 404 | 资源不存在 |
| 500 | 服务器错误 |

---

## 文章接口

### 获取文章列表

```
GET /articles
```

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | number | 否 | 页码，默认 1 |
| page_size | number | 否 | 每页数量，默认 10 |
| search | string | 否 | 搜索关键词 |
| category | string | 否 | 分类 slug |
| status | string | 否 | 状态：draft/published/scheduled |

**响应示例**:

```json
{
  "code": 200,
  "message": "获取文章列表成功",
  "data": {
    "items": [
      {
        "id": 1,
        "title": "文章标题",
        "slug": "article-slug",
        "summary": "文章摘要",
        "content": "文章内容",
        "cover_image": "https://example.com/cover.jpg",
        "status": "published",
        "category": {
          "id": 1,
          "name": "分类名称",
          "slug": "category-slug"
        },
        "author": {
          "id": 1,
          "username": "admin"
        },
        "views": 1234,
        "likes": 56,
        "comments_count": 12,
        "reading_time": "5 分钟",
        "published_at": "2024-03-15T10:30:00Z",
        "created_at": "2024-03-15T10:30:00Z",
        "updated_at": "2024-03-15T10:30:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 10,
    "total_pages": 10
  }
}
```

### 获取文章详情

```
GET /articles/:id
```

**路径参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| id | number | 文章 ID |

**响应示例**:

```json
{
  "code": 200,
  "message": "获取文章详情成功",
  "data": {
    "id": 1,
    "title": "文章标题",
    "slug": "article-slug",
    "content": "文章完整内容...",
    "summary": "文章摘要",
    "cover_image": "https://example.com/cover.jpg",
    "status": "published",
    "category": {
      "id": 1,
      "name": "分类名称",
      "slug": "category-slug"
    },
    "author": {
      "id": 1,
      "username": "admin",
      "avatar": "https://example.com/avatar.jpg"
    },
    "tags": ["标签1", "标签2"],
    "views": 1234,
    "likes": 56,
    "comments_count": 12,
    "reading_time": "5 分钟",
    "published_at": "2024-03-15T10:30:00Z",
    "created_at": "2024-03-15T10:30:00Z",
    "updated_at": "2024-03-15T10:30:00Z"
  }
}
```

### 创建文章

```
POST /articles
```

**请求体**:

```json
{
  "title": "文章标题",
  "slug": "article-slug",
  "summary": "文章摘要",
  "content": "文章内容",
  "cover_image": "https://example.com/cover.jpg",
  "status": "draft",
  "category_id": 1,
  "tag_ids": [1, 2],
  "published_at": "2024-03-15T10:30:00Z"
}
```

### 更新文章

```
PUT /articles/:id
```

**请求体**: 与创建文章相同，可部分更新

### 删除文章

```
DELETE /articles/:id
```

---

## 分类/专题接口

### 获取分类列表

```
GET /categories
```

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | number | 否 | 页码，默认 1 |
| page_size | number | 否 | 每页数量，默认 10 |

**响应示例**:

```json
{
  "code": 200,
  "message": "获取分类列表成功",
  "data": {
    "items": [
      {
        "id": 1,
        "name": "Vue 生态",
        "slug": "vue",
        "description": "Vue 相关内容聚合",
        "cover": "https://example.com/cover.jpg",
        "gradient": "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
        "tags": ["Vue3", "Nuxt", "Pinia"],
        "views": 12580,
        "articleCount": 24,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "total": 8,
    "page": 1,
    "page_size": 10,
    "total_pages": 1
  }
}
```

### 获取分类详情

```
GET /categories/:slug
```

### 创建分类

```
POST /categories
```

**请求体**:

```json
{
  "name": "分类名称",
  "slug": "category-slug",
  "description": "分类描述",
  "cover": "https://example.com/cover.jpg",
  "gradient": "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
  "tags": ["标签1", "标签2"]
}
```

### 更新分类

```
PUT /categories/:id
```

### 删除分类

```
DELETE /categories/:id
```

---

## 站点配置接口

### 获取站点配置

```
GET /config
```

**响应示例**:

```json
{
  "code": 200,
  "message": "获取站点配置成功",
  "data": {
    "siteName": "AI博客",
    "siteDescription": "分享AI技术的博客平台",
    "footerText": "© 2024 AI博客",
    "icpNumber": "京ICP备XXXXXXXX号-1",
    "socialLinks": {
      "github": "https://github.com/ai-blog",
      "twitter": "https://twitter.com/aiblog",
      "telegram": "https://t.me/aiblog",
      "email": "contact@aiblog.com"
    }
  }
}
```

### 更新站点配置

```
PUT /config
```

**请求体**:

```json
{
  "siteName": "AI博客",
  "siteDescription": "新的描述",
  "footerText": "© 2024 AI博客",
  "icpNumber": "京ICP备XXXXXXXX号-1",
  "socialLinks": {
    "github": "https://github.com/ai-blog",
    "twitter": "https://twitter.com/aiblog",
    "telegram": "https://t.me/aiblog",
    "email": "contact@aiblog.com"
  }
}
```

---

## 公告接口

### 获取公告列表

```
GET /notices
```

**查询参数**:

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| page | number | 否 | 页码，默认 1 |
| page_size | number | 否 | 每页数量，默认 10 |
| status | string | 否 | 状态：active/inactive |

### 创建公告

```
POST /notices
```

**请求体**:

```json
{
  "title": "公告标题",
  "content": "公告内容",
  "type": "info",
  "status": "active",
  "published_at": "2024-03-15T10:30:00Z"
}
```

### 删除公告

```
DELETE /notices/:id
```

---

## 首页数据接口

### 获取首页数据

```
GET /home
```

**响应示例**:

```json
{
  "code": 200,
  "message": "获取首页数据成功",
  "data": {
    "banners": [
      {
        "id": 1,
        "title": "Banner 标题",
        "description": "Banner 描述",
        "image": "https://example.com/banner.jpg",
        "link": "/article/slug",
        "gradient": "linear-gradient(135deg, #667eea 0%, #764ba2 100%)"
      }
    ],
    "featuredArticles": [
      { /* 文章对象 */ }
    ],
    "recentArticles": [
      { /* 文章对象 */ }
    ],
    "categories": [
      { /* 分类对象 */ }
    ],
    "notices": [
      { "id": 1, "content": "公告内容" }
    ]
  }
}
```

---

## 前台公开接口

前台应用可以直接调用以下接口（无需认证）：

- `GET /articles` - 获取文章列表
- `GET /articles/:id` - 获取文章详情
- `GET /categories` - 获取分类列表
- `GET /categories/:slug` - 获取分类详情
- `GET /home` - 获取首页数据
- `GET /notices` - 获取公告列表

---

## 后台管理接口

以下接口需要管理员认证：

### 文章管理

- `POST /articles` - 创建文章
- `PUT /articles/:id` - 更新文章
- `DELETE /articles/:id` - 删除文章

### 分类管理

- `POST /categories` - 创建分类
- `PUT /categories/:id` - 更新分类
- `DELETE /categories/:id` - 删除分类

### 站点配置

- `PUT /config` - 更新站点配置

### 公告管理

- `POST /notices` - 创建公告
- `DELETE /notices/:id` - 删除公告
