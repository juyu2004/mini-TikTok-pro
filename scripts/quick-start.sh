#!/bin/bash

# 迷你抖音后端快速启动脚本

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  迷你抖音后端快速启动${NC}"
echo -e "${BLUE}================================${NC}"
echo ""

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误: Go未安装${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Go环境检查通过${NC}"

# 检查Docker环境
if ! command -v docker &> /dev/null; then
    echo -e "${YELLOW}警告: Docker未安装，将跳过依赖服务启动${NC}"
    DOCKER_AVAILABLE=false
else
    echo -e "${GREEN}✓ Docker环境检查通过${NC}"
    DOCKER_AVAILABLE=true
fi

# 检查环境文件
if [ ! -f .env ]; then
    echo -e "${YELLOW}创建环境配置文件...${NC}"
    cp .env.example .env
    echo -e "${GREEN}✓ 环境配置文件已创建${NC}"
else
    echo -e "${GREEN}✓ 环境配置文件已存在${NC}"
fi

# 更新Go依赖
echo -e "${BLUE}更新Go依赖...${NC}"
go mod tidy
echo -e "${GREEN}✓ Go依赖更新完成${NC}"

# 启动依赖服务（如果Docker可用）
if [ "$DOCKER_AVAILABLE" = true ]; then
    echo -e "${BLUE}启动依赖服务...${NC}"
    docker-compose up -d postgres redis minio rabbitmq consul jaeger prometheus grafana
    
    # 等待服务启动
    echo -e "${BLUE}等待服务启动...${NC}"
    sleep 10
    
    # 检查服务状态
    echo -e "${BLUE}检查服务状态...${NC}"
    docker-compose ps
else
    echo -e "${YELLOW}跳过依赖服务启动（Docker不可用）${NC}"
fi

# 启动API网关
echo -e "${BLUE}启动API网关...${NC}"
echo -e "${YELLOW}注意: 使用简化模式启动（无需数据库）${NC}"

# 在后台启动网关
nohup go run cmd/gateway/main_simple.go > gateway.log 2>&1 &
GATEWAY_PID=$!

# 等待网关启动
echo -e "${BLUE}等待网关启动...${NC}"
sleep 5

# 检查网关状态
if curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${GREEN}✓ API网关启动成功${NC}"
    echo -e "${BLUE}网关地址: http://localhost:8080${NC}"
    echo -e "${BLUE}健康检查: http://localhost:8080/health${NC}"
    echo -e "${BLUE}API文档: http://localhost:8080/api/v1${NC}"
    echo -e "${BLUE}监控指标: http://localhost:8080/metrics${NC}"
else
    echo -e "${RED}✗ API网关启动失败${NC}"
    echo -e "${YELLOW}查看日志: tail -f gateway.log${NC}"
    exit 1
fi

echo ""
echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  快速测试${NC}"
echo -e "${BLUE}================================${NC}"

# 运行API测试
if [ -f scripts/test_api.sh ]; then
    echo -e "${BLUE}运行API测试...${NC}"
    ./scripts/test_api.sh
else
    echo -e "${YELLOW}API测试脚本不存在${NC}"
fi

echo ""
echo -e "${BLUE}================================${NC}"
echo -e "${BLUE}  使用说明${NC}"
echo -e "${BLUE}================================${NC}"
echo -e "${GREEN}1. 停止服务:${NC} pkill -f main_simple"
echo -e "${GREEN}2. 查看日志:${NC} tail -f gateway.log"
echo -e "${GREEN}3. 运行测试:${NC} make test-api"
echo -e "${GREEN}4. 构建项目:${NC} make build"
echo -e "${GREEN}5. 查看帮助:${NC} make help"
echo ""
echo -e "${GREEN}项目文档:${NC}"
echo -e "  - README.md: 项目介绍"
echo -e "  - DEVELOP.md: 开发计划"
echo -e "  - DEPLOY.md: 部署指南"
echo -e "  - PROJECT_STATUS.md: 项目状态"
echo ""
echo -e "${BLUE}迷你抖音后端启动完成！🎉${NC}"
