# Configuration Guide / 配置指南

Complete guide for configuring the WMS Operator Go Backend.

WMS Operator Go 后端完整配置指南。

---

## Configuration File / 配置文件

The application uses `config.yaml` for configuration. Create it by copying the example:

应用使用 `config.yaml` 进行配置。从示例复制创建:

```bash
cp config.example.yaml config.yaml
```

---

## Configuration Sections / 配置章节

### 1. Server Configuration / 服务器配置

```yaml
server:
  port: 8080              # HTTP server port / HTTP服务器端口
  mode: release           # Gin mode: debug, release, test / Gin模式
  read_timeout: 30        # Read timeout in seconds / 读取超时(秒)
  write_timeout: 30       # Write timeout in seconds / 写入超时(秒)
  max_header_bytes: 1048576  # Max header size (1MB) / 最大请求头大小
```

**Mode Options / 模式选项:**
- `debug`: Development mode with detailed logging / 开发模式,详细日志
- `release`: Production mode, minimal logging / 生产模式,最小日志
- `test`: Testing mode / 测试模式

### 2. Database Configuration / 数据库配置

```yaml
database:
  url: "wms.db"                    # SQLite database file / SQLite数据库文件
  max_idle_conns: 10               # Max idle connections / 最大空闲连接
  max_open_conns: 100              # Max open connections / 最大打开连接
  conn_max_lifetime: 3600          # Connection max lifetime (seconds) / 连接最大生命周期
  log_level: warn                  # Database log level / 数据库日志级别
```

**For PostgreSQL (Production) / 使用PostgreSQL(生产环境):**
```yaml
database:
  driver: postgres                  # Database driver / 数据库驱动
  url: "host=localhost user=wms password=secret dbname=wms port=5432 sslmode=disable"
  max_idle_conns: 10
  max_open_conns: 100
  conn_max_lifetime: 3600
```

### 3. JWT Configuration / JWT配置

```yaml
jwt:
  secret: "your-secret-key-at-least-32-characters-long"  # JWT signing secret / JWT签名密钥
  expiration: 1800                 # Token expiration (seconds, 30 minutes) / 令牌过期时间
  refresh_expiration: 604800       # Refresh token expiration (7 days) / 刷新令牌过期时间
  issuer: "wms-operator"           # Token issuer / 令牌发行者
```

**Security Best Practices / 安全最佳实践:**
```bash
# Generate a secure random secret
openssl rand -base64 32

# Example output:
# dGhpc2lzYXJhbmRvbXNlY3JldGtleWZvcmp3dA==
```

### 4. PLC Configuration / PLC配置

```yaml
plc:
  ip: "192.168.1.100"              # PLC IP address / PLC IP地址
  port: 502                        # Modbus TCP port / Modbus TCP端口
  timeout: 5                       # Connection timeout (seconds) / 连接超时
  retry_times: 3                   # Retry attempts / 重试次数
  retry_interval: 2                # Retry interval (seconds) / 重试间隔
  pool_size: 5                     # Connection pool size / 连接池大小
```

**Connection Pool Settings / 连接池设置:**
- `pool_size`: Number of persistent PLC connections / 持久PLC连接数
- Higher pool size for high-frequency operations / 高频操作使用更大的池
- Recommended: 5-10 for normal operations / 建议:正常操作5-10个

### 5. WMS Integration / WMS集成配置

```yaml
wms:
  host: "192.168.118.16"           # WMS host / WMS主机
  port: 8089                        # WMS port / WMS端口
  timeout: 10                       # Request timeout (seconds) / 请求超时
  retry_times: 3                    # Retry attempts / 重试次数
  sync_interval: 300                # Sync interval (seconds, 5 minutes) / 同步间隔
  batch_size: 100                   # Batch operation size / 批量操作大小
```

### 6. Identity Service / 身份服务配置

```yaml
identity:
  host: "192.168.118.16"           # Identity service host / 身份服务主机
  port: 8089                        # Identity service port / 身份服务端口
  timeout: 5                        # Request timeout (seconds) / 请求超时
```

### 7. Logging Configuration / 日志配置

```yaml
logging:
  level: info                       # Log level: debug, info, warn, error / 日志级别
  format: json                      # Log format: json, text / 日志格式
  output: stdout                    # Output: stdout, stderr, file / 输出目标
  file_path: "logs/app.log"        # Log file path (if output=file) / 日志文件路径
  max_size: 100                     # Max size in MB / 最大大小(MB)
  max_backups: 10                   # Max backup files / 最大备份文件数
  max_age: 30                       # Max age in days / 最大保留天数
  compress: true                    # Compress old logs / 压缩旧日志
```

