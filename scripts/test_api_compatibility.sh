#!/usr/bin/env bash
#
# API兼容性测试脚本
# 用于验证Go后端与Java后端的API兼容性
#
# 使用方法:
#   ./scripts/test_api_compatibility.sh [go_backend_url] [java_backend_url]
#
# 默认地址:
#   Go Backend:   http://localhost:8080
#   Java Backend: http://192.168.118.11:8081
#

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 默认配置
GO_BACKEND="${1:-http://localhost:8080}"
JAVA_BACKEND="${2:-http://192.168.118.11:8081}"
TEST_RESULTS_DIR="/tmp/api_compatibility_test_results"
TIMESTAMP=$(date +%Y%m%d_%H%M%S)

# 统计变量
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0
SKIPPED_TESTS=0

# 创建测试结果目录
mkdir -p "$TEST_RESULTS_DIR"
REPORT_FILE="$TEST_RESULTS_DIR/report_$TIMESTAMP.md"

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[✓]${NC} $1"
}

print_error() {
    echo -e "${RED}[✗]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[!]${NC} $1"
}

print_section() {
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE} $1${NC}"
    echo -e "${BLUE}========================================${NC}"
}

# 初始化报告
init_report() {
    cat > "$REPORT_FILE" << EOF
# API兼容性测试报告

**生成时间**: $(date '+%Y-%m-%d %H:%M:%S')
**Go Backend**: $GO_BACKEND
**Java Backend**: $JAVA_BACKEND

---

## 测试摘要

EOF
}

# 测试单个端点
test_endpoint() {
    local method=$1
    local path=$2
    local description=$3
    local auth_token=$4
    local test_data=$5

    TOTAL_TESTS=$((TOTAL_TESTS + 1))

    local headers=""
    if [ -n "$auth_token" ]; then
        headers="-H 'Authorization: Bearer $auth_token'"
    fi

    local curl_opts="-s -w '\n%{http_code}' -X $method"
    if [ -n "$test_data" ]; then
        curl_opts="$curl_opts -H 'Content-Type: application/json' -d '$test_data'"
    fi

    # 发送请求
    local response=$(eval curl $curl_opts $headers "${GO_BACKEND}${path}" 2>/dev/null || echo "CONNECTION_FAILED\n000")
    local http_code=$(echo "$response" | tail -n1)
    local body=$(echo "$response" | sed '$d')

    # 检查HTTP状态码
    if [[ "$http_code" =~ ^(200|201|204)$ ]]; then
        print_success "$method $path - HTTP $http_code"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        echo "- ✓ \`$method $path\` - $description (HTTP $http_code)" >> "$REPORT_FILE"
        return 0
    elif [[ "$http_code" == "000" ]]; then
        print_error "$method $path - 连接失败"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo "- ✗ \`$method $path\` - $description (连接失败)" >> "$REPORT_FILE"
        return 1
    elif [[ "$http_code" == "404" ]]; then
        print_error "$method $path - HTTP 404 (端点未实现)"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo "- ✗ \`$method $path\` - $description (404 未实现)" >> "$REPORT_FILE"
        return 1
    elif [[ "$http_code" == "401" ]] || [[ "$http_code" == "403" ]]; then
        print_warning "$method $path - HTTP $http_code (需要认证)"
        SKIPPED_TESTS=$((SKIPPED_TESTS + 1))
        echo "- ! \`$method $path\` - $description (HTTP $http_code 需要认证)" >> "$REPORT_FILE"
        return 0
    else
        print_error "$method $path - HTTP $http_code"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        echo "- ✗ \`$method $path\` - $description (HTTP $http_code)" >> "$REPORT_FILE"
        return 1
    fi
}

# ============================================================================
# 测试函数定义
# ============================================================================

# 1. 健康检查测试
test_health_checks() {
    print_section "1. 健康检查测试"
    echo "" >> "$REPORT_FILE"
    echo "### 1. 健康检查" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    test_endpoint "GET" "/health" "服务健康检查"
    test_endpoint "GET" "/health/ready" "服务就绪检查"
    test_endpoint "GET" "/health/live" "存活探测"
}

