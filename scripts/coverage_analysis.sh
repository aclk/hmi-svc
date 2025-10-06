#!/bin/bash

# 测试覆盖率分析脚本
# 用于快速识别需要优化的方法

set -e

echo "🔍 开始测试覆盖率分析..."
echo ""

# 生成覆盖率报告
echo "📊 生成覆盖率数据..."
go test -coverprofile=coverage.out ./... > /dev/null 2>&1

# 总览
total=$(go tool cover -func=coverage.out | grep total | awk '{print $3}')
echo "✅ 总覆盖率: $total"
echo ""

# 统计数据
total_funcs=$(go tool cover -func=coverage.out | grep -v "total:" | wc -l)
zero_funcs=$(go tool cover -func=coverage.out | grep "0.0%" | wc -l)
hundred_funcs=$(go tool cover -func=coverage.out | grep "100.0%" | wc -l)
ninety_plus=$(go tool cover -func=coverage.out | awk '$NF ~ /^9[0-9]\.[0-9]%$/' | wc -l)
eighty_plus=$(go tool cover -func=coverage.out | awk '$NF ~ /^8[0-9]\.[0-9]%$/' | wc -l)
sixty_plus=$(go tool cover -func=coverage.out | awk '$NF ~ /^[67][0-9]\.[0-9]%$/' | wc -l)

echo "📈 方法分布统计:"
echo "  总方法数: $total_funcs"
echo "  100%覆盖: $hundred_funcs ($(echo "scale=1; $hundred_funcs*100/$total_funcs" | bc)%)"
echo "  90-99%: $ninety_plus ($(echo "scale=1; $ninety_plus*100/$total_funcs" | bc)%)"
echo "  80-89%: $eighty_plus ($(echo "scale=1; $eighty_plus*100/$total_funcs" | bc)%)"
echo "  60-79%: $sixty_plus ($(echo "scale=1; $sixty_plus*100/$total_funcs" | bc)%)"
echo "  0%覆盖: $zero_funcs ($(echo "scale=1; $zero_funcs*100/$total_funcs" | bc)%)"
echo ""

# 需要快速优化的方法（80-99%）
echo "🎯 阶段5优先优化（80-99%方法，快速ROI）:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
go tool cover -func=coverage.out | grep -v "0.0%" | grep -v "100.0%" | awk '$NF ~ /^[89][0-9]\.[0-9]%$/' | sort -t: -k3 -rn | head -20
echo ""

# 需要系统优化的方法（60-79%）
echo "🔧 阶段5系统优化（60-79%方法）:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
go tool cover -func=coverage.out | awk '$NF ~ /^[67][0-9]\.[0-9]%$/' | sort -t: -k3 -rn | head -20
echo ""

# 0%方法Top文件
echo "⚫ 阶段6-7关键服务（0%方法Top 10文件）:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
go tool cover -func=coverage.out | grep "0.0%" | awk -F: '{print $1}' | sort | uniq -c | sort -rn | head -10 | while read count file; do
    printf "  %4d个方法 - %s\n" $count "$file"
done
echo ""

# 生成优化清单文件
echo "📝 生成优化清单文件..."
go tool cover -func=coverage.out | grep -v "0.0%" | grep -v "100.0%" | sort -t: -k3 -rn > coverage_to_optimize.txt
echo "  已保存到: coverage_to_optimize.txt"
echo ""

# MultiDeviceService详细分析
echo "🔌 MultiDeviceService详细分析（阶段6核心）:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
multi_device_count=$(go tool cover -func=coverage.out | grep "multi_device_service.go" | grep "0.0%" | wc -l)
echo "  未覆盖方法: $multi_device_count 个"
go tool cover -func=coverage.out | grep "multi_device_service.go" | grep "0.0%" | head -10
echo ""

# GormTrayStore详细分析
echo "💾 GormTrayStore详细分析（阶段6核心）:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
gorm_store_count=$(go tool cover -func=coverage.out | grep "tray_store.go" | grep "GormTrayStore" | grep "0.0%" | wc -l)
echo "  未覆盖方法: $gorm_store_count 个"
go tool cover -func=coverage.out | grep "tray_store.go" | grep "GormTrayStore" | grep "0.0%" | head -10
echo ""

# 下一步建议
echo "🚀 立即行动建议:"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "  1️⃣  阶段5（1-2天）: 优化80-99%和60-79%方法 → 目标72%"
echo "  2️⃣  阶段6（3-4天）: MultiDeviceService + GormTrayStore → 目标82%"
echo "  3️⃣  阶段7（3-4天）: Domain层核心服务 → 目标90%"
echo "  4️⃣  阶段8（3-4天）: Infrastructure层与Entity → 目标96%"
echo "  5️⃣  阶段9（2-3天）: 最后冲刺 → 目标99.5%"
echo ""
echo "📚 详细方案: docs/test-coverage-reports/optimization-strategy-99.5.md"
echo ""
echo "✨ 开始第一个测试:"
echo "  cd internal/application/services"
echo "  # 编辑 authentication_service_test.go"
echo "  # 添加 TestAuthenticationService_ChangePassword_InvalidOldPassword"
echo ""
