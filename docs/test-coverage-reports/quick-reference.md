# 🚀 测试覆盖率优化快速参考卡

## 📊 当前状态一览

```
当前覆盖率: 64.3%  →  目标: 99.5%  (剩余35.2个百分点)
已测试方法: 355    →  目标: 2500+  (需新增616个测试)
```

---

## ⏱️ 时间投入 vs 收益对照表

| 阶段 | 时间 | 测试数 | 覆盖率提升 | 累计覆盖率 | ROI | 难度 |
|------|------|--------|------------|------------|-----|------|
| **阶段5** | 1-2天 | +54 | +7.7% | 72% | ⭐⭐⭐⭐⭐ | ⚡ 简单 |
| **阶段6** | 3-4天 | +93 | +10% | 82% | ⭐⭐⭐⭐⭐ | 🔧 中等 |
| **阶段7** | 3-4天 | +99 | +8% | 90% | ⭐⭐⭐⭐ | 💡 复杂 |
| **阶段8** | 3-4天 | +240 | +6% | 96% | ⭐⭐⭐⭐ | ⚡ 简单 |
| **阶段9** | 2-3天 | +130 | +3.5% | 99.5% | ⭐⭐⭐ | 🔍 精细 |

**总计**: 12-17天，616个测试，35.2%提升

---

## 🎯 阶段5：立即开始（最高ROI）

### 📈 目标：64.3% → 72% (+7.7%)

### ✅ 任务A：80-99%方法优化（30个测试，1天）

**Top 10优先级**:
1. `ChangePassword` 94.7% → 100% (1个测试)
2. `ResetPassword` 94.1% → 100% (1个测试)
3. `ProcessInbound` 96.7% → 100% (1个测试)
4. `ProcessOutbound` 92.9% → 100% (2个测试)
5. `CallTray` 92.9% → 100% (2个测试)
6. `GetAlarmStatistics` 92.3% → 100% (2个测试)
7. `ListMachines` 93.3% → 100% (2个测试)
8. `GrantTrayPermission` 90.9% → 100% (3个测试)
9. `ListUsers` 91.3% → 100% (3个测试)
10. `UpdateTag` 82.6% → 100% (4个测试)

**成功模式**:
```go
// 每个方法3个测试 = 100%覆盖
TestService_Method_Success
TestService_Method_NotFound
TestService_Method_DatabaseError
```

### ✅ 任务B：60-79%方法优化（24个测试，1天）

**Top 7优先级**:
1. `GetReadiness` 63.6% → 90% (4个测试)
2. `IsHealthy` 75.0% → 90% (3个测试)
3. `GetTrayStats` 77.8% → 90% (3个测试)
4. `GetTrayStatsByID` 77.8% → 90% (3个测试)
5. `UpdateTrayPosition` 72.7% → 85% (4个测试)
6. `BatchUpdatePositions` 71.4% → 85% (4个测试)
7. `getExportLocation` 75.0% → 90% (3个测试)

---

## 🔌 阶段6：硬件服务突破

### 📈 目标：72% → 82% (+10%)

### ⚡ 核心任务

**1. MultiDeviceService（41个0%方法，35个测试）**

Mock架构:
```go
MockPLCClientFactory
MockLaserController
MockLEDController
MockGratingController
```

测试覆盖:
- RegisterVLMDevice: 5个测试
- ControlLaser: 6个测试
- ControlLED: 6个测试
- ControlGrating: 6个测试
- HeartbeatManager: 4个测试
- SyncScheduler: 4个测试
- Start/Stop: 4个测试

**2. GormTrayStore（30个0%方法，30个测试）**

测试策略: **SQLite内存数据库**

```go
func setupTestDB(t *testing.T) *gorm.DB {
    db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    db.AutoMigrate(&entity.Tray{}, &entity.TrayPosition{})
    return db
}
```

每个方法3个测试:
- Success
- NotFound/Error
- DatabaseError

---

## 💡 阶段7-9：Domain层与最后冲刺

### 阶段7：Domain Services（82% → 90%）
- TaskService: 38个测试
- WorkflowService: 25个测试
- OperatorService: 18个测试
- 其他: 18个测试

### 阶段8：Infrastructure（90% → 96%）
- Entity层: 100个测试
- Repository: 50个测试
- HTTP Handlers: 50个测试
- Cache等: 40个测试

### 阶段9：最后冲刺（96% → 99.5%）
- 边界条件: 100个测试
- E2E测试: 30个测试

---

## 🛠️ 工具与命令