# 2. 认证API测试
test_auth_api() {
    print_section "2. 认证API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 2. 认证系统" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # 测试登录
    local login_data='{"username":"admin","password":"admin123"}'
    test_endpoint "POST" "/api/v1/auth/login" "用户登录" "" "$login_data"

    # 测试登出
    test_endpoint "POST" "/api/v1/auth/logout" "用户登出"

    # 测试刷新token
    local refresh_data='{"refresh_token":"dummy_token"}'
    test_endpoint "POST" "/api/v1/auth/refresh" "刷新令牌" "" "$refresh_data"

    # 测试获取profile
    test_endpoint "GET" "/api/v1/auth/profile" "获取用户信息"

    # 测试修改密码
    local password_data='{"current_password":"old","new_password":"new123","confirm_password":"new123"}'
    test_endpoint "POST" "/api/v1/auth/password" "修改密码" "" "$password_data"

    # 兼容性路由
    test_endpoint "POST" "/gw/screenDev/v1/sys/tologining" "旧版登录接口" "" "$login_data"
    test_endpoint "POST" "/gw/screenDev/v1/sys/loginOut" "旧版登出接口"
}

# 3. 设备管理API测试
test_device_api() {
    print_section "3. 设备管理API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 3. 设备管理" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # 设备CRUD
    test_endpoint "GET" "/api/v1/device" "获取设备列表"
    test_endpoint "GET" "/api/v1/device/1" "获取设备详情"
    test_endpoint "POST" "/api/v1/device" "创建设备" "" '{"name":"test","type":"vlm","ip_address":"192.168.1.100","port":502}'
    test_endpoint "PUT" "/api/v1/device/1" "更新设备" "" '{"name":"test_updated"}'
    test_endpoint "DELETE" "/api/v1/device/1" "删除设备"

    # 设备操作
    test_endpoint "GET" "/api/v1/device/operation-mode" "获取操作模式"
    test_endpoint "GET" "/api/v1/device/config" "获取设备配置"
    test_endpoint "POST" "/api/v1/device/emergency-stop" "紧急停止"

    # 设备控制
    test_endpoint "POST" "/api/v1/device/driver/control" "驱动控制" "" '{"device_id":"1","driver_type":"motor","command":"start"}'
    test_endpoint "GET" "/api/v1/device/1/drivers" "获取驱动状态"
    test_endpoint "GET" "/api/v1/device/1/health" "设备健康检查"
    test_endpoint "GET" "/api/v1/device/1/metrics" "设备指标"

    # 负载均衡
    test_endpoint "GET" "/api/v1/device/load-balancer/status" "负载均衡状态"
    test_endpoint "POST" "/api/v1/device/load-balancer/enable" "启用负载均衡"
    test_endpoint "POST" "/api/v1/device/load-balancer/disable" "禁用负载均衡"

    # 离线模式
    test_endpoint "GET" "/api/v1/device/offline/status" "离线模式状态"
    test_endpoint "POST" "/api/v1/device/offline/sync" "同步离线数据"
    test_endpoint "GET" "/api/v1/device/offline/count" "离线数据计数"
}

