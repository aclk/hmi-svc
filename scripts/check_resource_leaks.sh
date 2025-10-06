#!/bin/bash
# 资源泄漏检测工具
# 检测Go代码中潜在的资源泄漏问题

set -e

echo "=========================================="
echo "资源泄漏检测工具"
echo "=========================================="
echo ""

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 计数器
TOTAL_ISSUES=0

# 检查未defer的Close()调用
echo "1. 检查未defer的Close()调用..."
echo "----------------------------------------"

# 检查.Close()但不在defer中的情况
CLOSE_WITHOUT_DEFER=$(grep -rn "\.Close()" --include="*.go" . | grep -v "defer" | grep -v "//\|^\s*$" || true)

if [ -n "$CLOSE_WITHOUT_DEFER" ]; then
    echo -e "${YELLOW}警告: 发现可能未使用defer的Close()调用:${NC}"
    echo "$CLOSE_WITHOUT_DEFER"
    ISSUE_COUNT=$(echo "$CLOSE_WITHOUT_DEFER" | wc -l)
    TOTAL_ISSUES=$((TOTAL_ISSUES + ISSUE_COUNT))
    echo ""
else
    echo -e "${GREEN}✓ 未发现未defer的Close()调用${NC}"
    echo ""
fi

# 检查HTTP响应体未关闭
echo "2. 检查HTTP响应体未关闭..."
echo "----------------------------------------"

# 查找HTTP客户端调用
HTTP_CALLS=$(grep -rn "http\.\(Get\|Post\|Do\)(" --include="*.go" . || true)

if [ -n "$HTTP_CALLS" ]; then
    echo "发现HTTP调用,检查是否有defer resp.Body.Close()..."

    while IFS= read -r line; do
        FILE=$(echo "$line" | cut -d: -f1)
        LINE_NUM=$(echo "$line" | cut -d: -f2)

        # 检查接下来的10行是否有defer resp.Body.Close()
        if ! sed -n "${LINE_NUM},$((LINE_NUM + 10))p" "$FILE" | grep -q "defer.*Body\.Close()"; then
            echo -e "${RED}✗ 可能的资源泄漏: $FILE:$LINE_NUM${NC}"
            TOTAL_ISSUES=$((TOTAL_ISSUES + 1))
        fi
    done <<< "$HTTP_CALLS"
    echo ""
else
    echo -e "${GREEN}✓ 未发现HTTP调用${NC}"
    echo ""
fi

# 检查未defer的cancel()调用
echo "3. 检查Context未defer cancel()..."
echo "----------------------------------------"

# 查找WithCancel, WithTimeout, WithDeadline调用
CONTEXT_CALLS=$(grep -rn "context\.With\(Cancel\|Timeout\|Deadline\)" --include="*.go" . || true)

if [ -n "$CONTEXT_CALLS" ]; then
    echo "发现Context创建,检查是否有defer cancel()..."

    while IFS= read -r line; do
        FILE=$(echo "$line" | cut -d: -f1)
        LINE_NUM=$(echo "$line" | cut -d: -f2)

        # 检查接下来的5行是否有defer cancel()
        if ! sed -n "${LINE_NUM},$((LINE_NUM + 5))p" "$FILE" | grep -q "defer.*cancel()"; then
            echo -e "${YELLOW}警告: 可能未defer cancel(): $FILE:$LINE_NUM${NC}"
            TOTAL_ISSUES=$((TOTAL_ISSUES + 1))
        fi
    done <<< "$CONTEXT_CALLS"
    echo ""
else
    echo -e "${GREEN}✓ 未发现Context创建${NC}"
    echo ""
fi

# 检查未defer的Ticker.Stop()
echo "4. 检查Ticker未defer Stop()..."
echo "----------------------------------------"

# 查找time.NewTicker调用
TICKER_CALLS=$(grep -rn "time\.NewTicker" --include="*.go" . || true)

if [ -n "$TICKER_CALLS" ]; then
    echo "发现Ticker创建,检查是否有defer ticker.Stop()..."

    while IFS= read -r line; do
        FILE=$(echo "$line" | cut -d: -f1)
        LINE_NUM=$(echo "$line" | cut -d: -f2)

        # 检查接下来的5行是否有defer ticker.Stop()
        if ! sed -n "${LINE_NUM},$((LINE_NUM + 5))p" "$FILE" | grep -q "defer.*\.Stop()"; then
            echo -e "${YELLOW}警告: 可能未defer ticker.Stop(): $FILE:$LINE_NUM${NC}"
            TOTAL_ISSUES=$((TOTAL_ISSUES + 1))
        fi
    done <<< "$TICKER_CALLS"
    echo ""
else
    echo -e "${GREEN}✓ 未发现Ticker创建${NC}"
    echo ""
fi

# 检查SQL rows未关闭
echo "5. 检查SQL rows未关闭..."
echo "----------------------------------------"

# 查找db.Query调用
QUERY_CALLS=$(grep -rn "\.Query\(" --include="*.go" . || true)

if [ -n "$QUERY_CALLS" ]; then
    echo "发现Query调用,检查是否有defer rows.Close()..."

    while IFS= read -r line; do
        FILE=$(echo "$line" | cut -d: -f1)
        LINE_NUM=$(echo "$line" | cut -d: -f2)

        # 检查接下来的10行是否有defer rows.Close()
        if ! sed -n "${LINE_NUM},$((LINE_NUM + 10))p" "$FILE" | grep -q "defer.*rows\.Close()"; then
            echo -e "${YELLOW}警告: 可能未defer rows.Close(): $FILE:$LINE_NUM${NC}"
            TOTAL_ISSUES=$((TOTAL_ISSUES + 1))
        fi
    done <<< "$QUERY_CALLS"
    echo ""
else
    echo -e "${GREEN}✓ 未发现Query调用${NC}"
    echo ""
fi

# 检查文件操作未关闭
echo "6. 检查文件操作未关闭..."
echo "----------------------------------------"

# 查找os.Open, os.Create等调用
FILE_CALLS=$(grep -rn "os\.\(Open\|Create\|OpenFile\)" --include="*.go" . || true)

if [ -n "$FILE_CALLS" ]; then
    echo "发现文件操作,检查是否有defer file.Close()..."

    while IFS= read -r line; do
        FILE=$(echo "$line" | cut -d: -f1)
        LINE_NUM=$(echo "$line" | cut -d: -f2)

        # 检查接下来的10行是否有defer file.Close()
        if ! sed -n "${LINE_NUM},$((LINE_NUM + 10))p" "$FILE" | grep -q "defer.*Close()"; then
            echo -e "${YELLOW}警告: 可能未defer file.Close(): $FILE:$LINE_NUM${NC}"
            TOTAL_ISSUES=$((TOTAL_ISSUES + 1))
        fi
    done <<< "$FILE_CALLS"
    echo ""
else
    echo -e "${GREEN}✓ 未发现文件操作${NC}"
    echo ""
fi

# 总结
echo "=========================================="
echo "检测总结"
echo "=========================================="

if [ $TOTAL_ISSUES -eq 0 ]; then
    echo -e "${GREEN}✓ 未发现资源泄漏问题!${NC}"
    exit 0
else
    echo -e "${RED}✗ 发现 $TOTAL_ISSUES 个潜在的资源泄漏问题${NC}"
    echo ""
    echo "建议:"
    echo "  1. 审查上述警告,确认是否真的存在资源泄漏"
    echo "  2. 在获取资源后立即使用defer关闭资源"
    echo "  3. 使用命名返回值处理defer中的错误"
    echo "  4. 运行 golangci-lint 进行更详细的静态分析"
    exit 1
fi
