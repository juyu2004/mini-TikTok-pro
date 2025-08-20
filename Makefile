# 迷你抖音后端 Makefile

# 变量定义
BINARY_DIR=bin
DOCKER_REGISTRY=minitiktok
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS=-ldflags "-X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}"

# Go 相关变量
GO=go
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)
CGO_ENABLED=0

# 服务列表
SERVICES=gateway user-service video-service social-service message-service recommend-service feed-service

# 默认目标
.PHONY: help
help: ## 显示帮助信息
	@echo "迷你抖音后端构建工具"
	@echo ""
	@echo "可用命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# 开发环境设置
.PHONY: setup
setup: ## 设置开发环境
	@echo "设置开发环境..."
	@mkdir -p $(BINARY_DIR)
	@cp env.example .env
	@echo "请编辑 .env 文件配置环境变量"

.PHONY: deps
deps: ## 安装依赖
	@echo "安装 Go 依赖..."
	$(GO) mod download
	$(GO) mod tidy

.PHONY: proto
proto: ## 生成 protobuf 代码
	@echo "生成 protobuf 代码..."
	@for file in api/*.proto; do \
		protoc --go_out=. --go_opt=paths=source_relative \
			--go-grpc_out=. --go-grpc_opt=paths=source_relative \
			--grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
			$$file; \
	done

# 构建目标
.PHONY: build
build: ## 构建所有服务
	@echo "构建所有服务..."
	@mkdir -p $(BINARY_DIR)
	@for service in $(SERVICES); do \
		echo "构建 $$service..."; \
		$(GO) build $(LDFLAGS) -o $(BINARY_DIR)/$$service ./cmd/$$service; \
	done

.PHONY: build-%
build-%: ## 构建指定服务 (例如: make build-gateway)
	@echo "构建 $*..."
	@mkdir -p $(BINARY_DIR)
	$(GO) build $(LDFLAGS) -o $(BINARY_DIR)/$* ./cmd/$*

.PHONY: build-linux
build-linux: ## 构建 Linux 版本
	@echo "构建 Linux 版本..."
	@mkdir -p $(BINARY_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/gateway-linux ./cmd/gateway
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/user-service-linux ./cmd/user-service
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/video-service-linux ./cmd/video-service
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/social-service-linux ./cmd/social-service
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/message-service-linux ./cmd/message-service
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/recommend-service-linux ./cmd/recommend-service
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o $(BINARY_DIR)/feed-service-linux ./cmd/feed-service

# 运行目标
.PHONY: run-all
run-all: ## 运行所有服务
	@echo "启动所有服务..."
	@for service in $(SERVICES); do \
		echo "启动 $$service..."; \
		$(GO) run ./cmd/$$service & \
	done
	@echo "所有服务已启动"

.PHONY: run-%
run-%: ## 运行指定服务 (例如: make run-gateway)
	@echo "启动 $*..."
	$(GO) run ./cmd/$*

# Docker 相关
.PHONY: docker-build
docker-build: ## 构建所有 Docker 镜像
	@echo "构建所有 Docker 镜像..."
	@for service in $(SERVICES); do \
		echo "构建 $$service 镜像..."; \
		docker build -t $(DOCKER_REGISTRY)/$$service:$(VERSION) -f cmd/$$service/Dockerfile .; \
		docker tag $(DOCKER_REGISTRY)/$$service:$(VERSION) $(DOCKER_REGISTRY)/$$service:latest; \
	done

.PHONY: docker-build-%
docker-build-%: ## 构建指定服务的 Docker 镜像
	@echo "构建 $* Docker 镜像..."
	docker build -t $(DOCKER_REGISTRY)/$*:$(VERSION) -f cmd/$*/Dockerfile .
	docker tag $(DOCKER_REGISTRY)/$*:$(VERSION) $(DOCKER_REGISTRY)/$*:latest

.PHONY: docker-push
docker-push: ## 推送所有 Docker 镜像
	@echo "推送所有 Docker 镜像..."
	@for service in $(SERVICES); do \
		echo "推送 $$service 镜像..."; \
		docker push $(DOCKER_REGISTRY)/$$service:$(VERSION); \
		docker push $(DOCKER_REGISTRY)/$$service:latest; \
	done

.PHONY: docker-clean
docker-clean: ## 清理 Docker 镜像
	@echo "清理 Docker 镜像..."
	@for service in $(SERVICES); do \
		docker rmi $(DOCKER_REGISTRY)/$$service:$(VERSION) 2>/dev/null || true; \
		docker rmi $(DOCKER_REGISTRY)/$$service:latest 2>/dev/null || true; \
	done

# 数据库相关
.PHONY: db-migrate
db-migrate: ## 运行数据库迁移
	@echo "运行数据库迁移..."
	$(GO) run scripts/migrate/main.go

.PHONY: db-seed
db-seed: ## 初始化测试数据
	@echo "初始化测试数据..."
	$(GO) run scripts/seed/main.go

.PHONY: db-reset
db-reset: ## 重置数据库
	@echo "重置数据库..."
	$(GO) run scripts/reset/main.go

.PHONY: db-check
db-check: ## 检查数据库连接
	@echo "检查数据库连接..."
	$(GO) run scripts/check/main.go

# 测试相关
.PHONY: test
test: ## 运行单元测试
	@echo "运行单元测试..."
	$(GO) test -v ./...

.PHONY: test-api
test-api: ## 运行API测试
	@echo "运行API测试..."
	@if [ -f scripts/test_api.sh ]; then \
		./scripts/test_api.sh; \
	else \
		echo "API测试脚本不存在"; \
	fi

