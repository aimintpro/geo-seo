#!/bin/bash
set -e

echo "========================================="
echo "  AI Blog Platform - 部署脚本"
echo "========================================="

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "错误: Docker 未安装"
    exit 1
fi

# 检查 Docker Compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "错误: Docker Compose 未安装"
    exit 1
fi

# 创建环境变量文件
if [ ! -f .env ]; then
    echo "创建 .env 文件..."
    cp .env.example .env
    echo "请编辑 .env 文件设置密码"
fi

# 解析命令行参数
ACTION=${1:-up}

case $ACTION in
    up)
        echo "启动所有服务..."
        docker-compose up -d --build
        echo ""
        echo "等待服务启动..."
        sleep 10
        echo ""
        echo "检查服务状态..."
        docker-compose ps
        echo ""
        echo "========================================="
        echo "  服务已启动!"
        echo "========================================="
        echo "  前台博客: http://localhost:3000"
        echo "  后台管理: http://localhost:3100"
        echo "  API 接口: http://localhost:8080"
        echo "  MinIO:    http://localhost:9000"
        echo "  Meilisearch: http://localhost:7700"
        echo "========================================="
        ;;
    down)
        echo "停止所有服务..."
        docker-compose down
        echo "服务已停止"
        ;;
    restart)
        echo "重启所有服务..."
        docker-compose restart
        echo "服务已重启"
        ;;
    logs)
        docker-compose logs -f
        ;;
    status)
        docker-compose ps
        ;;
    clean)
        echo "清理所有数据和服务..."
        docker-compose down -v
        echo "已清理所有数据和容器"
        ;;
    *)
        echo "用法: ./deploy.sh [up|down|restart|logs|status|clean]"
        echo "  up     - 启动所有服务"
        echo "  down   - 停止所有服务"
        echo "  restart - 重启所有服务"
        echo "  logs   - 查看日志"
        echo "  status - 查看服务状态"
        echo "  clean  - 清理所有数据"
        ;;
esac