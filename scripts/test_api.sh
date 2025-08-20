#!/bin/bash

# 迷你抖音后端 API 测试脚本

BASE_URL="http://localhost:8080"
API_BASE="$BASE_URL/api/v1"

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 测试计数器
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# 测试函数
test_api() {
    local test_name="$1"
    local method="$2"
    local endpoint="$3"
    local data="$4"
    local expected_status="$5"
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    
    echo -e "${BLUE}Testing: $test_name${NC}"
    
    # 构建curl命令
    local curl_cmd="curl -s -w '%{http_code}' -X $method"
    
    if [ ! -z "$data" ]; then
        curl_cmd="$curl_cmd -H 'Content-Type: application/json' -d '$data'"
    fi
    
    # 检查是否需要认证
    local needs_auth=false
    case "$endpoint" in
        *"/users/profile"*|*"/users/profile"*|*"/videos/upload"*|*"/videos/"*"PUT"*|*"/videos/"*"DELETE"*|*"/social/"*|*"/messages/"*|*"/recommend/"*|*"/feed/"*|*"/ws"*)
            needs_auth=true
            ;;
    esac
    
    if [ "$needs_auth" = true ]; then
        curl_cmd="$curl_cmd -H 'Authorization: Bearer mock_access_token_123'"
    fi
    
    curl_cmd="$curl_cmd $endpoint"
    
    # 执行请求
    local response=$(eval $curl_cmd)
    local status_code="${response: -3}"
    local body="${response%???}"
    
    # 检查状态码
    if [ "$status_code" = "$expected_status" ]; then
        echo -e "${GREEN}✓ PASS${NC} - Status: $status_code"
        echo -e "${YELLOW}Response:${NC} $body"
        PASSED_TESTS=$((PASSED_TESTS + 1))
    else
        echo -e "${RED}✗ FAIL${NC} - Expected: $expected_status, Got: $status_code"
        echo -e "${YELLOW}Response:${NC} $body"
        FAILED_TESTS=$((FAILED_TESTS + 1))
    fi
    
    echo ""
}

# 等待服务启动
wait_for_service() {
    echo -e "${BLUE}Waiting for service to start...${NC}"
    for i in {1..30}; do
        if curl -s "$BASE_URL/health" > /dev/null 2>&1; then
            echo -e "${GREEN}Service is ready!${NC}"
            return 0
        fi
        sleep 1
    done
    echo -e "${RED}Service failed to start${NC}"
    exit 1
}

# 主测试函数
main() {
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  迷你抖音后端 API 测试${NC}"
    echo -e "${BLUE}================================${NC}"
    echo ""
    
    # 等待服务启动
    wait_for_service
    
    echo -e "${BLUE}开始测试...${NC}"
    echo ""
    
    # 健康检查测试
    test_api "健康检查" "GET" "$BASE_URL/health" "" "200"
    test_api "就绪检查" "GET" "$BASE_URL/ready" "" "200"
    test_api "监控指标" "GET" "$BASE_URL/metrics" "" "200"
    
    # 用户相关测试
    test_api "用户注册" "POST" "$API_BASE/users/register" '{"username":"testuser","password":"password123","email":"test@example.com","nickname":"Test User"}' "200"
    test_api "用户登录" "POST" "$API_BASE/users/login" '{"username":"testuser","password":"password123"}' "200"
    test_api "获取用户资料" "GET" "$API_BASE/users/profile" "" "200"
    test_api "更新用户资料" "PUT" "$API_BASE/users/profile" '{"nickname":"Updated User","bio":"Updated bio"}' "200"
    
    # 视频相关测试
    test_api "获取视频列表" "GET" "$API_BASE/videos" "" "200"
    test_api "获取单个视频" "GET" "$API_BASE/videos/1" "" "200"
    test_api "上传视频" "POST" "$API_BASE/videos/upload" '{"title":"Test Video","description":"Test description"}' "200"
    test_api "更新视频" "PUT" "$API_BASE/videos/1" '{"title":"Updated Video","description":"Updated description"}' "200"
    test_api "删除视频" "DELETE" "$API_BASE/videos/1" "" "200"
    test_api "获取视频流" "GET" "$API_BASE/videos/1/stream" "" "200"
    
    # 社交相关测试
    test_api "关注用户" "POST" "$API_BASE/social/follow" '{"user_id":2}' "200"
    test_api "取消关注" "DELETE" "$API_BASE/social/follow/2" "" "200"
    test_api "获取关注列表" "GET" "$API_BASE/social/following" "" "200"
    test_api "获取粉丝列表" "GET" "$API_BASE/social/followers" "" "200"
    test_api "点赞视频" "POST" "$API_BASE/social/like" '{"video_id":123}' "200"
    test_api "取消点赞" "DELETE" "$API_BASE/social/like/123" "" "200"
    test_api "发表评论" "POST" "$API_BASE/social/comment" '{"video_id":123,"content":"Great video!"}' "200"
    test_api "获取评论" "GET" "$API_BASE/social/comments/123" "" "200"
    
    # 消息相关测试
    test_api "获取聊天记录" "GET" "$API_BASE/messages/chat/2" "" "200"
    test_api "发送消息" "POST" "$API_BASE/messages/send" '{"to_user_id":2,"content":"Hello!"}' "200"
    test_api "获取通知" "GET" "$API_BASE/messages/notifications" "" "200"
    
    # 推荐相关测试
    test_api "获取推荐视频" "GET" "$API_BASE/recommend/videos" "" "200"
    test_api "获取推荐用户" "GET" "$API_BASE/recommend/users" "" "200"
    test_api "获取热门视频" "GET" "$API_BASE/recommend/hot" "" "200"
    
    # 动态相关测试
    test_api "获取动态" "GET" "$API_BASE/feed" "" "200"
    test_api "获取关注动态" "GET" "$API_BASE/feed/following" "" "200"
    
    # WebSocket测试
    test_api "WebSocket端点" "GET" "$BASE_URL/ws" "" "200"
    
    # 错误测试
    test_api "未授权访问" "GET" "$API_BASE/users/profile" "" "401"
    test_api "无效端点" "GET" "$API_BASE/invalid" "" "404"
    
    # 输出测试结果
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}  测试结果汇总${NC}"
    echo -e "${BLUE}================================${NC}"
    echo -e "总测试数: ${YELLOW}$TOTAL_TESTS${NC}"
    echo -e "通过: ${GREEN}$PASSED_TESTS${NC}"
    echo -e "失败: ${RED}$FAILED_TESTS${NC}"
    
    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "${GREEN}所有测试通过！🎉${NC}"
        exit 0
    else
        echo -e "${RED}有 $FAILED_TESTS 个测试失败${NC}"
        exit 1
    fi
}

# 运行测试
main
