#!/usr/bin/env python3
"""
API端点提取脚本
从Go handler文件中提取所有注册的路由端点
"""

import os
import re
from pathlib import Path
from collections import defaultdict

HANDLERS_DIR = Path("/Users/vk/vlm-hmi/go-backend/internal/infrastructure/http/handlers")
OUTPUT_JSON = Path("/tmp/api_endpoints.json")

# 路由模式匹配
ROUTE_PATTERN = re.compile(r'(group|rg|auth|legacy|device|grids|trays|inventory|apiLegacy|v1|v2)\.(GET|POST|PUT|DELETE|PATCH)\("([^"]+)"')

def extract_endpoints():
    """提取所有API端点"""
    endpoints_by_handler = defaultdict(lambda: defaultdict(list))

    for handler_file in HANDLERS_DIR.glob("*.go"):
        handler_name = handler_file.stem

        with open(handler_file, 'r', encoding='utf-8') as f:
            content = f.read()

            # 查找所有路由注册
            for match in ROUTE_PATTERN.finditer(content):
                group = match.group(1)
                method = match.group(2)
                path = match.group(3)

                # 构建完整路径
                if group in ['legacy', 'apiLegacy']:
                    full_path = path
                elif group in ['v1', 'v2']:
                    full_path = f"/api/{group}{path}"
                elif group == 'group':
                    # 通用路由组,需要从上下文推断
                    full_path = f"/api/v1{path}"
                else:
                    full_path = f"/{group}{path}"

                endpoints_by_handler[handler_name][method].append(full_path)

    return endpoints_by_handler

def print_endpoints(endpoints):
    """打印端点清单"""
    print("=" * 80)
    print("Go Backend API Endpoints Inventory")
    print("=" * 80)
    print()

    total_count = 0
    for handler, methods in sorted(endpoints.items()):
        print(f"### {handler}")
        for method, paths in sorted(methods.items()):
            for path in sorted(paths):
                print(f"  {method:7s} {path}")
                total_count += 1
        print()

    print(f"Total endpoints: {total_count}")
    print("=" * 80)

if __name__ == "__main__":
    endpoints = extract_endpoints()
    print_endpoints(endpoints)
