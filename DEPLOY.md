# 迷你抖音后端部署指南

## 目录

- [本地开发部署](#本地开发部署)
- [Docker 部署](#docker-部署)
- [生产环境部署](#生产环境部署)
- [监控和日志](#监控和日志)
- [故障排除](#故障排除)

## 本地开发部署

### 环境要求

- **操作系统**: Linux/macOS/Windows
- **Go**: 1.20+
- **Docker**: 20.10+
- **Docker Compose**: 2.0+
- **内存**: 至少 4GB RAM
- **磁盘空间**: 至少 10GB 可用空间

### 1. 环境准备

#### 安装 Go
```bash
# Linux
wget https://golang.org/dl/go1.20.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.20.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# macOS
brew install go

# Windows
# 下载并安装 Go 安装包
```

#### 安装 Docker
```bash
# Linux
sudo apt-get update
sudo apt-get install docker.io docker-compose
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -aG docker $USER

# macOS
brew install --cask docker

# Windows
# 下载并安装 Docker Desktop
```

#### 安装开发工具
```bash
# 安装 protoc
sudo apt-get install protobuf-compiler

# 安装 Go 工具
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
go install github.com/swaggo/swag/cmd/swag@latest
```

### 2. 项目初始化

```bash
# 克隆项目
git clone <repository-url>
cd mini-TikTok-pro

# 初始化 Go 模块
go mod init github.com/your-username/mini-tiktok-pro

# 安装依赖
go mod tidy
```

### 3. 配置环境变量

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑环境变量
nano .env
```

环境变量配置示例：
```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=minitiktok
DB_SSL_MODE=disable

# Redis配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# MinIO配置
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=videos
MINIO_USE_SSL=false

# RabbitMQ配置
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USER=guest
RABBITMQ_PASSWORD=guest
RABBITMQ_VHOST=/

# Consul配置
CONSUL_HOST=localhost
CONSUL_PORT=8500

# JWT配置
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_EXPIRE_HOURS=24

# 服务端口配置
GATEWAY_PORT=8080
USER_SERVICE_PORT=50051
VIDEO_SERVICE_PORT=50052
SOCIAL_SERVICE_PORT=50053
MESSAGE_SERVICE_PORT=50054
RECOMMEND_SERVICE_PORT=50055
FEED_SERVICE_PORT=50056

# 日志配置
LOG_LEVEL=debug
LOG_FORMAT=json

# 监控配置
PROMETHEUS_PORT=9090
GRAFANA_PORT=3000
JAEGER_PORT=16686
```

### 4. 启动依赖服务

```bash
# 启动所有依赖服务
docker-compose up -d postgres redis minio rabbitmq consul jaeger prometheus grafana

# 检查服务状态
docker-compose ps

# 查看服务日志
docker-compose logs postgres
docker-compose logs redis
docker-compose logs minio
```

### 5. 数据库初始化

```bash
# 运行数据库迁移
make db-migrate

# 初始化测试数据
make db-seed

# 验证数据库连接
make db-check
```

### 6. 启动微服务

```bash
# 方式1: 启动所有服务
make run-all

# 方式2: 分别启动服务
make run-gateway &
make run-user-service &
make run-video-service &
make run-social-service &
make run-message-service &
make run-recommend-service &
make run-feed-service &

# 检查服务状态
make status
```

### 7. 验证部署

```bash
# 检查健康状态
curl -X GET http://localhost:8080/health

# 检查API文档
curl -X GET http://localhost:8080/swagger/

# 测试用户注册
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","email":"test@example.com"}'
```

## Docker 部署

### 1. 构建镜像

```bash
# 构建所有服务镜像
make docker-build

# 或者分别构建
make docker-build-gateway
make docker-build-user-service
make docker-build-video-service
make docker-build-social-service
make docker-build-message-service
make docker-build-recommend-service
make docker-build-feed-service
```

### 2. 启动完整环境

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看服务日志
docker-compose logs -f
```

### 3. 服务访问

启动完成后，可以通过以下地址访问服务：

- **API Gateway**: http://localhost:8080
- **Grafana**: http://localhost:3000 (admin/admin)
- **Jaeger**: http://localhost:16686
- **MinIO Console**: http://localhost:9001 (minioadmin/minioadmin)
- **Consul**: http://localhost:8500
- **Prometheus**: http://localhost:9090

### 4. 停止服务

```bash
# 停止所有服务
docker-compose down

# 停止并删除数据卷
docker-compose down -v

# 停止并删除镜像
docker-compose down --rmi all
```

## 生产环境部署

### 1. 环境准备

#### 服务器要求
- **CPU**: 4核心以上
- **内存**: 8GB以上
- **磁盘**: 100GB以上 SSD
- **网络**: 稳定的网络连接
- **操作系统**: Ubuntu 20.04+ / CentOS 8+

#### 安装必要软件
```bash
# 更新系统
sudo apt update && sudo apt upgrade -y

# 安装 Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# 安装 Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.20.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# 安装 Nginx
sudo apt install nginx -y

# 安装 Certbot (SSL证书)
sudo apt install certbot python3-certbot-nginx -y
```

### 2. 项目部署

```bash
# 克隆项目
git clone <repository-url>
cd mini-TikTok-pro

# 切换到生产分支
git checkout main

# 配置生产环境变量
cp .env.example .env.prod
nano .env.prod
```

生产环境配置示例：
```bash
# 生产环境配置
ENV=production
DEBUG=false

# 数据库配置 (使用外部数据库)
DB_HOST=your-db-host
DB_PORT=5432
DB_USER=minitiktok_user
DB_PASSWORD=strong_password_here
DB_NAME=minitiktok_prod
DB_SSL_MODE=require

# Redis配置 (使用外部Redis)
REDIS_HOST=your-redis-host
REDIS_PORT=6379
REDIS_PASSWORD=redis_password
REDIS_DB=0

# MinIO配置 (使用外部存储)
MINIO_ENDPOINT=your-minio-endpoint
MINIO_ACCESS_KEY=your-access-key
MINIO_SECRET_KEY=your-secret-key
MINIO_BUCKET=minitiktok-videos
MINIO_USE_SSL=true

# 安全配置
JWT_SECRET=very-long-and-very-random-secret-key-for-production
JWT_EXPIRE_HOURS=24

# 服务端口
GATEWAY_PORT=8080
USER_SERVICE_PORT=50051
VIDEO_SERVICE_PORT=50052
SOCIAL_SERVICE_PORT=50053
MESSAGE_SERVICE_PORT=50054
RECOMMEND_SERVICE_PORT=50055
FEED_SERVICE_PORT=50056
```

### 3. 配置 Nginx

```bash
# 创建 Nginx 配置
sudo nano /etc/nginx/sites-available/minitiktok
```

Nginx 配置示例：
```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    # 重定向到 HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name your-domain.com;
    
    # SSL 配置
    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;
    
    # 安全配置
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers ECDHE-RSA-AES256-GCM-SHA512:DHE-RSA-AES256-GCM-SHA512:ECDHE-RSA-AES256-GCM-SHA384:DHE-RSA-AES256-GCM-SHA384;
    ssl_prefer_server_ciphers off;
    
    # API 代理
    location /api/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
    
    # WebSocket 代理
    location /ws {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_set_header Host $host;
    }
    
    # 静态文件
    location / {
        root /var/www/minitiktok;
        try_files $uri $uri/ /index.html;
    }
}
```

```bash
# 启用站点
sudo ln -s /etc/nginx/sites-available/minitiktok /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 4. 配置 SSL 证书

```bash
# 获取 SSL 证书
sudo certbot --nginx -d your-domain.com

# 设置自动续期
sudo crontab -e
# 添加以下行
0 12 * * * /usr/bin/certbot renew --quiet
```

### 5. 启动生产服务

```bash
# 使用生产环境配置启动
docker-compose -f docker-compose.prod.yml up -d

# 检查服务状态
docker-compose -f docker-compose.prod.yml ps

# 查看日志
docker-compose -f docker-compose.prod.yml logs -f
```

### 6. 配置监控

```bash
# 启动监控服务
docker-compose -f docker-compose.monitoring.yml up -d

# 配置 Grafana 数据源
# 访问 http://your-domain.com:3000
# 添加 Prometheus 数据源: http://prometheus:9090
```

## 监控和日志

### 1. 应用监控

#### Prometheus 配置
```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'minitiktok-gateway'
    static_configs:
      - targets: ['gateway:8080']
    metrics_path: '/metrics'
  
  - job_name: 'minitiktok-services'
    static_configs:
      - targets: ['user-service:50051', 'video-service:50052', 'social-service:50053']
```

#### Grafana 仪表板
- 创建系统监控仪表板
- 配置告警规则
- 设置通知渠道

### 2. 日志管理

#### 日志配置
```yaml
# logback.xml
<configuration>
    <appender name="STDOUT" class="ch.qos.logback.core.ConsoleAppender">
        <encoder class="net.logstash.logback.encoder.LoggingEventCompositeJsonEncoder">
            <providers>
                <timestamp/>
                <logLevel/>
                <loggerName/>
                <message/>
                <mdc/>
                <stackTrace/>
            </providers>
        </encoder>
    </appender>
    
    <root level="INFO">
        <appender-ref ref="STDOUT"/>
    </root>
</configuration>
```

#### 日志收集
```bash
# 使用 ELK Stack 收集日志
docker-compose -f docker-compose.logging.yml up -d
```

### 3. 健康检查

```bash
# 创建健康检查脚本
cat > health-check.sh << 'EOF'
#!/bin/bash

# 检查 API Gateway
curl -f http://localhost:8080/health || exit 1

# 检查数据库连接
docker exec minitiktok-postgres pg_isready -U postgres || exit 1

# 检查 Redis 连接
docker exec minitiktok-redis redis-cli ping || exit 1

echo "All services are healthy"
EOF

chmod +x health-check.sh

# 添加到 crontab
echo "*/5 * * * * /path/to/health-check.sh" | crontab -
```

## 故障排除

### 1. 常见问题

#### 服务启动失败
```bash
# 检查端口占用
sudo netstat -tulpn | grep :8080

# 检查 Docker 服务状态
sudo systemctl status docker

# 查看服务日志
docker-compose logs gateway
```

#### 数据库连接问题
```bash
# 检查数据库状态
docker-compose exec postgres psql -U postgres -c "SELECT version();"

# 检查网络连接
docker-compose exec gateway ping postgres

# 检查环境变量
docker-compose exec gateway env | grep DB_
```

#### 文件上传失败
```bash
# 检查 MinIO 状态
docker-compose exec minio mc admin info local

# 检查存储桶
docker-compose exec minio mc ls local

# 检查权限
docker-compose exec minio mc policy list local/videos
```

### 2. 性能优化

#### 数据库优化
```sql
-- 创建索引
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_videos_user_id ON videos(user_id);
CREATE INDEX idx_likes_video_id ON likes(video_id);

-- 分析表
ANALYZE users;
ANALYZE videos;
ANALYZE likes;
```

#### Redis 优化
```bash
# 配置 Redis 持久化
echo "save 900 1" >> redis.conf
echo "save 300 10" >> redis.conf
echo "save 60 10000" >> redis.conf

# 配置内存策略
echo "maxmemory-policy allkeys-lru" >> redis.conf
```

#### 应用优化
```bash
# 启用 Go 性能分析
export GODEBUG=gctrace=1

# 配置连接池
export DB_MAX_OPEN_CONNS=100
export DB_MAX_IDLE_CONNS=10
```

### 3. 备份和恢复

#### 数据库备份
```bash
# 创建备份脚本
cat > backup.sh << 'EOF'
#!/bin/bash
DATE=$(date +%Y%m%d_%H%M%S)
docker-compose exec postgres pg_dump -U postgres minitiktok > backup_$DATE.sql
gzip backup_$DATE.sql
EOF

chmod +x backup.sh

# 添加到 crontab (每天凌晨2点备份)
echo "0 2 * * * /path/to/backup.sh" | crontab -
```

#### 文件备份
```bash
# 备份 MinIO 数据
docker-compose exec minio mc mirror local/videos /backup/videos

# 备份配置文件
tar -czf config_backup_$(date +%Y%m%d).tar.gz .env docker-compose*.yml
```

### 4. 安全加固

#### 网络安全
```bash
# 配置防火墙
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable

# 禁用不必要的服务
sudo systemctl disable telnet
sudo systemctl disable rsh
```

#### 应用安全
```bash
# 定期更新依赖
go mod tidy
go mod download

# 安全扫描
gosec ./...

# 更新 Docker 镜像
docker-compose pull
docker-compose up -d
```

---

通过这个详细的部署指南，你可以成功部署迷你抖音后端系统到各种环境中。记住在生产环境中要特别注意安全性和性能优化。