.PHONY: test-all
test-all: test test-api ## 运行所有测试

.PHONY: test-%
test-%: ## 运行指定服务的测试
	@echo "运行 $* 测试..."
	$(GO) test -v ./internal/service/$*

.PHONY: test-coverage
test-coverage: ## 运行测试并生成覆盖率报告
	@echo "运行测试并生成覆盖率报告..."
	$(GO) test -v -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

.PHONY: test-benchmark
test-benchmark: ## 运行基准测试
	@echo "运行基准测试..."
	$(GO) test -bench=. -benchmem ./...

# 代码质量
.PHONY: lint
lint: ## 运行代码检查
	@echo "运行代码检查..."
	golangci-lint run

.PHONY: fmt
fmt: ## 格式化代码
	@echo "格式化代码..."
	$(GO) fmt ./...
	gofmt -s -w .

.PHONY: vet
vet: ## 运行 go vet
	@echo "运行 go vet..."
	$(GO) vet ./...

.PHONY: security
security: ## 安全扫描
	@echo "运行安全扫描..."
	gosec ./...

# 部署相关
.PHONY: deploy-dev
deploy-dev: ## 部署到开发环境
	@echo "部署到开发环境..."
	docker-compose up -d

.PHONY: deploy-prod
deploy-prod: ## 部署到生产环境
	@echo "部署到生产环境..."
	docker-compose -f docker-compose.prod.yml up -d

.PHONY: status
status: ## 检查服务状态
	@echo "检查服务状态..."
	@for service in $(SERVICES); do \
		echo "检查 $$service..."; \
		curl -f http://localhost:8080/health 2>/dev/null && echo "✓ $$service 运行正常" || echo "✗ $$service 未运行"; \
	done

# 清理目标
.PHONY: clean
clean: ## 清理构建文件
	@echo "清理构建文件..."
	rm -rf $(BINARY_DIR)
	rm -f coverage.out coverage.html

.PHONY: clean-docker
clean-docker: ## 清理 Docker 容器和数据
	@echo "清理 Docker 容器和数据..."
	docker-compose down -v
	docker system prune -f

# 监控相关
.PHONY: monitor
monitor: ## 启动监控服务
	@echo "启动监控服务..."
	docker-compose -f docker-compose.monitoring.yml up -d

.PHONY: logs
logs: ## 查看服务日志
	@echo "查看服务日志..."
	docker-compose logs -f

.PHONY: logs-%
logs-%: ## 查看指定服务的日志
	@echo "查看 $* 日志..."
	docker-compose logs -f $*

# 开发工具
.PHONY: swagger
swagger: ## 生成 Swagger 文档
	@echo "生成 Swagger 文档..."
	swag init -g cmd/gateway/main.go -o cmd/gateway/docs

.PHONY: mock
mock: ## 生成 Mock 代码
	@echo "生成 Mock 代码..."
	mockgen -source=internal/service/interfaces.go -destination=internal/service/mocks.go

# 性能测试
.PHONY: load-test
load-test: ## 运行负载测试
	@echo "运行负载测试..."
	$(GO) run scripts/loadtest/main.go

.PHONY: stress-test
stress-test: ## 运行压力测试
	@echo "运行压力测试..."
	$(GO) run scripts/stresstest/main.go

# 备份和恢复
.PHONY: backup
backup: ## 备份数据
	@echo "备份数据..."
	@DATE=$$(date +%Y%m%d_%H%M%S); \
	docker-compose exec postgres pg_dump -U postgres minitiktok > backup_$$DATE.sql; \
	gzip backup_$$DATE.sql; \
	echo "备份完成: backup_$$DATE.sql.gz"

.PHONY: restore
restore: ## 恢复数据 (需要指定备份文件)
	@echo "恢复数据..."
	@if [ -z "$(BACKUP_FILE)" ]; then \
		echo "请指定备份文件: make restore BACKUP_FILE=backup_20231201_120000.sql.gz"; \
		exit 1; \
	fi; \
	gunzip -c $(BACKUP_FILE) | docker-compose exec -T postgres psql -U postgres minitiktok

# 版本管理
.PHONY: version
version: ## 显示版本信息
	@echo "版本: $(VERSION)"
	@echo "构建时间: $(BUILD_TIME)"

.PHONY: tag
tag: ## 创建版本标签
	@echo "创建版本标签..."
	@read -p "输入版本号 (例如: v1.0.0): " version; \
	git tag -a $$version -m "Release $$version"; \
	git push origin $$version

# 依赖服务管理
.PHONY: start-deps
start-deps: ## 启动依赖服务
	@echo "启动依赖服务..."
	docker-compose up -d postgres redis minio rabbitmq consul jaeger prometheus grafana

.PHONY: stop-deps
stop-deps: ## 停止依赖服务
	@echo "停止依赖服务..."
	docker-compose stop postgres redis minio rabbitmq consul jaeger prometheus grafana

.PHONY: restart-deps
restart-deps: ## 重启依赖服务
	@echo "重启依赖服务..."
	docker-compose restart postgres redis minio rabbitmq consul jaeger prometheus grafana

# 开发辅助
.PHONY: dev-setup
dev-setup: setup deps proto ## 完整开发环境设置
	@echo "开发环境设置完成"

.PHONY: dev-start
dev-start: start-deps run-all ## 启动开发环境
	@echo "开发环境启动完成"

.PHONY: dev-stop
dev-stop: ## 停止开发环境
	@echo "停止开发环境..."
	@pkill -f "go run" || true
	docker-compose down

# 默认目标
.DEFAULT_GOAL := help
