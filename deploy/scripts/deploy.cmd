@echo off
setlocal enabledelayedexpansion

echo =========================================
echo   AI Blog Platform - 部署脚本
echo =========================================

where docker >nul 2>nul
if %errorlevel% neq 0 (
    echo 错误: Docker 未安装
    exit /b 1
)

where docker-compose >nul 2>nul
if %errorlevel% neq 0 (
    echo 错误: Docker Compose 未安装
    exit /b 1
)

if not exist .env (
    echo 创建 .env 文件...
    copy .env.example .env
    echo 请编辑 .env 文件设置密码
)

set ACTION=%1
if "%ACTION%"=="" set ACTION=up

if "%ACTION%"=="up" (
    echo 启动所有服务...
    docker-compose up -d --build
    echo.
    echo 等待服务启动...
    timeout /t 10 /nobreak >nul
    echo.
    echo 检查服务状态...
    docker-compose ps
    echo.
    echo =========================================
    echo   服务已启动!
    echo =========================================
    echo   前台博客: http://localhost:3000
    echo   后台管理: http://localhost:3100
    echo   API 接口: http://localhost:8080
    echo   MinIO:    http://localhost:9000
    echo   Meilisearch: http://localhost:7700
    echo =========================================
) else if "%ACTION%"=="down" (
    echo 停止所有服务...
    docker-compose down
    echo 服务已停止
) else if "%ACTION%"=="restart" (
    echo 重启所有服务...
    docker-compose restart
    echo 服务已重启
) else if "%ACTION%"=="logs" (
    docker-compose logs -f
) else if "%ACTION%"=="status" (
    docker-compose ps
) else if "%ACTION%"=="clean" (
    echo 清理所有数据和服务...
    docker-compose down -v
    echo 已清理所有数据和容器
) else (
    echo 用法: deploy.cmd [up^|down^|restart^|logs^|status^|clean]
    echo   up     - 启动所有服务
    echo   down   - 停止所有服务
    echo   restart - 重启所有服务
    echo   logs   - 查看日志
    echo   status - 查看服务状态
    echo   clean  - 清理所有数据
)

endlocal