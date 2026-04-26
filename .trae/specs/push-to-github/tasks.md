# Push to GitHub 任务列表

## 任务清单

- [x] 任务 1: 初始化 Git 仓库
  - 在项目根目录执行 `git init`
  - 验证 .git 目录已创建

- [x] 任务 2: 创建 .gitignore 文件
  - 创建项目根目录的 .gitignore 文件
  - 包含必要的忽略规则（node_modules, dist, .env 等）
  - 确保不忽略关键文件

- [ ] 任务 3: 提交所有代码
  - 执行 `git add .` 添加所有文件
  - 执行 `git commit -m "Initial commit"` 提交代码
  - 检查提交状态

- [ ] 任务 4: 创建 GitHub 私有仓库
  - 提供手动创建步骤给用户
  - 用户在 GitHub 上创建 geo-seo 私有仓库

- [ ] 任务 5: 配置远程仓库并推送
  - 执行 `git remote add origin` 添加远程仓库
  - 执行 `git branch -M main` 重命名主分支
  - 执行 `git push -u origin main` 推送代码

- [ ] 任务 6: 验证推送结果
  - 检查 GitHub 仓库是否包含所有文件
  - 确认代码已成功同步

## 任务依赖关系

- [任务 5] 依赖 [任务 4]（需要 GitHub 仓库 URL）
- [任务 6] 依赖 [任务 5]（需要完成推送）
- [任务 3] 依赖 [任务 1] 和 [任务 2]

## 注意事项

- .gitignore 必须先创建再 add，避免提交不必要的文件
- GitHub CLI 未安装，需要用户提供手动创建仓库的步骤
- 首次推送需要 -u 参数设置上游分支
