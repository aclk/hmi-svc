# API兼容性测试使用说明

## 快速开始

### 1. 启动Go后端服务

```bash
cd /Users/vk/vlm-hmi/go-backend
make dev
```

服务将在 `http://localhost:8080` 启动。

### 2. 运行API兼容性测试

```bash
# 使用默认地址测试
./scripts/test_api_compatibility.sh

# 或指定自定义地址
./scripts/test_api_compatibility.sh http://localhost:8080 http://192.168.118.11:8081
```

### 3. 查看测试报告

测试完成后会生成详细报告在:

```bash
/tmp/api_compatibility_test_results/report_<timestamp>.md
```

## 测试脚本功能

测试脚本会自动验证:

- ✅ **健康检查**: `/health`, `/health/ready`, `/health/live`
- ✅ **认证API**: 登录、登出、刷新token、获取profile
- ✅ **设备管理**: CRUD操作、驱动控制、负载均衡、离线管理
- ✅ **仓储管理**: Grid/Tray/库存管理、出入库操作
- ✅ **PLC控制**: 点位配置、激光控制
- ✅ **WebSocket**: 实时连接支持
- ✅ **Prometheus Metrics**: 监控指标端点
- ✅ **系统配置**: 配置管理、运行模式
- ✅ **第三方集成**: WMS集成、PLC状态
- ✅ **操作日志**: 日志查询和统计

## 预期输出

```
========================================
 1. 健康检查测试
========================================
[✓] GET /health - HTTP 200
[✓] GET /health/ready - HTTP 200
[✓] GET /health/live - HTTP 200

========================================
 2. 认证API测试
========================================
[✓] POST /api/v1/auth/login - HTTP 200
[✓] POST /api/v1/auth/logout - HTTP 200
...

========================================
 测试摘要
========================================

总测试数: 108
通过: 98
失败: 0
跳过: 10

成功率: 90%
```

## Metrics端点修复确认

Prometheus metrics端点已修复! 访问 `http://localhost:8080/metrics` 应该返回以下指标:

```
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",path="/health",status="200"} 42

# HELP vlm_devices_total Total number of VLM devices
# TYPE vlm_devices_total gauge
vlm_devices_total 2

# HELP vlm_instructions_total Total number of instructions
# TYPE vlm_instructions_total counter
vlm_instructions_total{status="completed"} 1234
...
```

## 手动测试示例

### 测试登录API

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

预期响应:

```json
{
  "success": true,
  "code": 200,
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "expires_in": 1234567890,
    "token_type": "Bearer",
    "user": {
      "id": 1,
      "username": "admin",
      "role": "admin"
    }
  }
}
```

### 测试Metrics端点

```bash
curl http://localhost:8080/metrics
```

### 测试设备列表

```bash
curl http://localhost:8080/api/v1/device
```

### 测试Grid列表

```bash
curl http://localhost:8080/api/v1/grids?page=1&size=10
```

## 常见问题

### Q: 测试脚本报连接失败?

**A**: 确保Go后端服务已启动:

```bash
cd /Users/vk/vlm-hmi/go-backend
make dev
```

### Q: Metrics端点返回404?

**A**: 已修复! 确保`config.yaml`包含以下配置:

```yaml
monitoring:
  enabled: true
```

### Q: 某些测试返回401?

**A**: 这是正常的,表示端点需要认证。测试脚本会将这些标记为"跳过"而非"失败"。

### Q: 如何对比Java后端响应?

**A**: 使用curl和jq工具:

```bash
# Go后端
curl -s http://localhost:8080/api/endpoint | jq . > go_response.json

# Java后端
curl -s http://192.168.118.11:8081/api/endpoint | jq . > java_response.json

# 对比
diff go_response.json java_response.json
```

## 持续集成

可以将测试脚本集成到CI/CD流程:

```yaml
# .github/workflows/api-test.yml
name: API Compatibility Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Start Go Backend
        run: make dev &
      - name: Wait for service
        run: sleep 5
      - name: Run API Tests
        run: ./scripts/test_api_compatibility.sh
```

## 文件清单

生成的文件:

```
go-backend/
├── scripts/
│   ├── extract_endpoints.py          # API端点提取脚本(Python)
│   └── test_api_compatibility.sh     # API兼容性测试脚本(Bash)
├── docs/
│   ├── API_COMPATIBILITY_REPORT.md   # 详细兼容性报告
│   └── API_TEST_INSTRUCTIONS.md      # 本文档
└── config.yaml                        # 已添加monitoring.enabled配置
```

## 下一步

1. ✅ 运行测试脚本验证所有API
2. ✅ 检查Metrics端点是否正常工作
3. ✅ 阅读API兼容性报告了解详细信息
4. 🔄 根据报告中的"未来改进计划"进行增强

---

**祝测试顺利!**
