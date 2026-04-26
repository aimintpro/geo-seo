# Tasks

- [x] Task 1: 检查服务器环境
  - [x] 1.1 连接到服务器 43.160.224.196
  - [ ] 1.2 检查 Docker 是否已安装
  - [ ] 1.3 检查 Docker Compose 是否已安装
  - [ ] 1.4 检查 Nginx 是否已安装

- [ ] Task 2: 安装 Docker 环境（如果未安装）
  - [ ] 2.1 安装 Docker
  - [ ] 2.2 安装 Docker Compose
  - [ ] 2.3 启动 Docker 服务

- [ ] Task 3: 构建 Docker 镜像
  - [ ] 3.1 检查项目是否有 Dockerfile
  - [ ] 3.2 创建 Dockerfile（如需要）
  - [ ] 3.3 构建 Docker 镜像

- [ ] Task 4: 推送镜像到服务器
  - [ ] 4.1 将镜像保存为 tar 文件
  - [ ] 4.2 传输镜像到服务器
  - [ ] 4.3 在服务器上加载镜像

- [ ] Task 5: 部署容器
  - [ ] 5.1 创建 docker-compose.yml（如需要）
  - [ ] 5.2 运行容器
  - [ ] 5.3 验证容器运行状态

- [ ] Task 6: 配置 Nginx 反向代理
  - [ ] 6.1 创建 Nginx 配置文件
  - [ ] 6.2 启用并重启 Nginx
  - [ ] 6.3 测试 Nginx 配置

- [ ] Task 7: 配置 HTTPS
  - [ ] 7.1 安装 Certbot
  - [ ] 7.2 获取 Let's Encrypt 证书
  - [ ] 7.3 配置自动续期

- [ ] Task 8: 配置防火墙
  - [ ] 8.1 开放 80 端口（HTTP）
  - [ ] 8.2 开放 443 端口（HTTPS）
  - [ ] 8.3 验证端口访问

- [ ] Task 9: 验证部署
  - [ ] 9.1 访问 https://i18n.love 验证
  - [ ] 9.2 检查 SSL 证书
  - [ ] 9.3 验证应用功能正常

# Task Dependencies
- Task 2 依赖 Task 1 的检查结果
- Task 3 依赖 Task 2
- Task 4 依赖 Task 3
- Task 5 依赖 Task 4
- Task 6 依赖 Task 5
- Task 7 依赖 Task 6
- Task 8 可与 Task 6 并行执行
- Task 9 依赖 Task 7 和 Task 8
