# VLM HMI Go Backend Monitoring Guide

本文档介绍如何使用Prometheus和Grafana监控VLM HMI Go Backend应用。

## 目录

- [概述](#概述)
- [快速开始](#快速开始)
- [指标说明](#指标说明)
- [Grafana Dashboard](#grafana-dashboard)
- [配置选项](#配置选项)
- [生产部署](#生产部署)
- [故障排查](#故障排查)

## 概述

VLM HMI Go Backend集成了Prometheus metrics,提供以下监控能力:

- **HTTP指标**: 请求率、延迟、状态码分布
- **业务指标**: 设备状态、托盘数量、指令执行、PLC操作
- **系统指标**: Goroutines、内存使用、GC统计
- **缓存指标**: 缓存命中率、缓存大小

## 快速开始

### 1. 启用监控

在`config.yaml`中启用监控:

```yaml
monitoring:
  enabled: true
  metrics_path: /metrics
  collect_interval: 30s
```

### 2. 启动应用

```bash
make dev
```

### 3. 访问Metrics端点

```bash
curl http://localhost:8080/metrics
```

### 4. 使用Docker Compose启动监控栈

```bash
# 启动Prometheus和Grafana
docker-compose -f docker-compose.monitoring.yml up -d

# 查看日志
docker-compose -f docker-compose.monitoring.yml logs -f
```

### 5. 访问监控界面

- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3000 (默认用户名/密码: admin/admin)

## 指标说明

### HTTP指标

#### http_requests_total
- **类型**: Counter
- **标签**: `method`, `path`, `status`
- **说明**: HTTP请求总数,按方法、路径和状态码分类
- **示例查询**:
  ```promql
  rate(http_requests_total[5m])  # 每秒请求率
  sum by (status) (rate(http_requests_total[5m]))  # 按状态码聚合
  ```

#### http_request_duration_seconds
- **类型**: Histogram
- **标签**: `method`, `path`
- **说明**: HTTP请求延迟分布
- **示例查询**:
  ```promql
  histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))  # p95延迟
  histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))  # p99延迟
  ```

#### http_requests_in_flight
- **类型**: Gauge
- **说明**: 当前正在处理的HTTP请求数
- **示例查询**:
  ```promql
  http_requests_in_flight  # 当前并发请求数
  ```

### VLM业务指标

#### vlm_devices_total / vlm_devices_online
- **类型**: Gauge
- **说明**: VLM设备总数和在线设备数
- **示例查询**:
  ```promql
  vlm_devices_online / vlm_devices_total  # 设备在线率
  ```

#### vlm_trays_total
- **类型**: Gauge
- **标签**: `device_id`
- **说明**: 每个设备的托盘总数
- **示例查询**:
  ```promql
  sum(vlm_trays_total)  # 所有设备托盘总数
  ```

#### vlm_instructions_total
- **类型**: Counter
- **标签**: `status`
- **说明**: 指令总数,按状态分类
- **示例查询**:
  ```promql
  rate(vlm_instructions_total[5m])  # 每秒指令处理率
  sum by (status) (rate(vlm_instructions_total[5m]))  # 按状态聚合
  ```

#### vlm_instruction_duration_seconds
- **类型**: Histogram
- **说明**: 指令执行时间分布
- **示例查询**:
  ```promql
  histogram_quantile(0.95, rate(vlm_instruction_duration_seconds_bucket[5m]))  # p95执行时间
  ```

#### vlm_plc_operations_total
- **类型**: Counter
- **标签**: `operation_type`
- **说明**: PLC操作总数,按操作类型分类
- **示例查询**:
  ```promql
  rate(vlm_plc_operations_total[5m])  # 每秒PLC操作率
  ```

#### vlm_plc_errors_total
- **类型**: Counter
- **说明**: PLC错误总数
- **示例查询**:
  ```promql
  rate(vlm_plc_errors_total[5m])  # 每秒PLC错误率
  increase(vlm_plc_errors_total[1h])  # 最近1小时错误数
  ```

### 缓存指标

#### vlm_cache_hits_total / vlm_cache_misses_total
- **类型**: Counter
- **标签**: `cache_name`
- **说明**: 缓存命中和未命中次数
- **示例查询**:
  ```promql
  # 缓存命中率
  rate(vlm_cache_hits_total[5m]) /
    (rate(vlm_cache_hits_total[5m]) + rate(vlm_cache_misses_total[5m]))
  ```

#### vlm_cache_size
- **类型**: Gauge
- **标签**: `cache_name`
- **说明**: 缓存当前大小
- **示例查询**:
  ```promql
  vlm_cache_size  # 当前缓存大小
  ```

### 系统指标

Go运行时自动提供以下指标:

- `go_goroutines`: Goroutine数量
- `go_memstats_alloc_bytes`: 已分配的内存
- `go_memstats_heap_inuse_bytes`: 堆内存使用量
- `go_memstats_stack_inuse_bytes`: 栈内存使用量
- `go_gc_duration_seconds`: GC执行时间
- `process_cpu_seconds_total`: CPU使用时间
- `process_resident_memory_bytes`: 常驻内存

## Grafana Dashboard

### 自动导入Dashboard

Dashboard已通过Grafana provisioning自动导入。启动Grafana后,访问:

1. 打开 http://localhost:3000
2. 登录 (admin/admin)
3. 导航到 "Dashboards" → "VLM HMI Go Backend Monitoring"

### 手动导入Dashboard

如果需要手动导入:

1. 打开Grafana
2. 点击 "+" → "Import"
3. 上传 `monitoring/grafana-dashboard.json`
4. 选择Prometheus数据源
5. 点击 "Import"

### Dashboard面板说明

Dashboard包含以下面板:

1. **HTTP Request Rate**: HTTP请求速率
2. **HTTP Request Duration**: HTTP请求延迟 (p95/p99)
3. **Requests In Flight**: 并发请求数
4. **Total Devices**: 设备总数
5. **Online Devices**: 在线设备数
6. **Instruction Rate by Status**: 按状态分类的指令处理率
7. **Instruction Execution Duration**: 指令执行时间
8. **PLC Operations Rate**: PLC操作速率
9. **PLC Error Rate**: PLC错误率
10. **Cache Hit Rate**: 缓存命中率
11. **Goroutines**: Goroutine数量
12. **Memory Usage**: 内存使用情况

## 配置选项

### 应用配置 (config.yaml)

```yaml
monitoring:
  enabled: true           # 启用/禁用监控
  metrics_path: /metrics  # Metrics端点路径
  collect_interval: 30s   # 系统指标收集间隔
```

### Prometheus配置 (monitoring/prometheus.yml)

```yaml
global:
  scrape_interval: 15s      # 默认抓取间隔
  evaluation_interval: 15s  # 评估规则间隔

scrape_configs:
  - job_name: 'vlm-hmi-go-backend'
    static_configs:
      - targets: ['host.docker.internal:8080']
```

### Grafana配置

通过环境变量配置Grafana:

```yaml
environment:
  - GF_SECURITY_ADMIN_USER=admin
  - GF_SECURITY_ADMIN_PASSWORD=admin
  - GF_USERS_ALLOW_SIGN_UP=false
```

## 在代码中使用Metrics

### 记录业务指标

```go
import "go-backend/internal/infrastructure/metrics"

// 获取业务metrics收集器
collector := metrics.GetBusinessCollector()

// 记录设备指标
collector.UpdateDeviceMetrics(10, 8)  // 总设备数10,在线8

// 记录指令执行
timer := collector.NewInstructionTimer()
// ... 执行指令 ...
timer.Done("completed")  // 记录完成状态和执行时间

// 记录PLC操作
metrics.RecordPLCOperation("read_register")
metrics.RecordPLCError()

// 记录缓存访问
metrics.RecordCacheHit("device_cache")
metrics.RecordCacheMiss("device_cache")
```

### HTTP指标

HTTP指标通过中间件自动收集,无需手动调用。

## 生产部署

### 1. 数据持久化

确保Prometheus和Grafana数据持久化:

```yaml
volumes:
  - prometheus-data:/prometheus
  - grafana-data:/var/lib/grafana
```

### 2. 数据保留策略

配置Prometheus数据保留时间:

```yaml
command:
  - '--storage.tsdb.retention.time=30d'  # 保留30天
```

### 3. 安全配置

#### 配置认证

```yaml
# config.yaml
monitoring:
  enabled: true
  basic_auth:
    username: "prometheus"
    password: "secure-password"
```

#### 限制访问

使用防火墙或反向代理限制metrics端点访问:

```nginx
location /metrics {
    allow 10.0.0.0/8;
    deny all;
    proxy_pass http://backend:8080;
}
```

### 4. 告警配置

创建 `monitoring/alerts.yml`:

```yaml
groups:
  - name: vlm_alerts
    interval: 30s
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.05
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High HTTP error rate"

      - alert: PLCErrorRate
        expr: rate(vlm_plc_errors_total[5m]) > 0.1
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High PLC error rate"
```

## 故障排查

### 问题: Metrics端点无法访问

**解决方案**:
1. 检查配置文件中`monitoring.enabled`是否为`true`
2. 确认应用正常启动: `curl http://localhost:8080/metrics`
3. 检查防火墙规则

### 问题: Prometheus无法抓取指标

**解决方案**:
1. 检查Prometheus配置中的target地址
2. 使用`host.docker.internal`而非`localhost`
3. 查看Prometheus日志: `docker-compose logs prometheus`

### 问题: Grafana无数据显示

**解决方案**:
1. 检查Prometheus数据源配置
2. 确认时间范围选择正确
3. 检查Prometheus是否成功抓取数据
4. 查看Grafana日志: `docker-compose logs grafana`

### 问题: 高基数问题

如果某些metrics导致高基数(过多标签组合):

1. 减少标签数量
2. 使用更通用的标签值
3. 避免使用用户ID等高基数标签

### 问题: 性能影响

如果监控影响性能:

1. 增加`scrape_interval`
2. 增加`collect_interval`
3. 禁用不必要的metrics
4. 使用采样而非记录所有事件

## 最佳实践

1. **合理使用标签**: 避免高基数标签(如用户ID、请求ID)
2. **异步收集**: metrics收集应尽可能异步,不阻塞业务逻辑
3. **定期清理**: 定期清理旧的Prometheus数据
4. **监控监控系统**: 监控Prometheus和Grafana自身的资源使用
5. **文档化指标**: 为所有自定义指标编写文档
6. **测试告警**: 定期测试告警规则是否正常工作

## 参考资料

- [Prometheus官方文档](https://prometheus.io/docs/)
- [Grafana官方文档](https://grafana.com/docs/)
- [Prometheus Go Client](https://github.com/prometheus/client_golang)
- [PromQL查询语言](https://prometheus.io/docs/prometheus/latest/querying/basics/)