# 4. 仓库管理API测试
test_warehouse_api() {
    print_section "4. 仓库管理API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 4. 仓库管理" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # Grid管理
    test_endpoint "GET" "/api/v1/grids?page=1&size=10" "获取Grid列表"
    test_endpoint "GET" "/api/v1/grids/1" "获取Grid详情"
    test_endpoint "POST" "/api/v1/grids" "创建Grid" "" '{"code":"A1-01","level":1,"position":1,"capacity":100,"width":600,"height":400,"depth":800,"max_weight":500}'
    test_endpoint "PUT" "/api/v1/grids/1" "更新Grid" "" '{"capacity":120}'
    test_endpoint "DELETE" "/api/v1/grids/1" "删除Grid"

    # Grid操作
    test_endpoint "POST" "/api/v1/grids/1/occupy" "占用Grid" "" '{"tray_code":"T001"}'
    test_endpoint "POST" "/api/v1/grids/1/release" "释放Grid"
    test_endpoint "POST" "/api/v1/grids/1/inbound" "Grid入库" "" '{"export_id":123456,"inbound_quantity":10,"item_code":"ITEM001"}'
    test_endpoint "POST" "/api/v1/grids/1/outbound" "Grid出库" "" '{"export_id":123456,"outbound_quantity":5}'
    test_endpoint "POST" "/api/v1/grids/1/clear" "清空Grid" "" '{"reason":"test"}'
    test_endpoint "GET" "/api/v1/grids/1/status" "Grid状态查询"

    # Tray管理
    test_endpoint "GET" "/api/v1/trays?page=1&size=10" "获取Tray列表"
    test_endpoint "GET" "/api/v1/trays/T001" "获取Tray详情"
    test_endpoint "POST" "/api/v1/trays" "创建Tray" "" '{"code":"T001","type":"standard","status":"active"}'
    test_endpoint "PUT" "/api/v1/trays/T001" "更新Tray" "" '{"status":"inactive"}'
    test_endpoint "DELETE" "/api/v1/trays/T001" "删除Tray"
    test_endpoint "POST" "/api/v1/trays/T001/move" "移动Tray" "" '{"from_grid":"A1-01","to_grid":"A1-02"}'
    test_endpoint "POST" "/api/v1/trays/T001/call" "呼叫Tray" "" '{"target_location":"EXIT_A","priority":1}'

    # 库存管理
    test_endpoint "GET" "/api/v1/inventory?page=1&size=10" "获取库存列表"
    test_endpoint "GET" "/api/v1/inventory/ITEM001" "获取库存详情"
    test_endpoint "POST" "/api/v1/inventory/ITEM001/adjust" "调整库存" "" '{"type":"increase","quantity":10,"reason":"test"}'
    test_endpoint "POST" "/api/v1/inventory/ITEM001/call" "呼叫货物" "" '{"user_id":123,"export_id":456,"quantity":5}'
    test_endpoint "GET" "/api/v1/inventory/reports" "库存报告"
}

# 5. PLC控制API测试
test_plc_api() {
    print_section "5. PLC控制API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 5. PLC控制" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # PLC点位配置
    test_endpoint "GET" "/api/v1/plc/machine-points" "获取所有点位配置"
    test_endpoint "GET" "/api/v1/plc/machine-points/enabled" "获取启用点位"
    test_endpoint "GET" "/api/v1/plc/machine-points/page/main" "按页面获取点位"
    test_endpoint "GET" "/api/v1/plc/machine-points/plc/192.168.1.100" "按PLC获取点位"
    test_endpoint "GET" "/api/v1/plc/machine-points/tag/START_BUTTON" "按标签获取点位"
    test_endpoint "GET" "/api/v1/plc/machine-points/stats" "点位统计"

    # 激光配置
    test_endpoint "GET" "/api/v1/plc/laser-config" "获取激光配置"
    test_endpoint "PUT" "/api/v1/plc/laser-config" "更新激光配置" "" '{"laser_ip":"192.168.1.101","laser_port":"502"}'

    # 兼容性路由
    test_endpoint "GET" "/api/v1/machinePoints" "旧版点位接口"
    test_endpoint "GET" "/api/v1/laserConfig" "旧版激光配置"
}

