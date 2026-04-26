# 顶部导航和底部Footer配置功能实现计划

## 项目现状分析

### 1. 后台管理前端 (apps/admin)
- ✅ 已存在 `NavSettingsView.vue` - 导航配置界面
- ✅ 已存在 `FooterSettingsView.vue` - Footer配置界面
- ✅ `api/client.ts` 中已定义 nav 和 footer 的 API 方法
- ⚠️ 目前使用 mock 数据，在开发模式下模拟 API

### 2. 后端 API 服务 (apps/api)
- ❌ **缺失** NavItem 和 FooterConfig 数据库模型
- ❌ **缺失** Nav 和 Footer 的 Handler
- ❌ **缺失** Nav 和 Footer 的 Repository
- ❌ **缺失** API 路由注册

### 3. 前台 Web 应用 (apps/web)
- ❌ `layouts/default.vue` 中导航和 Footer 使用**硬编码数据**
- ❌ 未实现从 API 动态获取配置

---

## 实现计划

### 第一阶段：数据库层（Model）

#### 1.1 创建 NavItem 模型
- 文件：`apps/api/internal/model/nav.go`
- 字段：
  - `ID` (uint, 主键)
  - `Label` (string) - 显示名称
  - `To` (string) - 链接路径
  - `Icon` (string, optional) - 图标
  - `Order` (int) - 排序
  - `Status` (string) - 状态：active/inactive
  - `ParentID` (*uint, optional) - 支持多级菜单
  - `CreatedAt`, `UpdatedAt`

#### 1.2 创建 FooterConfig 模型
- 文件：`apps/api/internal/model/footer.go`
- 字段：
  - `ID` (uint, 主键)
  - `BrandName` (string) - 品牌名称
  - `BrandDescription` (string) - 品牌描述
  - `SocialLinks` (JSON) - 社交链接（telegram, email, github等）
  - `Copyright` (string) - 版权信息
  - `IcpNumber` (string) - 备案号
  - `PoliceNumber` (string, optional) - 公安备案号
  - `CreatedAt`, `UpdatedAt`

#### 1.3 创建 FooterColumn 模型（Footer的链接列）
- 文件：`apps/api/internal/model/footer.go`
- 字段：
  - `ID` (uint, 主键)
  - `Title` (string) - 列标题
  - `Order` (int) - 排序
  - `FooterID` (uint) - 关联 FooterConfig
  - `Links` (JSON) - 该列的链接列表

---

### 第二阶段：数据访问层（Repository）

#### 2.1 创建 NavRepository
- 文件：`apps/api/internal/repository/nav_repo.go`
- 方法：
  - `FindAll()` - 获取所有导航项（按 order 排序）
  - `FindByID(id uint)` - 根据 ID 获取
  - `Create(nav *NavItem)` - 创建
  - `Update(id uint, updates map[string]interface{})` - 更新
  - `Delete(id uint)` - 删除
  - `BulkUpdate(navs []NavItem)` - 批量更新（用于排序和状态更新）

#### 2.2 创建 FooterRepository
- 文件：`apps/api/internal/repository/footer_repo.go`
- 方法：
  - `Get()` - 获取唯一的 Footer 配置（单例模式）
  - `Update(footer *FooterConfig)` - 更新配置
  - `GetColumns()` - 获取 Footer 列
  - `UpdateColumns(columns []FooterColumn)` - 更新列

---

### 第三阶段：业务逻辑层（Handler & DTO）

#### 3.1 创建 DTO 文件
- 文件：`apps/api/internal/dto/nav_dto.go`
- 定义：
  - `NavItemDTO` - 导航项数据传输对象
  - `UpdateNavRequest` - 更新请求

- 文件：`apps/api/internal/dto/footer_dto.go`
- 定义：
  - `FooterConfigDTO` - Footer 配置数据传输对象
  - `FooterColumnDTO` - Footer 列数据传输对象
  - `UpdateFooterRequest` - 更新请求

#### 3.2 创建 NavHandler
- 文件：`apps/api/internal/handler/nav_handler.go`
- 端点：
  - `GET /nav` - 获取导航列表
  - `PUT /nav` - 更新导航配置（支持批量）

#### 3.3 创建 FooterHandler
- 文件：`apps/api/internal/handler/footer_handler.go`
- 端点：
  - `GET /footer` - 获取 Footer 配置
  - `PUT /footer` - 更新 Footer 配置