**Log Levels / 日志级别:**
- `debug`: Detailed debug information / 详细调试信息
- `info`: Informational messages / 一般信息
- `warn`: Warning messages / 警告信息
- `error`: Error messages only / 仅错误信息

### 8. Monitoring Configuration / 监控配置

```yaml
monitoring:
  enabled: true                     # Enable monitoring / 启用监控
  metrics_path: "/metrics"          # Prometheus metrics path / Prometheus指标路径
  prometheus_port: 9090             # Prometheus port / Prometheus端口
  grafana_port: 3000                # Grafana port / Grafana端口
```

### 9. Redis Configuration (Optional) / Redis配置(可选)

```yaml
redis:
  enabled: false                    # Enable Redis / 启用Redis
  host: "localhost"                 # Redis host / Redis主机
  port: 6379                        # Redis port / Redis端口
  password: ""                      # Redis password / Redis密码
  db: 0                             # Redis database / Redis数据库
  pool_size: 10                     # Connection pool size / 连接池大小
  max_retries: 3                    # Max retry attempts / 最大重试次数
```

### 10. CORS Configuration / 跨域配置

```yaml
cors:
  allowed_origins:                  # Allowed origins / 允许的源
    - "http://localhost:5173"       # Vue3 dev server / Vue3开发服务器
    - "http://localhost:8081"       # Java backend (for comparison) / Java后端(用于对比)
  allowed_methods:                  # Allowed methods / 允许的方法
    - GET
    - POST
    - PUT
    - DELETE
    - OPTIONS
  allowed_headers:                  # Allowed headers / 允许的请求头
    - "Content-Type"
    - "Authorization"
    - "X-Requested-With"
  allow_credentials: true           # Allow credentials / 允许凭证
  max_age: 3600                     # Preflight cache duration / 预检缓存时长
```

---

## Environment-Specific Configurations / 环境特定配置

### Development Environment / 开发环境

```yaml
# config.dev.yaml
server:
  port: 8080
  mode: debug

database:
  url: "wms_dev.db"

logging:
  level: debug
  format: text

monitoring:
  enabled: true
```

### Testing Environment / 测试环境

```yaml
# config.test.yaml
server:
  port: 8081
  mode: test

database:
  url: ":memory:"                   # In-memory SQLite for tests / 内存数据库用于测试

logging:
  level: warn
  format: json

monitoring:
  enabled: false
```

### Production Environment / 生产环境

```yaml
# config.prod.yaml
server:
  port: 8080
  mode: release

database:
  driver: postgres
  url: "host=prod-db user=wms password=${DB_PASSWORD} dbname=wms port=5432 sslmode=require"
  max_open_conns: 200

jwt:
  secret: "${JWT_SECRET}"           # Use environment variable / 使用环境变量
  expiration: 1800

logging:
  level: info
  format: json
  output: file
  file_path: "/var/log/wms-operator/app.log"

monitoring:
  enabled: true

redis:
  enabled: true
  host: "prod-redis"
  password: "${REDIS_PASSWORD}"
```

---

## Environment Variables / 环境变量

Override configuration with environment variables:

使用环境变量覆盖配置:

```bash
# Server
export WMS_SERVER_PORT=8080
export WMS_SERVER_MODE=release

# Database
export WMS_DB_URL="wms.db"
export WMS_DB_PASSWORD="secret"

# JWT
export WMS_JWT_SECRET="your-secret-key"
export WMS_JWT_EXPIRATION=1800

# PLC
export WMS_PLC_IP="192.168.1.100"
export WMS_PLC_PORT=502

# WMS
export WMS_WMS_HOST="192.168.118.16"
export WMS_WMS_PORT=8089

# Logging
export WMS_LOG_LEVEL=info
export WMS_LOG_FORMAT=json

# Redis
export WMS_REDIS_PASSWORD="redis-secret"
```

**Priority / 优先级:**
1. Environment variables (highest) / 环境变量(最高)
2. Configuration file / 配置文件
3. Default values (lowest) / 默认值(最低)

---

## Configuration Loading / 配置加载

### Load Order / 加载顺序

1. Load default configuration / 加载默认配置
2. Load config file (config.yaml) / 加载配置文件
3. Override with environment variables / 环境变量覆盖
4. Validate configuration / 验证配置

### Custom Config File / 自定义配置文件

```bash
# Specify config file path
export CONFIG_PATH=/path/to/custom/config.yaml
./wms-operator

# Or use command-line flag
./wms-operator --config /path/to/custom/config.yaml
```

---

## Configuration Validation / 配置验证

The application validates configuration on startup:

应用启动时会验证配置:

```bash
# Run validation only
./wms-operator --validate-config

# Example output:
# ✓ Server configuration valid
# ✓ Database configuration valid
# ✓ JWT configuration valid
# ✓ PLC configuration valid
# ✓ WMS configuration valid
# ✓ All configurations valid
```

**Common Validation Errors / 常见验证错误:**

```bash
# JWT secret too short
ERROR: JWT secret must be at least 32 characters

# Invalid port number
ERROR: Server port must be between 1 and 65535

# Missing required field
ERROR: Database URL is required

# Invalid PLC IP
ERROR: Invalid PLC IP address format
```

---

## Advanced Configuration / 高级配置

### 1. Connection Pooling / 连接池优化

```yaml
database:
  # For high-traffic applications / 高流量应用
  max_idle_conns: 50
  max_open_conns: 200
  conn_max_lifetime: 1800

plc:
  # For high-frequency PLC operations / 高频PLC操作
  pool_size: 10
  timeout: 3
  retry_times: 5
```

### 2. Performance Tuning / 性能调优

```yaml
server:
  # Increase for large requests / 增加以支持大请求
  max_header_bytes: 2097152         # 2MB

  # Adjust timeouts for slow clients / 调整慢客户端超时
  read_timeout: 60
  write_timeout: 60

wms:
  # Optimize batch operations / 优化批量操作
  batch_size: 200
  sync_interval: 180                # More frequent syncs / 更频繁同步
```

### 3. Security Hardening / 安全加固

```yaml
jwt:
  # Shorter token lifetime / 更短的令牌生命周期
  expiration: 900                   # 15 minutes
  refresh_expiration: 86400         # 24 hours

cors:
  # Restrict origins in production / 生产环境限制源
  allowed_origins:
    - "https://wms.yourdomain.com"
  allow_credentials: true

# Enable HTTPS
server:
  tls_cert: "/path/to/cert.pem"
  tls_key: "/path/to/key.pem"
```

---

## Configuration Best Practices / 配置最佳实践

### 1. Security / 安全性

- ✅ **DO**: Use environment variables for secrets / 使用环境变量存储密钥
- ✅ **DO**: Rotate JWT secrets regularly / 定期轮换JWT密钥
- ❌ **DON'T**: Commit config.yaml with secrets to Git / 不要将包含密钥的config.yaml提交到Git
- ❌ **DON'T**: Use default passwords in production / 不要在生产环境使用默认密码

### 2. Performance / 性能

- ✅ **DO**: Tune connection pools based on load / 根据负载调整连接池
- ✅ **DO**: Enable monitoring in production / 生产环境启用监控
- ❌ **DON'T**: Use debug mode in production / 不要在生产环境使用debug模式
- ❌ **DON'T**: Set unlimited connection pools / 不要设置无限连接池

### 3. Maintainability / 可维护性

- ✅ **DO**: Document custom configurations / 文档化自定义配置
- ✅ **DO**: Use environment-specific config files / 使用环境特定配置文件
- ❌ **DON'T**: Hardcode values in source code / 不要在源代码中硬编码值
- ❌ **DON'T**: Mix configuration concerns / 不要混淆配置关注点

---

## Troubleshooting / 故障排查

### Configuration Not Loading / 配置未加载

```bash
# Check config file exists
ls -la config.yaml

# Check config file permissions
chmod 644 config.yaml

# Validate YAML syntax
# Use online YAML validator or:
python3 -c "import yaml; yaml.safe_load(open('config.yaml'))"
```

### Environment Variables Not Working / 环境变量不生效

```bash
# Verify environment variables are set
env | grep WMS_

# Check variable naming convention
# Correct: WMS_SERVER_PORT
# Incorrect: SERVER_PORT

# Export before running
export WMS_SERVER_PORT=8080
./wms-operator
```

### Database Connection Errors / 数据库连接错误

```bash
# Check database file permissions
ls -la wms.db
chmod 644 wms.db

# For PostgreSQL, test connection
psql -h localhost -U wms -d wms

# Check database driver installation
go list -m gorm.io/driver/postgres
```

---

## Next Steps / 下一步

After configuring the application:

配置应用后:

1. **Test Configuration**: Run validation / 运行验证测试
2. **Start Application**: Follow [Quick Start Guide](quick-start.md) / 跟随快速开始指南
3. **Monitor Performance**: Set up [Monitoring](../operations/monitoring.md) / 设置监控
4. **Production Deployment**: Review [Production Checklist](../deployment/production-checklist.md) / 查看生产检查清单

---

**Last Updated**: 2025-10-07
**Version**: 1.0.0
