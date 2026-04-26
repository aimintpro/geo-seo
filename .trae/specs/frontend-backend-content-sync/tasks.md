# Tasks

## Phase 1: 后台内容管理模块

- [x] Task 1: 创建文章管理 API 接口（CRUD） ✅
  - [x] SubTask 1.1: 定义文章数据结构
  - [x] SubTask 1.2: 实现文章列表接口
  - [x] SubTask 1.3: 实现文章创建接口
  - [x] SubTask 1.4: 实现文章编辑接口
  - [x] SubTask 1.5: 实现文章删除接口

- [x] Task 2: 创建专题/分类管理 API 接口 ✅
  - [x] SubTask 2.1: 定义专题数据结构
  - [x] SubTask 2.2: 实现专题列表接口
  - [x] SubTask 2.3: 实现专题创建/编辑接口
  - [x] SubTask 2.4: 实现专题删除接口

- [x] Task 3: 创建站点配置 API 接口 ✅
  - [x] SubTask 3.1: 定义站点配置数据结构
  - [x] SubTask 3.2: 实现配置获取/更新接口
  - [x] SubTask 3.3: 实现公告管理接口

- [x] Task 4: 后台管理页面开发 ✅
  - [x] SubTask 4.1: 文章列表页面
  - [x] SubTask 4.2: 文章编辑器页面
  - [x] SubTask 4.3: 专题管理页面
  - [x] SubTask 4.4: 站点配置页面

## Phase 2: 前台页面数据重构

- [x] Task 5: 首页数据重构 ✅
  - [x] SubTask 5.1: 创建首页数据获取 Composable (useHomeData.ts)
  - [x] SubTask 5.2: 重构首页 Banner 显示
  - [x] SubTask 5.3: 重构文章列表显示

- [x] Task 6: 专题页面数据重构 ✅
  - [x] SubTask 6.1: 创建专题数据获取 Composable (useCategoryData.ts)
  - [x] SubTask 6.2: 重构专题列表页面
  - [x] SubTask 6.3: 重构专题详情页面

- [x] Task 7: 文章详情页数据重构 ✅
  - [x] SubTask 7.1: 创建文章数据获取 Composable
  - [x] SubTask 7.2: 重构文章详情页

## Phase 3: 导航和Footer配置

- [ ] Task 10: 顶部导航配置功能
  - [ ] SubTask 10.1: 创建导航数据结构 (NavItem)
  - [ ] SubTask 10.2: 添加导航 API Mock 数据
  - [ ] SubTask 10.3: 创建导航配置页面 (NavSettingsView.vue)
  - [ ] SubTask 10.4: 前台动态读取导航配置

- [ ] Task 11: 底部Footer配置功能
  - [ ] SubTask 11.1: 添加Footer配置数据结构
  - [ ] SubTask 11.2: 添加Footer API Mock 数据
  - [ ] SubTask 11.3: 创建Footer配置页面 (FooterSettingsView.vue)
  - [ ] SubTask 11.4: 前台动态读取Footer配置

- [ ] Task 12: 前后台数据同步
  - [ ] SubTask 12.1: 前台读取导航配置
  - [ ] SubTask 12.2: 前台读取Footer配置
  - [ ] SubTask 12.3: 测试配置生效

## Phase 4: 文档与部署

- [x] Task 9: 文档与部署 ✅
  - [x] SubTask 9.1: 更新 API 文档
  - [x] SubTask 9.2: 配置说明文档

# Task Dependencies
- Task 10, 11 依赖 Task 3 (站点配置 API)
- Task 12 依赖 Task 10, Task 11