### 快速分析
```bash
# 运行覆盖率分析脚本
./scripts/coverage_analysis.sh

# 查看优化清单
cat coverage_to_optimize.txt

# 运行特定包测试
go test -cover ./internal/application/services/... -v
```

### Mock生成
```bash
# 安装mockery
go install github.com/vektra/mockery/v2@latest

# 生成Mock
mockery --name=PLCClientFactory --dir=internal/application/services --output=internal/testing/mocks/application
```

### 测试运行
```bash
# 单元测试（快速）
make test-unit

# 集成测试
make test-integration

# 完整测试+覆盖率
make test-coverage
```

---

## 📋 每日检查清单

### 阶段5 - Day 1
- [ ] 运行 `./scripts/coverage_analysis.sh`
- [ ] 优化Top 5的80-99%方法
- [ ] 验证覆盖率提升≥3%
- [ ] 提交代码

### 阶段5 - Day 2
- [ ] 完成剩余80-99%方法
- [ ] 优化60-79%方法
- [ ] 验证覆盖率≥72%
- [ ] 更新文档

### 阶段6 - Day 1
- [ ] 创建Mock架构
- [ ] 搭建测试辅助函数
- [ ] 开始MultiDeviceService测试

### 阶段6 - Day 2-3
- [ ] 完成MultiDeviceService
- [ ] 完成GormTrayStore
- [ ] 验证覆盖率≥82%

---

## 🎓 测试模式速查

### 1. 成功模式（100%覆盖）
```go
// 3个测试 = 100%
func TestService_Method_Success(t *testing.T) { /* ... */ }
func TestService_Method_NotFound(t *testing.T) { /* ... */ }
func TestService_Method_DatabaseError(t *testing.T) { /* ... */ }
```

### 2. 批量操作模式
```go
// 使用mock.MatchedBy区分调用
mockRepo.On("Update", ctx, mock.MatchedBy(func(a *entity.Alarm) bool {
    return a.ID == 1  // 成功
})).Return(nil)

mockRepo.On("Update", ctx, mock.MatchedBy(func(a *entity.Alarm) bool {
    return a.ID == 3  // 失败
})).Return(errors.New("update failed"))
```

### 3. SQLite内存数据库
```go
func setupTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    require.NoError(t, err)
    db.AutoMigrate(&entity.Tray{})
    t.Cleanup(func() { sqlDB, _ := db.DB(); sqlDB.Close() })
    return db
}
```

### 4. HTTP集成测试
```go
func TestHandler_Create(t *testing.T) {
    router := setupTestRouter()
    req := httptest.NewRequest("POST", "/api/resource", body)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    assert.Equal(t, http.StatusCreated, w.Code)
}
```

---

## 🚨 常见陷阱

1. ❌ **Mock未匹配** → 使用 `mock.MatchedBy` 精确区分
2. ❌ **数据库未清理** → 使用 `t.Cleanup()` 确保清理
3. ❌ **并发测试不稳定** → 使用 `sync.WaitGroup` 同步
4. ❌ **Nil指针恐慌** → 所有外部依赖检查nil
5. ❌ **测试顺序依赖** → 每个测试独立setup/teardown

---

## 📈 进度追踪

### 周报模板
```markdown
## 本周进度
- 阶段X完成度: Y%
- 新增测试: Z个
- 覆盖率提升: +W%
- 当前覆盖率: V%

## 下周计划
- 阶段X任务1
- 阶段X任务2

## 遇到的问题
- 问题描述
- 解决方案
```

---

## 🏆 里程碑奖励

- ✅ **72%覆盖率** (阶段5完成) → 🎉 快速胜利！
- ✅ **82%覆盖率** (阶段6完成) → 🎉 硬件服务突破！
- ✅ **90%覆盖率** (阶段7完成) → 🎉 Domain层攻克！
- ✅ **96%覆盖率** (阶段8完成) → 🎉 接近完美！
- ✅ **99.5%覆盖率** (阶段9完成) → 🏆 传奇成就！

---

## 📞 快速帮助

### 问题排查
1. 测试失败 → 检查Mock预期设置
2. 覆盖率未提升 → 运行 `go test -cover -v` 查看详情
3. 数据库错误 → 检查AutoMigrate是否执行

### 文档链接
- 详细方案: `docs/test-coverage-reports/optimization-strategy-99.5.md`
- 历史报告: `docs/test-coverage-reports/session-2025-10-05-complete.md`
- 架构文档: `docs/architecture/README.md`

---

**版本**: v1.0
**更新**: 2025-10-06
**下次更新**: 每完成一个阶段

**Let's achieve 99.5% coverage! 🚀**
