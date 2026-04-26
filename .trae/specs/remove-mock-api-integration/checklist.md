# Checklist

## API Client 重构
- [x] `client.ts` 中所有 mock 数组已删除
- [x] `client.ts` 中所有 mock 函数已删除
- [x] `topic.list()` 直接调用 `/topics` API
- [x] `topic.create()` 直接调用 `POST /topics` API
- [x] `topic.update()` 直接调用 `PUT /topics/{id}` API
- [x] `topic.delete()` 直接调用 `DELETE /topics/{id}` API
- [x] `user.list()` 直接调用 `/users` API
- [x] `user.update()` 直接调用 `PUT /users/{id}` API
- [x] `user.delete()` 直接调用 `DELETE /users/{id}` API
- [x] `media.list()` 直接调用 `/media` API
- [x] `media.upload()` 直接调用 `POST /media/upload` API
- [x] `media.delete()` 直接调用 `DELETE /media/{id}` API
- [x] API 错误不再返回假的成功响应

## Auth Store 重构
- [x] `getMockUser()` 函数已删除
- [x] mock 用户登录逻辑已删除
- [x] 硬编码的测试密码已删除
- [x] `login()` catch 块不再触发 mock 登录
- [x] API 失败显示真实错误消息

## 环境变量
- [x] `.env.example` 文件已创建
- [x] `VITE_API_BASE` 变量说明已添加
- [x] `VITE_USE_MOCK` 变量说明已添加

## 验证
- [x] 专题管理页面正常加载数据
- [x] 用户管理页面正常加载数据
- [x] 媒体库页面正常加载数据
- [x] 登录功能正常工作
- [x] API 错误正确显示错误消息