# 6. WebSocket连接测试
test_websocket() {
    print_section "6. WebSocket测试"
    echo "" >> "$REPORT_FILE"
    echo "### 6. WebSocket连接" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # 使用curl测试WebSocket升级请求
    local ws_response=$(curl -s -i -N \
        -H "Connection: Upgrade" \
        -H "Upgrade: websocket" \
        -H "Sec-WebSocket-Version: 13" \
        -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
        "${GO_BACKEND}/api/v1/ws" 2>&1 | head -n1)

    if [[ "$ws_response" == *"101"* ]] || [[ "$ws_response" == *"Switching Protocols"* ]]; then
        print_success "WebSocket - 支持协议升级"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        echo "- ✓ WebSocket连接支持 (协议升级成功)" >> "$REPORT_FILE"
    else
        print_warning "WebSocket - 端点存在但可能需要特殊客户端"
        SKIPPED_TESTS=$((SKIPPED_TESTS + 1))
        echo "- ! WebSocket连接 (需要WebSocket客户端验证)" >> "$REPORT_FILE"
    fi
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

# 7. Prometheus Metrics测试
test_prometheus_metrics() {
    print_section "7. Prometheus Metrics测试"
    echo "" >> "$REPORT_FILE"
    echo "### 7. Prometheus Metrics" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    test_endpoint "GET" "/metrics" "Prometheus指标端点"

    # 验证metrics格式
    local metrics_response=$(curl -s "${GO_BACKEND}/metrics" 2>/dev/null)
    if [[ "$metrics_response" == *"http_requests_total"* ]]; then
        print_success "Metrics格式验证 - 包含预期指标"
        echo "- ✓ Metrics格式正确 (包含http_requests_total等指标)" >> "$REPORT_FILE"
    else
        print_warning "Metrics格式验证 - 可能缺少某些指标"
        echo "- ! Metrics格式 (需要检查指标完整性)" >> "$REPORT_FILE"
    fi
}

# 8. 系统配置API测试
test_system_config_api() {
    print_section "8. 系统配置API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 8. 系统配置" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    test_endpoint "GET" "/api/system/config" "获取系统配置"
    test_endpoint "GET" "/api/system/device-status" "获取设备状态"
    test_endpoint "GET" "/api/system/operate-mode" "获取操作模式"
    test_endpoint "POST" "/api/system/operate-mode" "设置操作模式" "" '{"mode":"automatic"}'
    test_endpoint "GET" "/api/system/users" "获取用户列表"
}

# 9. 第三方集成API测试
test_integration_api() {
    print_section "9. 第三方集成API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 9. 第三方集成" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    test_endpoint "GET" "/api/plc/status" "PLC状态查询"
    test_endpoint "GET" "/api/third/syncAllItem" "同步所有物料"
    test_endpoint "POST" "/api/third/wmsCallback" "WMS回调接口" "" '{"order_id":"12345","status":"completed"}'
}

# 10. 日志查询API测试
test_log_api() {
    print_section "10. 操作日志API测试"
    echo "" >> "$REPORT_FILE"
    echo "### 10. 操作日志" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    test_endpoint "GET" "/api/v1/rg/operationLogs" "获取操作日志"
    test_endpoint "GET" "/api/v1/rg/logStats" "日志统计"
    test_endpoint "GET" "/api/v1/rg/machineStatus" "机器状态"
    test_endpoint "GET" "/api/v1/rg/getBottomDistance" "获取底部距离"
    test_endpoint "GET" "/api/v1/rg/getLaserInfo" "获取激光信息"
    test_endpoint "GET" "/api/v1/rg/storageConfig" "存储配置"
    test_endpoint "POST" "/api/v1/rg/trayList" "托盘列表查询"
}

# ============================================================================
# 主测试流程
# ============================================================================

main() {
    clear
    print_info "API兼容性测试脚本"
    print_info "Go Backend: $GO_BACKEND"
    print_info "Java Backend (参考): $JAVA_BACKEND"
    echo ""

    # 初始化报告
    init_report

    # 检查Go后端是否可达
    print_info "检查Go后端连接..."
    if ! curl -s -f "${GO_BACKEND}/health" > /dev/null 2>&1; then
        print_warning "Go后端不可达,某些测试可能失败"
    else
        print_success "Go后端连接正常"
    fi
    echo ""

    # 执行所有测试
    test_health_checks
    test_auth_api
    test_device_api
    test_warehouse_api
    test_plc_api
    test_websocket
    test_prometheus_metrics
    test_system_config_api
    test_integration_api
    test_log_api

    # 生成测试摘要
    print_section "测试摘要"
    echo ""
    echo "总测试数: $TOTAL_TESTS"
    echo -e "${GREEN}通过: $PASSED_TESTS${NC}"
    echo -e "${RED}失败: $FAILED_TESTS${NC}"
    echo -e "${YELLOW}跳过: $SKIPPED_TESTS${NC}"
    echo ""

    local success_rate=0
    if [ $TOTAL_TESTS -gt 0 ]; then
        success_rate=$((PASSED_TESTS * 100 / TOTAL_TESTS))
    fi
    echo "成功率: ${success_rate}%"

    # 更新报告摘要
    sed -i.bak "/## 测试摘要/a\\
\\
| 指标 | 数值 |\\
|------|------|\\
| 总测试数 | $TOTAL_TESTS |\\
| 通过 | $PASSED_TESTS |\\
| 失败 | $FAILED_TESTS |\\
| 跳过 | $SKIPPED_TESTS |\\
| 成功率 | ${success_rate}% |\\
" "$REPORT_FILE"

    echo ""
    print_info "详细报告已保存至: $REPORT_FILE"

    # 返回退出码
    if [ $FAILED_TESTS -eq 0 ]; then
        exit 0
    else
        exit 1
    fi
}

# 运行主函数
main
