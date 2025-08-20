#!/bin/bash

# 集成测试脚本
# 测试用户服务与API网关的集成

set -e

echo "=== 开始集成测试 ==="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 测试配置
GATEWAY_URL="http://localhost:8080"
USER_SERVICE_PORT="50051"
API_BASE_URL="${GATEWAY_URL}/api/v1"

# 测试计数器
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# 测试函数
run_test() {
    local test_name="$1"
    local test_command="$2"
    local expected_status="$3"
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -e "\n${YELLOW}测试: ${test_name}${NC}"
    
    if eval "$test_command"; then
        echo -e "${GREEN}✓ 通过${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo -e "${RED}✗ 失败${NC}"
        FAILED_TESTS=$((FAILED_TESTS + 1))
    fi
}

# 检查服务是否运行
check_service() {
    local service_name="$1"
    local port="$2"
    
    echo "检查 ${service_name} 是否运行在端口 ${port}..."
    
    if netstat -tuln 2>/dev/null | grep -q ":$port "; then
        echo -e "${GREEN}✓ ${service_name} 正在运行${NC}"
        return 0
    else
        echo -e "${RED}✗ ${service_name} 未运行${NC}"
        return 1
    fi
}

# 检查API网关健康状态
check_gateway_health() {
    echo "检查API网关健康状态..."
    
    local response=$(curl -s -o /dev/null -w "%{http_code}" "${GATEWAY_URL}/health")
    
    if [ "$response" = "200" ]; then
        echo -e "${GREEN}✓ API网关健康检查通过${NC}"
        return 0
    else
        echo -e "${RED}✗ API网关健康检查失败 (状态码: $response)${NC}"
        return 1
    fi
}

# 测试用户注册
test_user_register() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/register_response.json \
        -X POST "${API_BASE_URL}/users/register" \
        -H "Content-Type: application/json" \
        -d '{
            "username": "testuser",
            "email": "test@example.com",
            "password": "123456"
        }')
    
    if [ "$response" = "200" ]; then
        echo "注册响应: $(cat /tmp/register_response.json)"
        return 0
    else
        echo "注册失败，状态码: $response"
        return 1
    fi
}

# 测试用户登录
test_user_login() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/login_response.json \
        -X POST "${API_BASE_URL}/users/login" \
        -H "Content-Type: application/json" \
        -d '{
            "username": "testuser",
            "password": "123456"
        }')
    
    if [ "$response" = "200" ]; then
        echo "登录响应: $(cat /tmp/login_response.json)"
        # 提取token用于后续测试
        TOKEN=$(cat /tmp/login_response.json | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
        echo "获取到token: $TOKEN"
        return 0
    else
        echo "登录失败，状态码: $response"
        return 1
    fi
}

# 测试获取用户信息
test_get_user() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/user_response.json \
        -X GET "${API_BASE_URL}/users/1" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "获取用户信息响应: $(cat /tmp/user_response.json)"
        return 0
    else
        echo "获取用户信息失败，状态码: $response"
        return 1
    fi
}

# 测试认证API
test_authenticated_api() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/me_response.json \
        -X GET "${API_BASE_URL}/me" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "认证API响应: $(cat /tmp/me_response.json)"
        return 0
    else
        echo "认证API失败，状态码: $response"
        return 1
    fi
}

# 测试无认证访问
test_unauthorized_access() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/unauthorized_response.json \
        -X GET "${API_BASE_URL}/me")
    
    if [ "$response" = "401" ]; then
        echo "无认证访问正确返回401"
        return 0
    else
        echo "无认证访问未正确返回401，状态码: $response"
        return 1
    fi
}

# 测试视频API
test_video_api() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/videos_response.json \
        -X GET "${API_BASE_URL}/videos" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "视频API响应: $(cat /tmp/videos_response.json)"
        return 0
    else
        echo "视频API失败，状态码: $response"
        return 1
    fi
}

# 测试社交API
test_social_api() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/social_response.json \
        -X GET "${API_BASE_URL}/social/followers" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "社交API响应: $(cat /tmp/social_response.json)"
        return 0
    else
        echo "社交API失败，状态码: $response"
        return 1
    fi
}

# 测试消息API
test_message_api() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/messages_response.json \
        -X GET "${API_BASE_URL}/messages" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "消息API响应: $(cat /tmp/messages_response.json)"
        return 0
    else
        echo "消息API失败，状态码: $response"
        return 1
    fi
}

# 测试推荐API
test_recommendation_api() {
    local response=$(curl -s -w "%{http_code}" -o /tmp/recommendations_response.json \
        -X GET "${API_BASE_URL}/recommendations" \
        -H "Authorization: Bearer ${TOKEN}")
    
    if [ "$response" = "200" ]; then
        echo "推荐API响应: $(cat /tmp/recommendations_response.json)"
        return 0
    else
        echo "推荐API失败，状态码: $response"
        return 1
    fi
}

# 主测试流程
main() {
    echo "=== 迷你抖音后端集成测试 ==="
    echo "测试时间: $(date)"
    echo "API网关地址: ${GATEWAY_URL}"
    echo "用户服务端口: ${USER_SERVICE_PORT}"
    echo ""
    
    # 检查服务状态
    echo "=== 服务状态检查 ==="
    check_service "API网关" "8080" || {
        echo -e "${RED}API网关未运行，请先启动服务${NC}"
        exit 1
    }
    
    check_gateway_health || {
        echo -e "${RED}API网关健康检查失败${NC}"
        exit 1
    }
    
    # 运行测试
    echo -e "\n=== 开始API测试 ==="
    
    run_test "用户注册" "test_user_register" "200"
    run_test "用户登录" "test_user_login" "200"
    run_test "获取用户信息" "test_get_user" "200"
    run_test "认证API访问" "test_authenticated_api" "200"
    run_test "无认证访问" "test_unauthorized_access" "401"
    run_test "视频API" "test_video_api" "200"
    run_test "社交API" "test_social_api" "200"
    run_test "消息API" "test_message_api" "200"
    run_test "推荐API" "test_recommendation_api" "200"
    
    # 输出测试结果
    echo -e "\n=== 测试结果汇总 ==="
    echo "总测试数: $TOTAL_TESTS"
    echo -e "通过: ${GREEN}$PASSED_TESTS${NC}"
    echo -e "失败: ${RED}$FAILED_TESTS${NC}"
    
    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "\n${GREEN}🎉 所有测试通过！${NC}"
        exit 0
    else
        echo -e "\n${RED}❌ 有 $FAILED_TESTS 个测试失败${NC}"
        exit 1
    fi
}

# 清理函数
cleanup() {
    echo "清理临时文件..."
    rm -f /tmp/*_response.json
}

# 设置退出时清理
trap cleanup EXIT

# 运行主函数
main "$@"
