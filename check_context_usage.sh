#!/bin/bash

echo "=== Context.Background() 使用情况检查 ==="
echo ""

echo "1. 非测试文件中的context.Background()使用:"
echo "------------------------------------------------"
grep -r "context\.Background()" internal/ --include="*.go" | grep -v "_test.go" | grep -v "^[[:space:]]*//.*context\.Background" | nl

echo ""
echo "2. 统计信息:"
echo "------------------------------------------------"
TOTAL=$(grep -r "context\.Background()" internal/ --include="*.go" | grep -v "_test.go" | grep -v "^[[:space:]]*//.*context\.Background" | wc -l)
echo "总计非测试文件使用次数: $TOTAL"

echo ""
echo "3. 关键修复点验证:"
echo "------------------------------------------------"

# 检查multi_device_service.go
if grep -q "context.WithTimeout.*5\*time.Minute" internal/application/services/multi_device_service.go; then
    echo "✅ multi_device_service.go: 已添加超时控制"
else
    echo "❌ multi_device_service.go: 超时控制缺失"
fi

# 检查config_service.go
if grep -q "summaries := s.ListCapabilities(ctx, req.CustomerID)" internal/application/services/config_service.go; then
    echo "✅ config_service.go: 正确传递context"
else
    echo "❌ config_service.go: context传递错误"
fi

# 检查cache.go
if grep -q "context.WithoutCancel" internal/infrastructure/cache/cache.go; then
    echo "✅ cache.go: 使用WithoutCancel分离生命周期"
else
    echo "❌ cache.go: WithoutCancel使用缺失"
fi

# 检查vlm_plc_client.go
if grep -q "logCtx, cancel := context.WithTimeout.*3\*time.Second" internal/infrastructure/external/plc/vlm_plc_client.go; then
    echo "✅ vlm_plc_client.go: 日志记录添加超时"
else
    echo "❌ vlm_plc_client.go: 日志超时控制缺失"
fi

# 检查模拟器注释
if grep -q "注意: 模拟器是长期运行的服务" internal/infrastructure/simulator/plc_simulator.go; then
    echo "✅ simulator/*.go: 已添加文档注释"
else
    echo "❌ simulator/*.go: 文档注释缺失"
fi

echo ""
echo "4. 编译验证:"
echo "------------------------------------------------"
if go build ./... 2>&1 | grep -q "error"; then
    echo "❌ 编译失败"
else
    echo "✅ 编译成功"
fi

echo ""
echo "=== 检查完成 ==="
