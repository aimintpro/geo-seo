# AI Nav Admin - 后台管理系统

Vue 3 + TypeScript 构建的后台管理系统。

## 技术栈

- **框架**: Vue 3.4
- **路由**: Vue Router 4
- **状态管理**: Pinia
- **HTTP 客户端**: Axios
- **样式**: Tailwind CSS
- **构建工具**: Vite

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
├── api/           # API 客户端
├── components/    # 可复用组件
├── layouts/       # 布局组件
├── router/        # 路由配置
├── stores/        # Pinia 状态管理
├── views/         # 页面组件
├── App.vue        # 根组件
└── main.ts       # 入口文件
```

## 主要功能

- **仪表盘**: 系统概览和快速操作
- **导航管理**: 顶部导航配置（支持多级菜单）
- **Footer 管理**: 页脚品牌信息、链接列、社交链接
- **文章管理**: 文章 CRUD、SEO/GEO 配置
- **分类管理**: 文章分类管理
- **标签管理**: 文章标签管理
- **用户管理**: 用户 CRUD、权限控制
- **系统设置**: SEO 和 GEO 全局配置

## 登录信息

默认管理员账号：
- 用户名：admin
- 密码：admin123

## API 代理

开发环境会自动代理 `/api` 请求到 `http://localhost:8080`。

## 环境变量

创建 `.env` 文件：

```
VITE_API_BASE_URL=http://localhost:8080/api/v1
```
