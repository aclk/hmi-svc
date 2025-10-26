# Installation Guide / 安装指南

Complete guide for installing and setting up the WMS Operator Go Backend.

完整的 WMS Operator Go 后端安装和设置指南。

---

## Prerequisites / 系统要求

### Required / 必需组件

- **Go**: 1.21 or higher / 1.21 或更高版本
- **SQLite**: Embedded, no separate installation needed / 内置,无需单独安装
- **Git**: For version control / 用于版本控制

### Optional / 可选组件

- **Docker**: For containerized deployment / 容器化部署
- **PostgreSQL**: For production database / 生产环境数据库
- **Redis**: For caching and session storage / 缓存和会话存储
- **Prometheus & Grafana**: For monitoring / 监控系统

---

## Installation Methods / 安装方式

### Method 1: Local Development / 本地开发安装

#### Step 1: Install Go / 安装Go

**macOS (Homebrew):**
```bash
brew install go@1.21
```

**Ubuntu/Debian:**
```bash
# Add Go PPA
sudo add-apt-repository ppa:longsleep/golang-backports
sudo apt update
sudo apt install golang-1.21

# Verify installation
go version
```

**Windows:**
Download and install from [golang.org](https://golang.org/dl/)

#### Step 2: Clone Repository / 克隆仓库

```bash
# Clone the repository
git clone <repository-url>
cd vlm-hmi/go-backend

# Or if you only need the go-backend
git clone <repository-url> --depth 1
cd vlm-hmi/go-backend
```

#### Step 3: Install Dependencies / 安装依赖

```bash
# Download dependencies
go mod download

# Verify dependencies
go mod verify

# Tidy up (optional, removes unused dependencies)
go mod tidy
```

#### Step 4: Configuration / 配置

```bash
# Copy example configuration
cp config.example.yaml config.yaml

# Edit configuration file
# Use your preferred editor (vim, nano, vscode, etc.)
vim config.yaml
```

**Minimal Configuration / 最小配置:**
```yaml
server:
  port: 8080
  mode: debug

database:
  url: "wms.db"

jwt:
  secret: "change-this-to-a-random-secret-key"
  expiration: 1800

plc:
  ip: "192.168.1.100"
  port: 502

wms:
  host: "192.168.118.16"
  port: 8089
```

#### Step 5: Initialize Database / 初始化数据库

The application uses auto-migration, so the database will be automatically created and initialized on first run.

应用使用自动迁移,首次运行时会自动创建和初始化数据库。

```bash
# Run the application once to initialize database
go run cmd/main.go

# Or build and run
go build -o wms-operator ./cmd/main.go
./wms-operator
```

#### Step 6: Verify Installation / 验证安装

```bash
# Check if the server is running
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","timestamp":"2025-10-07T..."}

# Access Swagger documentation
# Open in browser: http://localhost:8080/swagger/index.html
```

---

### Method 2: Docker Installation / Docker安装

#### Step 1: Install Docker / 安装Docker

**macOS:**
Download and install [Docker Desktop for Mac](https://www.docker.com/products/docker-desktop)

**Ubuntu:**
```bash
# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Add user to docker group
sudo usermod -aG docker $USER

# Start Docker service
sudo systemctl start docker
sudo systemctl enable docker
```

#### Step 2: Build Docker Image / 构建Docker镜像

```bash
cd go-backend

# Build Docker image
docker build -t wms-operator:latest .

# Or use make
make docker
```

#### Step 3: Run Docker Container / 运行Docker容器

**Simple Run:**
```bash
docker run -d \
  --name wms-operator \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -v $(pwd)/wms.db:/app/wms.db \
  wms-operator:latest
```

**Docker Compose (Recommended):**
```bash
# Create docker-compose.yml
cat > docker-compose.yml <<EOF
version: '3.8'

services:
  wms-operator:
    image: wms-operator:latest
    container_name: wms-operator
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml
      - ./wms.db:/app/wms.db
      - ./logs:/app/logs
    environment:
      - GIN_MODE=release
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/health"]
      interval: 30s
      timeout: 10s
      retries: 3
EOF

# Start services
docker-compose up -d

# View logs
docker-compose logs -f
```

---

### Method 3: Production Deployment / 生产环境部署

#### Option A: Systemd Service / Systemd服务

**Step 1: Build Production Binary / 构建生产二进制**
```bash
# Build optimized binary
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-w -s" \
  -o wms-operator \
  ./cmd/main.go

# Copy to production server
scp wms-operator user@production-server:/opt/wms-operator/
scp config.yaml user@production-server:/opt/wms-operator/
```

**Step 2: Create Systemd Service / 创建Systemd服务**
```bash
# Create service file
sudo cat > /etc/systemd/system/wms-operator.service <<EOF
[Unit]
Description=WMS Operator Go Backend
After=network.target

[Service]
Type=simple
User=wms
Group=wms
WorkingDirectory=/opt/wms-operator
ExecStart=/opt/wms-operator/wms-operator
Restart=always
RestartSec=5
StandardOutput=append:/var/log/wms-operator/output.log
StandardError=append:/var/log/wms-operator/error.log

# Security
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/wms-operator

[Install]
WantedBy=multi-user.target
EOF

# Create log directory
sudo mkdir -p /var/log/wms-operator
sudo chown wms:wms /var/log/wms-operator

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable wms-operator
sudo systemctl start wms-operator

# Check status
sudo systemctl status wms-operator
```

#### Option B: Kubernetes Deployment / Kubernetes部署

See [Kubernetes Deployment Guide](../deployment/kubernetes.md) for detailed instructions.

详细说明请参考 [Kubernetes部署指南](../deployment/kubernetes.md)。

---

## Post-Installation / 安装后配置

### 1. Configure Environment Variables / 配置环境变量

```bash
# Add to ~/.bashrc or ~/.zshrc
export WMS_CONFIG_PATH=/opt/wms-operator/config.yaml
export WMS_LOG_LEVEL=info
export WMS_PORT=8080
```

### 2. Set Up Monitoring / 配置监控

```bash
# Start monitoring stack (Prometheus + Grafana)
docker-compose -f docker-compose.monitoring.yml up -d

# Access monitoring dashboards:
# Prometheus: http://localhost:9090
# Grafana: http://localhost:3000 (admin/admin)
```

See [Monitoring Quick Start](monitoring-quickstart.md) for detailed setup.

详细设置请参考 [监控快速开始](monitoring-quickstart.md)。

### 3. Configure Reverse Proxy / 配置反向代理

**Nginx Example:**
```nginx
# /etc/nginx/sites-available/wms-operator
server {
    listen 80;
    server_name wms.example.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}

# Enable site
sudo ln -s /etc/nginx/sites-available/wms-operator /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 4. Set Up SSL/TLS / 配置SSL/TLS

```bash
# Using Let's Encrypt (Certbot)
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d wms.example.com

# Certificate will auto-renew
```

---

## Verification / 验证安装

### Health Check / 健康检查
```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "ok",
  "timestamp": "2025-10-07T12:00:00Z",
  "uptime": "5m30s"
}
```

### API Test / API测试
```bash
# Test login endpoint
curl -X POST http://localhost:8080/gw/screenDev/v1/sys/tologining \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

**Expected Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1...",
    "user": {
      "id": 1,
      "username": "admin",
      "role": "admin"
    }
  }
}
```

### Swagger Documentation / Swagger文档
Open in browser: `http://localhost:8080/swagger/index.html`

