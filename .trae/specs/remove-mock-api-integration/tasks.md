# Tasks

## 1. 重构 Admin API Client
- [x] 1.1: 移除 `client.ts` 中的 `mockTopics`、`mockUsers`、`mockMedia` 数组
- [x] 1.2: 移除 `getMockTopics()`、`getMockUsers()`、`getMockMedia()` 函数
- [x] 1.3: 重写 `topic` API 方法，直接调用后端 `/topics` API
- [x] 1.4: 重写 `user` API 方法，直接调用后端 `/users` API
- [x] 1.5: 重写 `media` API 方法，直接调用后端 `/media` API
- [x] 1.6: 修复 `catch` 块中的错误处理，不返回假的成功响应

## 2. 重构 Auth Store
- [x] 2.1: 移除 `auth.ts` 中的 `getMockUser()` 函数
- [x] 2.2: 移除 `login()` 中的 mock 用户登录逻辑（admin/admin123 等）
- [x] 2.3: 清理 `catch` 块，仅处理真实 API 错误
- [x] 2.4: 确保 API 失败时显示真实错误消息

## 3. 添加环境变量配置
- [x] 3.1: 在 `client.ts` 中添加 `VITE_USE_MOCK` 环境变量检查
- [x] 3.2: 创建 `.env.example` 文件，包含所有环境变量说明
- [ ] 3.3: 确保开发环境可以切换 mock 模式（可选）

## 4. 验证和测试
- [ ] 4.1: 验证专题管理页面调用真实 API
- [ ] 4.2: 验证用户管理页面调用真实 API
- [ ] 4.3: 验证媒体库页面调用真实 API
- [ ] 4.4: 验证登录功能使用真实 API
- [ ] 4.5: 验证错误处理正确显示错误消息

## Task Dependencies
- Task 1 和 Task 2 可以并行执行
- Task 3 可以在 Task 1 和 Task 2 完成后添加
- Task 4 必须在 Task 1-3 完成后执行