---

### 第四阶段：路由注册

#### 4.1 修改 router.go
- 文件：`apps/api/internal/handler/router.go`
- 在 `RegisterAdminRoutes` 中添加：
  ```go
  nav := v1.Group("/nav")
  nav.Use(jwtMiddleware)
  {
      nav.GET("", navHandler.Get)
      nav.PUT("", navHandler.Update)
  }
  
  footer := v1.Group("/footer")
  footer.Use(jwtMiddleware)
  {
      footer.GET("", footerHandler.Get)
      footer.PUT("", footerHandler.Update)
  }
  ```

---

### 第五阶段：前台 Web 应用集成

#### 5.1 创建 API 端点（公网）
- 文件：`apps/web/server/api/public/nav.get.ts`
- 返回格式化的导航数据

- 文件：`apps/web/server/api/public/footer.get.ts`
- 返回格式化的 Footer 数据

#### 5.2 修改前台布局组件
- 文件：`apps/web/layouts/default.vue`
- 使用 `useFetch` 从 API 获取导航和 Footer 数据
- 实现响应式配置更新
- 添加数据缓存策略

---

### 第六阶段：后台管理 API 客户端

#### 6.1 更新 API 客户端
- 文件：`apps/admin/src/api/client.ts`
- 确保生产环境下调用真实 API
- 添加错误处理和重试机制

#### 6.2 更新配置界面
- 文件：`apps/admin/src/views/settings/NavSettingsView.vue`
- 支持拖拽排序
- 支持添加子菜单

- 文件：`apps/admin/src/views/settings/FooterSettingsView.vue`
- 支持多列编辑
- 支持链接管理

---

### 第七阶段：数据迁移

#### 7.1 创建迁移文件
- 文件：`apps/api/internal/model/migration.go`
- 添加 `NavItem` 和 `FooterConfig` 表的自动迁移

---

### 第八阶段：测试与验证

#### 8.1 功能测试
- [ ] 后台保存导航配置
- [ ] 后台保存 Footer 配置
- [ ] 前台实时显示配置内容
- [ ] 多级菜单正确渲染
- [ ] 响应式设计验证

#### 8.2 性能测试
- [ ] API 响应时间
- [ ] 缓存机制有效性
- [ ] 并发请求处理

---

## 技术实现要点

### 1. 数据一致性
- 使用数据库事务确保批量更新的一致性
- 实现乐观锁机制避免并发冲突

### 2. 缓存策略
- 前台 API 添加短期缓存（5分钟）
- 使用 etag 支持缓存验证

### 3. 安全性
- 后台管理端点需要 JWT 认证
- 公开端点无认证但有请求频率限制
- 输入验证和 SQL 注入防护

### 4. 用户体验
- 后台保存后即时生效
- 前台配置页面添加表单验证
- 提供默认值和错误恢复

---

## 文件清单

### 需要创建的文件
1. `apps/api/internal/model/nav.go`
2. `apps/api/internal/model/footer.go`
3. `apps/api/internal/repository/nav_repo.go`
4. `apps/api/internal/repository/footer_repo.go`
5. `apps/api/internal/dto/nav_dto.go`
6. `apps/api/internal/dto/footer_dto.go`
7. `apps/api/internal/handler/nav_handler.go`
8. `apps/api/internal/handler/footer_handler.go`
9. `apps/web/server/api/public/nav.get.ts`
10. `apps/web/server/api/public/footer.get.ts`

### 需要修改的文件
1. `apps/api/internal/handler/router.go` - 添加路由
2. `apps/api/internal/model/migration.go` - 添加迁移
3. `apps/api/internal/model/model.go` - 导出新模型
4. `apps/web/layouts/default.vue` - 动态加载配置
5. `apps/admin/src/views/settings/NavSettingsView.vue` - 增强功能
6. `apps/admin/src/views/settings/FooterSettingsView.vue` - 增强功能

---

## 预期效果

1. ✅ 管理员可以在后台配置顶部导航菜单（支持多级）
2. ✅ 管理员可以配置底部 Footer 的品牌信息、列链接、社交链接
3. ✅ 前台页面实时显示后台配置的内容
4. ✅ 配置变更无需重新部署，直接生效
5. ✅ 支持移动端响应式显示
