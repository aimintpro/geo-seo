# 前台内容后台配置化

## Why
当前前台页面（首页、文章、专题等）使用硬编码的 mock 数据展示内容，无法通过后台管理。需要实现后台配置前台内容的功能，让管理员可以动态管理前台显示的文章、专题、导航等数据。

## What Changes

### 1. 后台内容管理模块
- 创建文章管理（发布、编辑、删除）
- 创建专题/分类管理（创建、编辑、删除分类）
- 创建导航管理（首页 Banner、功能导航配置）
- 创建站点配置（SEO 信息、网站公告）

### 2. 前台数据获取
- 首页数据从 API 获取（Banner、推荐文章、专题列表）
- 专题分类页面数据从 API 获取
- 文章详情页数据从 API 获取
- 站点配置（网站标题、描述、备案信息）

### 3. 数据同步机制
- 前后端共用统一 API 接口
- 后台修改后前台实时/定时刷新
- 保留内容版本历史

## Impact

### Affected Code
- `apps/admin/src/views/content/` - 内容管理视图
- `apps/admin/src/api/` - Admin API 客户端
- `apps/web/composables/` - 前台数据获取 Composable
- `apps/web/pages/` - 前台页面重构

### Affected Specs
- `remove-mock-api-integration` - 扩展 API 集成实现真实数据配置

## ADDED Requirements

### Requirement: 文章管理
管理员必须能够通过后台管理文章内容。

#### Scenario: 创建文章
- **WHEN** 管理员填写文章标题、内容、分类、标签等信息
- **THEN** 点击发布按钮
- **AND** 文章保存到数据库
- **AND** 前台页面显示新文章

#### Scenario: 编辑文章
- **WHEN** 管理员选择已有文章进行编辑
- **THEN** 修改文章内容
- **AND** 保存后前台显示更新后的内容

### Requirement: 专题/分类管理
管理员必须能够管理前台显示的专题和分类。

#### Scenario: 创建专题
- **WHEN** 管理员创建新专题（名称、描述、封面、关联文章）
- **THEN** 专题保存到数据库
- **AND** 专题页面显示新专题

#### Scenario: 配置首页导航
- **WHEN** 管理员配置首页功能导航
- **THEN** 导航项目保存并可排序
- **AND** 前台首页显示配置的导航

### Requirement: 前台数据获取
前台页面必须从 API 获取内容，而非使用硬编码数据。

#### Scenario: 首页加载
- **WHEN** 用户访问首页
- **THEN** 调用 `/api/v1/home` 获取首页配置数据
- **AND** 显示后台配置的文章和专题

#### Scenario: 专题页面加载
- **WHEN** 用户访问专题页面
- **THEN** 调用 `/api/v1/categories/:slug` 获取该专题文章列表
- **AND** 分页显示文章

## MODIFIED Requirements

### Requirement: 前台页面数据
前台页面不再使用 hardcoded mock 数据，改为从 API 获取真实配置数据。

## REMOVED Requirements

### Requirement: Mock 数据展示
**Reason**: 前台内容应由后台配置，不使用静态 mock 数据
**Migration**: 重构前台页面为 API 驱动
