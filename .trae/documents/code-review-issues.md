# 项目全面审查结果

## 审查时间
2026-04-18

---

## 🔴 P0 级别问题（严重）

### 1. 后端路由缺失关键 API
**文件**: `apps/api/internal/handler/router.go`

**问题**:
- 公开路由 `/public` 注册了完整的文章 CRUD，但这些应该需要认证
- 缺少 `/topics`, `/media` 路由注册
- 缺少管理员 `/users` 路由注册

**修复**: 创建缺失的路由注册

---

### 2. Admin API Client 缺失关键方法
**文件**: `apps/admin/src/api/client.ts`

**问题**: 
- 缺少 `article` API 方法
- 缺少 `category` API 方法
- 缺少 `tag` API 方法
- 这些是 Admin 后台管理功能必需的

**修复**: 添加缺失的 API 方法

---

### 3. Admin Store 未对接后端 API
**文件**: `apps/admin/src/stores/article.ts`

**问题**: 
- Store 只有前端状态管理，缺少 API 调用逻辑
- 无法从后端获取数据

**修复**: 添加 API 调用方法

---

## 🟡 P1 级别问题（重要）

### 4. JWT Secret 硬编码
**文件**: `apps/api/internal/handler/router.go:120`

```go
Secret: "your-secret-key-change-in-production",
```

**风险**: 安全风险
**建议**: 使用环境变量配置

---

### 5. 后端错误处理不一致
**文件**: `apps/api/internal/handler/*.go`

**问题**: 部分 handler 返回详细错误，部分返回通用错误

---

### 6. 后端缺少用户管理管理员 Handler
**文件**: `apps/api/internal/handler/`

**问题**: Admin Handler (`admin.go`) 功能完整但未在路由中注册
**现状**: 
- `ListUsers` ✅
- `GetUser` ✅
- `UpdateUserStatus` ✅
- `DeleteUser` ✅

**修复**: 在路由中注册管理员路由

---

## 🟢 P2 级别问题（优化）

### 7. Web API 路径不一致
**文件**: `apps/web/composables/useApi.ts`

**问题**: 
- 使用 `/public/articles`
- 后端注册的是 `/articles`（在 public 组下已经是 `/api/v1/public/articles`）

**建议**: 统一使用后端实际路径

---

### 8. 代码重复
**问题**: 
- 多个 handler 中的分页计算逻辑重复
- ToDTO 转换逻辑分散

**建议**: 抽取公共函数

---

## 📋 问题优先级汇总

| 优先级 | 问题 | 影响范围 |
|--------|------|----------|
| P0 | 后端路由缺失 | Admin 功能不可用 |
| P0 | Admin API Client 缺失 | Admin 功能不可用 |
| P0 | Admin Store 未对接 API | Admin 功能不可用 |
| P1 | JWT Secret 硬编码 | 安全风险 |
| P1 | 错误处理不一致 | 调试困难 |
| P1 | 用户管理路由未注册 | 功能不可用 |
| P2 | API 路径不一致 | 数据获取异常 |
| P2 | 代码重复 | 维护困难 |

---

## 修复计划

### 阶段 1: 后端路由修复
1. 创建缺失的路由注册函数
2. 注册 `/topics`, `/media`, `/users` 路由
3. 保护需要认证的路由

### 阶段 2: Admin API Client 修复
1. 添加 `article`, `category`, `tag` API 方法
2. 确保类型定义与后端一致

### 阶段 3: Admin Store 修复
1. 在 store 中集成 API 调用
2. 添加数据加载方法

### 阶段 4: 安全修复
1. JWT Secret 使用环境变量
2. 统一错误处理格式
