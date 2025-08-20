# 迷你抖音后端 (mini-TikTok Backend)

✨ 基于Go语言实现的微服务架构抖音后端项目 ✨

## 项目简介

mini-TikTok是一个基于微服务架构的迷你抖音后端项目，支持用户管理、视频上传/处理、评论、消息互动等核心功能。项目采用 Go 语言开发，结合 gRPC 实现服务间通信，使用 Docker 容器化部署，适配 Kubernetes 集群环境，旨在提供高可扩展性和可维护性的后端解决方案。

## 核心功能

- **用户模块**：注册、登录、个人信息管理、用户关系
- **视频模块**：上传、转码、封面生成、流加载、视频管理
- **互动模块**：评论、点赞、收藏、分享
- **社交模块**：关注/粉丝关系、用户推荐
- **消息模块**：实时聊天、消息通知、系统消息
- **推荐模块**：基于用户行为的视频推荐算法

## 技术架构

### 微服务架构
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   API Gateway   │    │   Load Balancer │    │   Service Mesh  │
│   (HTTP/gRPC)   │    │   (Nginx)       │    │   (Consul)      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
    ┌─────────────┬───────────────┼───────────────┬─────────────┐
    │             │               │               │             │
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│  User   │ │  Video  │ │  Social │ │ Message │ │Recommend│ │  Feed   │
│ Service │ │ Service │ │ Service │ │ Service │ │ Service │ │ Service │
└─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘
    │             │               │               │             │
    └─────────────┴───────────────┼───────────────┴─────────────┘
                                  │
    ┌─────────────┬───────────────┼───────────────┬─────────────┐
    │             │               │               │             │
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│PostgreSQL│ │  Redis  │ │  MinIO  │ │RabbitMQ │ │  Jaeger │ │Prometheus│
│ (主数据) │ │ (缓存)  │ │(文件存储)│ │(消息队列)│ │(链路追踪)│ │ (监控)   │
└─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘
```

### 技术栈

- **开发语言**：Go 1.20+
- **通信协议**：gRPC（服务间）、HTTP/2（网关层）
- **数据存储**：PostgreSQL（主数据库）、Redis（缓存/会话）
- **文件存储**：MinIO（视频文件存储）
- **消息队列**：RabbitMQ（异步任务处理）
- **服务发现**：Consul
- **链路追踪**：Jaeger
- **监控**：Prometheus + Grafana
- **容器化**：Docker、Docker Compose
- **CI/CD**：GitHub Actions

## 快速开始

### 环境要求

- Go 1.20+
- Docker & Docker Compose
- PostgreSQL 14+
- Redis 6+
- MinIO
- RabbitMQ 3.8+

### 本地开发

1. **克隆项目**
```bash
git clone <repository-url>
cd mini-TikTok-pro
```

2. **启动依赖服务**
```bash
docker-compose up -d postgres redis minio rabbitmq consul jaeger prometheus grafana
```

3. **配置环境变量**
```bash
cp .env.example .env
# 编辑 .env 文件配置数据库连接等信息
```

4. **初始化数据库**
```bash
make db-migrate
make db-seed
```

5. **启动服务**
```bash
# 启动所有服务
make run-all

# 或者分别启动
make run-gateway
make run-user-service
make run-video-service
make run-social-service
make run-message-service
make run-recommend-service
make run-feed-service
```

6. **访问服务**
- API Gateway: http://localhost:8080
- Grafana: http://localhost:3000
- Jaeger: http://localhost:16686
- MinIO Console: http://localhost:9001

### Docker 部署

```bash
# 构建所有服务镜像
make docker-build

# 启动完整环境
docker-compose up -d

# 查看服务状态
docker-compose ps
```

## API 文档

启动服务后，访问以下地址查看API文档：
- Swagger UI: http://localhost:8080/swagger/
- gRPC Reflection: http://localhost:8080/grpc/

## 项目结构

```
mini-TikTok-pro/
├── api/                    # API 定义 (protobuf)
├── cmd/                    # 服务入口
│   ├── gateway/           # API 网关
│   ├── user-service/      # 用户服务
│   ├── video-service/     # 视频服务
│   ├── social-service/    # 社交服务
│   ├── message-service/   # 消息服务
│   ├── recommend-service/ # 推荐服务
│   └── feed-service/      # 动态服务
├── internal/              # 内部包
│   ├── config/           # 配置管理
│   ├── database/         # 数据库操作
│   ├── middleware/       # 中间件
│   ├── models/           # 数据模型
│   ├── repository/       # 数据访问层
│   ├── service/          # 业务逻辑层
│   └── utils/            # 工具函数
├── pkg/                  # 公共包
│   ├── auth/             # 认证授权
│   ├── grpc/             # gRPC 工具
│   ├── logger/           # 日志工具
│   └── validator/        # 数据验证
├── scripts/              # 脚本文件
├── deployments/          # 部署配置
├── docker-compose.yml    # Docker 编排
├── Makefile             # 构建脚本
└── README.md            # 项目文档
```

## 开发指南

详细的开发指南请参考 [DEVELOP.md](./DEVELOP.md)

## 部署指南

详细的部署指南请参考 [DEPLOY.md](./DEPLOY.md)

## 贡献指南

1. Fork 项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 联系方式

- 项目维护者：[Your Name]
- 邮箱：[your.email@example.com]
- 项目地址：[https://github.com/your-username/mini-TikTok-pro]

---

⭐ 如果这个项目对你有帮助，请给它一个星标！