在浏览器中打开: `http://localhost:8080/swagger/index.html`

---

## Troubleshooting / 故障排查

### Common Issues / 常见问题

#### 1. Port Already in Use / 端口被占用
```bash
# Find process using port 8080
lsof -i :8080
# Or
netstat -tulpn | grep 8080

# Kill the process
kill -9 <PID>

# Or change port in config.yaml
```

#### 2. Database Permission Error / 数据库权限错误
```bash
# Ensure database directory is writable
chmod 755 /opt/wms-operator
chmod 644 /opt/wms-operator/wms.db

# Or run with appropriate user
sudo chown wms:wms /opt/wms-operator/wms.db
```

#### 3. PLC Connection Failed / PLC连接失败
```bash
# Test PLC connectivity
ping 192.168.1.100

# Test Modbus TCP port
nc -zv 192.168.1.100 502

# Check firewall rules
sudo iptables -L | grep 502
```

#### 4. JWT Token Invalid / JWT令牌无效
```bash
# Verify JWT secret is set
grep jwt_secret config.yaml

# Ensure secret is at least 32 characters
# Regenerate secret if needed
openssl rand -base64 32
```

---

## Next Steps / 下一步

After successful installation:

成功安装后:

1. **Quick Start**: Follow the [Quick Start Guide](quick-start.md) / 跟随 [快速开始指南](quick-start.md)
2. **Configuration**: Review [Configuration Guide](configuration.md) / 查看 [配置指南](configuration.md)
3. **Development**: Read [Development Guide](../development/common-tasks.md) / 阅读 [开发指南](../development/common-tasks.md)
4. **Monitoring**: Set up [Monitoring](../operations/monitoring.md) / 设置 [监控系统](../operations/monitoring.md)

---

## Uninstallation / 卸载

### Local Installation / 本地安装卸载
```bash
# Remove binary
rm -f wms-operator

# Remove database (if needed)
rm -f wms.db

# Remove configuration
rm -f config.yaml
```

### Docker Installation / Docker安装卸载
```bash
# Stop and remove container
docker-compose down

# Remove image
docker rmi wms-operator:latest

# Remove volumes (if needed)
docker volume prune
```

### Systemd Service / Systemd服务卸载
```bash
# Stop and disable service
sudo systemctl stop wms-operator
sudo systemctl disable wms-operator

# Remove service file
sudo rm /etc/systemd/system/wms-operator.service
sudo systemctl daemon-reload

# Remove installation directory
sudo rm -rf /opt/wms-operator
sudo rm -rf /var/log/wms-operator
```

---

**Last Updated**: 2025-10-07
**Version**: 1.0.0
