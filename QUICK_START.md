# VLM-HMI Go后端优化 - 快速开始指南

> 5分钟快速了解和启动优化工作

## 🎯 核心问题（立即处理）

### 1. 稳定性风险：panic滥用
```bash
# 查找所有panic
grep -rn "panic(" --include="*.go" | grep -v "_test.go"

# 需要修复的文件：
# - internal/background/scheduler.go:61
# - internal/infrastructure/container/container.go:82,330,339,349,359
```

**解决方案**：所有panic改为返回error（见OPTIMIZATION_GUIDE.md）

---

### 2. Dockerfile错误
```dockerfile
# ❌ 第4行错误
FROM golang:1.21-alpine

# ✅ 应该是
FROM golang:1.24-alpine

# ❌ 第22行错误
./cmd/main.go

# ✅ 应该是
./cmd/server
```

---

### 3. 启用代码质量检查
```bash
# 安装工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 运行检查（已配置.golangci.yml）
make lint

# 自动修复
golangci-lint run --fix
```

---

### 4. 启用CI/CD
```bash
# 推送配置到GitHub
git add .github/ .golangci.yml .env.example
git commit -m "feat: add CI/CD and quality tools"
git push
```

---

## 📁 已创建的文件

| 文件 | 用途 | 优先级 |
|------|------|--------|
| `.golangci.yml` | Linter配置（26个检查器） | P0 |
| `.github/workflows/ci.yml` | CI流水线 | P0 |
| `.github/workflows/release.yml` | Release自动化 | P1 |
| `.env.example` | 环境变量模板 | P0 |
| `OPTIMIZATION_GUIDE.md` | 详细优化指南 | - |
| `ANALYSIS_SUMMARY.md` | 分析摘要 | - |
| `/tmp/go_backend_analysis.md` | 完整分析报告 | - |

---

## 🚀 5步快速启动

### 步骤1：查看完整分析（2分钟）
```bash
# 查看完整报告
cat /tmp/go_backend_analysis.md

# 或查看摘要
cat ANALYSIS_SUMMARY.md
```

### 步骤2：安装开发工具（3分钟）
```bash
# 安装所有必要工具
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
```

### 步骤3：运行基础检查（5分钟）
```bash
# 代码检查
make lint

# 测试覆盖率
make test-coverage

# 安全扫描
make security  # 或 gosec ./...

# 漏洞检查
govulncheck ./...
```

### 步骤4：修复P0问题（1-2天）
```bash
# 1. 修复panic（参考OPTIMIZATION_GUIDE.md的P0任务1）
# 2. 更新Dockerfile（参考P0任务4）
# 3. 推送CI/CD配置
```

### 步骤5：启用监控（1天）
```bash
# 添加Prometheus依赖
go get github.com/prometheus/client_golang/prometheus

# 实现metrics中间件（见OPTIMIZATION_GUIDE.md的P1任务8）
# 在router中注册
```

---

## 📊 问题优先级

### P0 - 立即修复（本周内）
- [ ] 修复6处panic使用
- [ ] 更新Dockerfile配置
- [ ] 启用golangci-lint
- [ ] 启用CI/CD流水线

### P1 - 重要优化（下周）
- [ ] 修复context.Background()滥用
- [ ] 添加资源清理（defer Close()）
- [ ] 环境变量配置机制
- [ ] Prometheus监控

### P2 - 持续改进
- [ ] 测试覆盖率 → 80%+
- [ ] 清理27个TODO标记
- [ ] 代码去重（使用泛型）
- [ ] 数据库连接池优化

---

## 🔧 常用命令

### 开发
```bash
# 开发模式运行
make dev

# 构建
make build

# 测试
make test
make test-coverage

# 代码质量
make lint
make fmt
make vet
```

### Docker
```bash
# 构建镜像
make docker

# 运行容器
make docker-run

# 清理
make docker-clean
```

### CI/CD
```bash
# 本地模拟CI检查
make lint && make test && gosec ./...

# 推送代码自动触发CI
git push
```

---

## 📈 预期收益

| 维度 | 提升 |
|------|------|
| 稳定性 | 错误率↓50% |
| 部署效率 | 时间↓70% |
| 性能 | QPS↑30% |
| 安全性 | 漏洞发现↑80% |

---

## 🆘 遇到问题？

### 查看详细文档
```bash
# 完整分析报告
cat /tmp/go_backend_analysis.md

# 详细优化指南（含代码示例）
cat OPTIMIZATION_GUIDE.md

# 执行摘要
cat ANALYSIS_SUMMARY.md
```

### 关键文件位置
- **Linter配置**: `.golangci.yml`
- **CI配置**: `.github/workflows/ci.yml`
- **环境变量**: `.env.example`
- **需修复文件**:
  - `internal/background/scheduler.go`
  - `internal/infrastructure/container/container.go`
  - `Dockerfile`

---

## ✅ 快速验证

### 检查配置文件是否创建
```bash
ls -la .golangci.yml .github/workflows/*.yml .env.example
```

### 验证Linter
```bash
golangci-lint --version
golangci-lint run --help
```

### 验证CI配置
```bash
# 查看CI workflow
cat .github/workflows/ci.yml | grep "name:"
```

---

## 🎯 本周目标

**Day 1-2**:
- ✅ 查看分析报告
- ✅ 安装开发工具
- ⏳ 修复panic使用

**Day 3-4**:
- ⏳ 更新Dockerfile
- ⏳ 启用CI/CD
- ⏳ 配置环境变量

**Day 5-7**:
- ⏳ 添加Prometheus监控
- ⏳ 修复context传递
- ⏳ 资源清理优化

---

## 📞 下一步

1. **阅读完整报告**: `cat /tmp/go_backend_analysis.md`
2. **查看优化指南**: `cat OPTIMIZATION_GUIDE.md`
3. **开始修复P0问题**: 按照指南逐步执行
4. **推送CI/CD配置**: `git add .github/ && git commit && git push`
5. **定期Review**: 每周检查优化进度

---

**祝优化顺利！** 🚀

有任何问题请参考详细文档或联系团队成员。
