# 移除 Mock 数据，实现真实 API 集成

## Why
当前项目存在多处混用 mock 数据和真实 API 调用的问题，导致：
- 功能无法正常对接后端
- 错误被 mock 掩盖，难以排查
- 安全隐患（密码硬编码在前端）
- 开发时无法验证真实 API 是否正常工作

## What Changes

### 1. Admin API Client 重构
- 移除 `client.ts` 中的所有 mock 数据（`mockTopics`、`mockUsers`、`mockMedia`）
- 所有 API 方法改为直接调用真实后端 API
- 保留错误后备机制，但明确区分"API 错误"和"网络错误"

### 2. Auth Store 重构
- 移除 `auth.ts` 中的 mock 用户登录逻辑
- 移除硬编码的测试密码
- 真实 API 失败时显示明确错误信息

### 3. 错误处理标准化
- 统一错误响应格式
- 区分业务错误和系统错误
- 添加请求日志便于调试

### 4. 添加环境变量控制
- `VITE_USE_MOCK`: 控制是否使用 mock（仅开发调试用）
- `VITE_API_BASE`: API 基础 URL

## Impact

### Affected Code
- `apps/admin/src/api/client.ts` - API 客户端重构
- `apps/admin/src/stores/auth.ts` - 认证 Store 重构
- `apps/admin/src/views/topic/TopicListView.vue` - 专题管理视图
- `apps/admin/src/views/user/UserListView.vue` - 用户管理视图
- `apps/admin/src/views/media/MediaLibraryView.vue` - 媒体库视图

### Affected Specs
- 无（新增能力）

## ADDED Requirements

### Requirement: 真实 API 集成
系统必须能够正常调用后端 API，不使用任何 mock 数据。

#### Scenario: 专题列表加载
- **WHEN** 用户访问专题管理页面
- **THEN** 系统调用 `GET /topics` API 获取真实数据
- **AND** 显示加载状态
- **AND** 错误时显示错误消息

#### Scenario: API 请求失败
- **WHEN** API 请求返回错误
- **THEN** 显示具体的错误消息
- **AND** 不返回假的成功响应

### Requirement: 认证流程
用户登录必须使用真实 API。

#### Scenario: 登录成功
- **WHEN** 用户输入正确的用户名和密码
- **THEN** 系统调用 `POST /auth/login` API
- **AND** 保存返回的 token
- **AND** 跳转到管理后台

#### Scenario: 登录失败
- **WHEN** 用户输入错误的用户名或密码
- **THEN** 系统显示 API 返回的错误消息
- **AND** 不使用 mock 用户登录

## MODIFIED Requirements

### Requirement: API 客户端
原有的 mock 客户端改为真实 API 客户端。

## REMOVED Requirements

### Requirement: Mock 登录
**Reason**: 存在安全风险，密码硬编码在前端
**Migration**: 使用真实 API 登录

### Requirement: Mock 数据函数
**Reason**: 无法验证真实 API 是否正常
**Migration**: 删除所有 mock 数据和相关函数
