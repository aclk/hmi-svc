# Go Backend Documentation / Go后端文档

欢迎查阅 WMS Operator Go Backend 的完整文档系统。

Welcome to the complete documentation system for WMS Operator Go Backend.

---

## 📚 Documentation Index / 文档索引

### 🚀 Getting Started / 快速开始

适合初次接触项目的开发者,包含安装、配置和快速上手指南。

For developers new to the project, including installation, configuration, and quick start guides.

- [Quick Start Guide](getting-started/quick-start.md) - 5分钟快速开始 / Get started in 5 minutes
- [Installation Guide](getting-started/installation.md) - 详细安装步骤 / Detailed installation steps
- [Configuration Guide](getting-started/configuration.md) - 配置说明 / Configuration instructions
- [Monitoring Quick Start](getting-started/monitoring-quickstart.md) - 监控快速设置 / Quick monitoring setup

### 🏗️ Architecture / 架构设计

深入了解系统架构、设计模式和技术选型。

Deep dive into system architecture, design patterns, and technology choices.

- [Architecture Overview](architecture/README.md) - 架构概述(DDD设计) / Architecture overview (DDD design)
- [Architecture Summary](architecture/architecture-summary.md) - 架构总结 / Architecture summary
- [Directory Structure](architecture/directory-structure.md) - 目录结构说明 / Directory structure
- [Scaffolding](architecture/scaffolding.md) - 脚手架设计 / Scaffolding design
- [Dependency Injection](architecture/dependency-injection.md) - 依赖注入 / Dependency injection

### 💻 Development / 开发指南

二次开发必读,包含编码规范、测试策略和常见开发任务。

Essential for secondary development, including coding standards, testing strategies, and common development tasks.

- [Coding Standards](development/coding-standards.md) - Go编码规范 / Go coding standards
- [Testing Guide](development/testing.md) - 测试策略和实践 / Testing strategies and practices
- [Debugging Guide](development/debugging.md) - 调试技巧 / Debugging techniques
- [Common Tasks](development/common-tasks.md) - 常见开发任务 / Common development tasks
- [Extension Points](development/extension-points.md) - 系统扩展点 / System extension points
- [Permission System](development/permission-system-implementation.md) - 权限系统实现 / Permission system implementation

### 🔌 API Reference / API参考

完整的API端点文档、认证机制和错误处理。

Complete API endpoint documentation, authentication mechanisms, and error handling.

- [REST API Reference](api/rest-api.md) - REST API完整参考 / Complete REST API reference
- [WebSocket API](api/websocket.md) - WebSocket实时通信 / WebSocket real-time communication
- [Authentication](api/authentication.md) - 认证和授权 / Authentication and authorization
- [Error Handling](api/error-handling.md) - 错误处理规范 / Error handling standards
- [API Test Instructions](api/API_TEST_INSTRUCTIONS.md) - API测试说明 / API testing instructions

### 🚢 Deployment / 部署运维

生产环境部署、容器化和Kubernetes编排。

Production deployment, containerization, and Kubernetes orchestration.

- [Docker Deployment](deployment/docker.md) - Docker部署指南 / Docker deployment guide
- [Kubernetes Deployment](deployment/kubernetes.md) - K8s部署 / Kubernetes deployment
- [Production Checklist](deployment/production-checklist.md) - 生产环境检查清单 / Production checklist

### ⚙️ Operations / 运维管理

监控、日志、健康检查和问题排查。

Monitoring, logging, health checks, and troubleshooting.

- [Monitoring Guide](operations/monitoring.md) - 完整监控指南 / Complete monitoring guide
- [Health Checks](operations/health-checks.md) - 健康检查配置 / Health check configuration
- [Logging](operations/logging.md) - 日志系统 / Logging system
- [Troubleshooting](operations/troubleshooting.md) - 问题排查指南 / Troubleshooting guide
- [Security Configuration](operations/security-config.md) - 安全配置 / Security configuration

### 🔄 Migration / 迁移指南

从Java Spring Boot后端迁移到Go后端的完整指南。

Complete guide for migrating from Java Spring Boot backend to Go backend.

- [Migration from Java Backend](migration/from-java-backend.md) - 从Java迁移 / Migration from Java
- [Database Migration](migration/database-migration.md) - 数据库迁移 / Database migration
- [API Compatibility](migration/api-compatibility.md) - API兼容性说明 / API compatibility notes

