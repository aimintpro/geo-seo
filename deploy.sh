#!/bin/bash
set -e

SERVER_IP="43.160.224.196"
DOMAIN="i18n.love"
PROJECT_DIR="d:\aitool\geo_seo"
SSH_KEY="D:\Downloads\boke.pem"

echo "=== 开始部署到服务器 $SERVER_IP ==="

echo "Step 1: 构建 Docker 镜像..."
cd "$PROJECT_DIR"
docker build -f apps/api/Dockerfile -t geo-seo-api:latest apps/api
docker build -f apps/web/Dockerfile -t geo-seo-web:latest apps/web
docker build -f apps/admin/Dockerfile -t geo-seo-admin:latest apps/admin

echo "Step 2: 保存镜像为 tar 文件..."
docker save -o /tmp/geo-seo-api.tar geo-seo-api:latest
docker save -o /tmp/geo-seo-web.tar geo-seo-web:latest
docker save -o /tmp/geo-seo-admin.tar geo-seo-admin:latest

echo "Step 3: 复制文件到服务器..."
scp -i "$SSH_KEY" /tmp/geo-seo-api.tar root@$SERVER_IP:/tmp/
scp -i "$SSH_KEY" /tmp/geo-seo-web.tar root@$SERVER_IP:/tmp/
scp -i "$SSH_KEY" /tmp/geo-seo-admin.tar root@$SERVER_IP:/tmp/
scp -i "$SSH_KEY" "$PROJECT_DIR/docker-compose.yml" root@$SERVER_IP:/opt/geo-seo/

echo "Step 4: 在服务器上执行部署..."
ssh -i "$SSH_KEY" root@$SERVER_IP << 'ENDSSH'
cd /opt/geo-seo

echo "加载 Docker 镜像..."
docker load -i /tmp/geo-seo-api.tar
docker load -i /tmp/geo-seo-web.tar
docker load -i /tmp/geo-seo-admin.tar

echo "创建数据目录..."
mkdir -p /opt/geo-seo/data

echo "启动容器..."
docker-compose down 2>/dev/null || true
docker-compose up -d

echo "检查容器状态..."
docker-compose ps
ENDSSH

echo "Step 5: 配置 Nginx 反向代理..."
ssh -i "$SSH_KEY" root@$SERVER_IP << 'ENDSSH'
cat > /etc/nginx/conf.d/i18n-love.conf << 'NGINXCONF'
server {
    listen 80;
    server_name i18n.love;

    location /api/ {
        proxy_pass http://localhost:8080/;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }

    location / {
        proxy_pass http://localhost:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }
}
NGINXCONF

nginx -t && systemctl reload nginx
ENDSSH

echo "Step 6: 配置 HTTPS (Let's Encrypt)..."
ssh -i "$SSH_KEY" root@$SERVER_IP << 'ENDSSH'
apt-get update && apt-get install -y certbot python3-certbot-nginx
certbot --nginx -d i18n.love --non-interactive --agree-tos -m admin@i18n.love
systemctl enable certbot.timer
ENDSSH

echo "=== 部署完成 ==="
echo "请确保域名 i18n.love 已解析到 $SERVER_IP"
echo "访问 https://i18n.love 验证部署"
