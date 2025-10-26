#!/bin/bash
# API端点提取脚本
# 从Go handler文件中提取所有注册的路由端点

set -euo pipefail

HANDLERS_DIR="/Users/vk/vlm-hmi/go-backend/internal/infrastructure/http/handlers"
OUTPUT_FILE="/tmp/api_endpoints_raw.txt"

echo "=== Go Backend API Endpoints Extraction ===" > "$OUTPUT_FILE"
echo "Generated at: $(date)" >> "$OUTPUT_FILE"
echo "" >> "$OUTPUT_FILE"

# 提取RegisterRoutes函数中的路由注册
for handler_file in "$HANDLERS_DIR"/*.go; do
    handler_name=$(basename "$handler_file" .go)

    echo "### Handler: $handler_name" >> "$OUTPUT_FILE"

    # 提取GET/POST/PUT/DELETE/PATCH路由
    grep -E '(GET|POST|PUT|DELETE|PATCH)\("' "$handler_file" | \
        sed 's/^[[:space:]]*//' | \
        sed 's/,.*$//' >> "$OUTPUT_FILE" || true

    echo "" >> "$OUTPUT_FILE"
done

cat "$OUTPUT_FILE"