### 📖 Reference / 技术参考

配置参考、CLI命令和优化指南。

Configuration reference, CLI commands, and optimization guides.

- [Configuration Reference](reference/configuration-reference.md) - 配置完整参考 / Complete configuration reference
- [CLI Commands](reference/cli-commands.md) - 命令行工具 / Command-line tools
- [Optimization Guide](reference/optimization-guide.md) - 性能优化指南 / Performance optimization guide
- [Optimization Roadmap](reference/optimization-roadmap.md) - 优化路线图 / Optimization roadmap
- [Optimization Plan](reference/optimization-plan.md) - 优化计划 / Optimization plan
- [Analysis Summary](reference/analysis-summary.md) - 分析总结 / Analysis summary
- [Lint Status](reference/lint-status.md) - 代码检查状态 / Lint status

### 📊 Reports / 报告归档

测试覆盖率报告、业务验证报告和优化报告。

Test coverage reports, business verification reports, and optimization reports.

#### Test Coverage / 测试覆盖率
- [Test Coverage Reports](reports/test-coverage/README.md) - 测试覆盖率汇总 / Test coverage summary
- [Executive Summary](reports/test-coverage/executive-summary.md) - 执行摘要 / Executive summary
- [Quick Reference](reports/test-coverage/quick-reference.md) - 快速参考 / Quick reference

#### Business Verification / 业务验证
- [API Compatibility Report](reports/business-verification/API_COMPATIBILITY_REPORT.md) - API兼容性报告 / API compatibility report
- [Business Coverage Analysis](reports/business-verification/business-coverage-analysis.md) - 业务覆盖分析 / Business coverage analysis
- [Business Verification Summary](reports/business-verification/BUSINESS_VERIFICATION_SUMMARY.md) - 业务验证总结 / Business verification summary
- [Final Verification Report](reports/business-verification/FINAL_VERIFICATION_REPORT.md) - 最终验证报告 / Final verification report

#### Optimization / 优化报告
- [Resource Cleanup](reports/optimization/resource-cleanup.md) - 资源清理 / Resource cleanup
- [Security Config Summary](reports/optimization/security-config-summary.md) - 安全配置总结 / Security config summary

---

## 🎯 Quick Links for Different Roles / 不同角色快速导航

### 新手开发者 / New Developers
1. [Quick Start Guide](getting-started/quick-start.md) - 快速开始
2. [Architecture Overview](architecture/README.md) - 了解架构
3. [Coding Standards](development/coding-standards.md) - 编码规范

### 二次开发者 / Secondary Developers
1. [Extension Points](development/extension-points.md) - 扩展点说明
2. [Common Tasks](development/common-tasks.md) - 常见开发任务
3. [API Reference](api/rest-api.md) - API参考

### 运维工程师 / DevOps Engineers
1. [Docker Deployment](deployment/docker.md) - Docker部署
2. [Monitoring Guide](operations/monitoring.md) - 监控配置
3. [Troubleshooting](operations/troubleshooting.md) - 问题排查

### 架构师 / Architects
1. [Architecture Overview](architecture/README.md) - 架构设计
2. [Migration Guide](migration/from-java-backend.md) - 迁移策略
3. [Optimization Guide](reference/optimization-guide.md) - 性能优化

---

## 📝 Documentation Standards / 文档规范

### Language Policy / 语言策略
- **核心文档**: 提供中英文双语版本 / Core documents: Bilingual (Chinese & English)
- **技术细节**: 英文为主,中文注释 / Technical details: English with Chinese comments
- **代码示例**: 注释使用中文 / Code examples: Comments in Chinese

### Maintenance / 文档维护
- 每次API变更必须更新相关文档 / Update docs for every API change
- 新功能必须包含使用示例 / New features must include usage examples
- 定期检查文档链接有效性 / Regular checks for broken links

---

## 🤝 Contributing / 贡献指南

欢迎提交文档改进建议! / Contributions to improve documentation are welcome!

1. Fork the repository
2. Create a feature branch for documentation updates
3. Follow the documentation standards above
4. Submit a pull request with clear description

---

## 📞 Support / 技术支持

- **Issues**: [GitHub Issues](https://github.com/your-org/go-backend/issues)
- **Email**: support@example.com
- **Documentation Issues**: 发现文档错误请提交Issue / Report documentation errors via Issues

---

**Last Updated**: 2025-10-07
**Documentation Version**: 1.0.0
