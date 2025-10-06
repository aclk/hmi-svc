# Monitoring Quick Start Guide

快速开始使用Prometheus和Grafana监控VLM HMI Go Backend。

## 5分钟快速启动

### 第一步: 启用监控

编辑 `config.yaml`:

```yaml
monitoring:
  enabled: true
  metrics_path: /metrics
```

### 第二步: 启动应用

```bash
make dev
```

### 第三步: 验证Metrics端点

```bash
curl http://localhost:8080/metrics
```

应该看到类似以下输出:

```
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",path="/api/devices",status="200"} 42

# HELP vlm_devices_online Number of online VLM devices
# TYPE vlm_devices_online gauge
vlm_devices_online 8

...
```

### 第四步: 启动Prometheus和Grafana

```bash
docker-compose -f docker-compose.monitoring.yml up -d
```

### 第五步: 访问Dashboard

1. **Prometheus**: http://localhost:9090
   - 执行查询: `rate(http_requests_total[5m])`

2. **Grafana**: http://localhost:3000
   - 用户名: `admin`
   - 密码: `admin`
   - Dashboard已自动导入

## 快速查询示例

在Prometheus UI中尝试这些查询:

```promql
# HTTP请求速率
rate(http_requests_total[5m])

# p95请求延迟
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))

# 设备在线率
vlm_devices_online / vlm_devices_total

# 指令处理速率
rate(vlm_instructions_total[5m])

# 缓存命中率
rate(vlm_cache_hits_total[5m]) /
  (rate(vlm_cache_hits_total[5m]) + rate(vlm_cache_misses_total[5m]))
```

## 常用命令

```bash
# 启动监控栈
docker-compose -f docker-compose.monitoring.yml up -d

# 查看日志
docker-compose -f docker-compose.monitoring.yml logs -f

# 停止监控栈
docker-compose -f docker-compose.monitoring.yml down

# 停止并删除数据
docker-compose -f docker-compose.monitoring.yml down -v

# 重启服务
docker-compose -f docker-compose.monitoring.yml restart prometheus
docker-compose -f docker-compose.monitoring.yml restart grafana
```

## 故障排查

### Prometheus无法访问

```bash
# 检查Prometheus是否运行
docker ps | grep prometheus

# 查看Prometheus日志
docker logs vlm-prometheus

# 检查配置
docker exec vlm-prometheus cat /etc/prometheus/prometheus.yml
```

### Grafana无数据

1. 检查Prometheus数据源: Configuration → Data Sources
2. 测试连接: 点击 "Test" 按钮
3. 确认时间范围正确
4. 检查Prometheus是否有数据:
   ```bash
   curl http://localhost:9090/api/v1/query?query=up
   ```

### 应用Metrics无法访问

```bash
# 从Docker容器内访问
docker exec vlm-prometheus wget -O- http://host.docker.internal:8080/metrics

# 检查应用日志
make logs

# 验证配置
cat config.yaml | grep -A5 monitoring
```

## 下一步

详细文档请参考:
- [完整监控指南](MONITORING.md)
- [指标使用示例](../examples/metrics_example.go)
- [Prometheus官方文档](https://prometheus.io/docs/)
- [Grafana官方文档](https://grafana.com/docs/)
