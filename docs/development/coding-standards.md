# Go Coding Standards / Go编码规范

This document defines the coding standards and best practices for the WMS Operator Go Backend project.

本文档定义了WMS Operator Go后端项目的编码标准和最佳实践。

---

## General Principles / 通用原则

### 1. Follow Official Go Style / 遵循官方Go风格

- **Effective Go**: https://go.dev/doc/effective_go
- **Go Code Review Comments**: https://go.dev/wiki/CodeReviewComments
- **Go Proverbs**: https://go-proverbs.github.io/

### 2. Simplicity and Readability / 简洁性和可读性

> "Simplicity is complicated." - Rob Pike

- Write clear, self-documenting code / 编写清晰、自文档化的代码
- Prefer simple solutions over clever ones / 简单方案优于巧妙方案
- Code should be easy to understand and maintain / 代码应易于理解和维护

### 3. Go Idioms / Go惯用法

Use Go idioms and patterns, not patterns from other languages.

使用Go惯用法和模式,而不是其他语言的模式。

---

## Code Formatting / 代码格式化

### Mandatory Tools / 强制工具

```bash
# Format code with gofmt (or goimports)
gofmt -w .
# Or use goimports (includes gofmt + import management)
goimports -w .

# Lint with golangci-lint
golangci-lint run

# Vet code
go vet ./...
```

### Editor Configuration / 编辑器配置

**VS Code (settings.json):**
```json
{
  "go.formatTool": "goimports",
  "go.lintTool": "golangci-lint",
  "editor.formatOnSave": true,
  "[go]": {
    "editor.codeActionsOnSave": {
      "source.organizeImports": true
    }
  }
}
```

---

## Naming Conventions / 命名约定

### Package Names / 包名

```go
// ✅ Good: Short, lowercase, no underscores
package user
package auth
package modbus

// ❌ Bad: Mixed case, underscores
package userController
package auth_service
package ModbusClient
```

**Rules / 规则:**
- Lowercase only / 仅小写
- Short and concise / 简短明了
- No underscores or mixed case / 无下划线或混合大小写
- Singular, not plural (usually) / 单数而非复数(通常)

### File Names / 文件名

```go
// ✅ Good: Lowercase with underscores
user_service.go
machine_controller.go
plc_client.go

// ❌ Bad: Mixed case
UserService.go
machineController.go
```

### Variable Names / 变量名

```go
// ✅ Good: camelCase, short and descriptive
user := &User{}
machineID := 42
plcClient := NewPLCClient()

// ✅ Good: Single letter for short-lived variables
for i := 0; i < 10; i++ {
    // ...
}

// ❌ Bad: Too verbose or unclear
userObjectInstanceRepresentingCurrentUser := &User{}
a := 42  // What is 'a'?
```

**Rules / 规则:**
- Use `camelCase` for unexported / 未导出使用驼峰命名
- Use `PascalCase` for exported / 导出使用帕斯卡命名
- Short names for short scopes / 短作用域用短名称
- Descriptive names for long scopes / 长作用域用描述性名称

### Function Names / 函数名

```go
// ✅ Good: Clear, verb-based
func GetUser(id int) (*User, error)
func CreateMachine(data *MachineData) error
func ValidateToken(token string) bool

// ✅ Good: Getter without "Get" prefix (Go convention)
func (u *User) Name() string
func (u *User) Email() string

// ❌ Bad: Get prefix for struct methods
func (u *User) GetName() string
```

### Constants / 常量

```go
// ✅ Good: PascalCase or ALL_CAPS for exported
const (
    MaxRetries = 3
    DefaultTimeout = 30 * time.Second
    SERVER_MODE_DEBUG = "debug"
)

// ✅ Good: camelCase for unexported
const (
    maxConnections = 100
    defaultPort = 8080
)

// ❌ Bad: Inconsistent naming
const Max_Retries = 3
const default_TIMEOUT = 30
```

### Interfaces / 接口

```go
// ✅ Good: -er suffix for single-method interfaces
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// ✅ Good: Descriptive names for multi-method interfaces
type UserRepository interface {
    Create(user *User) error
    FindByID(id int) (*User, error)
    Update(user *User) error
    Delete(id int) error
}

// ❌ Bad: "I" prefix (not Go style)
type IUserRepository interface {}
```

---

## Code Organization / 代码组织

### Import Grouping / 导入分组

```go
import (
    // Standard library (first group)
    "context"
    "fmt"
    "time"

    // Third-party packages (second group)
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"

    // Internal packages (third group)
    "go-backend/internal/models"
    "go-backend/internal/services"
    "go-backend/pkg/logger"
)
```

### Struct Organization / 结构体组织

```go
// ✅ Good: Organized structure
type User struct {
    // Exported fields first / 导出字段在前
    ID       uint   `gorm:"primaryKey" json:"id"`
    Username string `gorm:"unique;not null" json:"username"`
    Email    string `gorm:"unique;not null" json:"email"`

    // Unexported fields last / 未导出字段在后
    password string
    token    string

    // Timestamps / 时间戳
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### Function Ordering / 函数排序

```go
// 1. Exported constants / 导出常量
const MaxRetries = 3

// 2. Exported types / 导出类型
type UserService struct {
    repo UserRepository
}

// 3. Constructor / 构造函数
func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}

// 4. Public methods / 公共方法
func (s *UserService) GetUser(id int) (*User, error) {
    return s.repo.FindByID(id)
}

// 5. Private methods / 私有方法
func (s *UserService) validateUser(user *User) error {
    // validation logic
    return nil
}

// 6. Helper functions / 辅助函数
func isValidEmail(email string) bool {
    // validation logic
    return true
}
```

---

## Error Handling / 错误处理

### Error Definition / 错误定义

```go
// ✅ Good: Use errors.New for simple errors
var (
    ErrUserNotFound = errors.New("user not found")
    ErrInvalidToken = errors.New("invalid token")
)

// ✅ Good: Use fmt.Errorf for formatted errors
err := fmt.Errorf("failed to create user: %w", originalErr)

// ✅ Good: Custom error types when needed
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
```

### Error Handling Pattern / 错误处理模式

```go
// ✅ Good: Check error immediately
user, err := userService.GetUser(id)
if err != nil {
    return nil, fmt.Errorf("get user failed: %w", err)
}

// ✅ Good: Handle errors explicitly
if err := userService.CreateUser(user); err != nil {
    log.Error("failed to create user", "error", err)
    return err
}

// ❌ Bad: Ignoring errors
user, _ := userService.GetUser(id)  // Never ignore errors!

// ❌ Bad: Generic error handling
if err != nil {
    return err  // Lose context
}
```

### Error Wrapping / 错误包装

```go
// ✅ Good: Use %w to wrap errors
func (s *UserService) GetUser(id int) (*User, error) {
    user, err := s.repo.FindByID(id)
    if err != nil {
        return nil, fmt.Errorf("find user by id %d: %w", id, err)
    }
    return user, nil
}

// ✅ Good: Check wrapped errors
if errors.Is(err, ErrUserNotFound) {
    // Handle specific error
}

if errors.As(err, &validationErr) {
    // Handle validation error
}
```

---

## Comments and Documentation / 注释和文档

### Package Comments / 包注释

```go
// Package user provides user management functionality.
// It includes user authentication, authorization, and profile management.
//
// Example usage:
//     svc := user.NewService(repo)
//     user, err := svc.GetUser(1)
package user
```

### Function Comments / 函数注释

```go
// GetUser retrieves a user by ID.
// It returns an error if the user is not found or if database access fails.
//
// Example:
//     user, err := svc.GetUser(42)
//     if err != nil {
//         log.Fatal(err)
//     }
func (s *UserService) GetUser(id int) (*User, error) {
    // Implementation...
}
```

### Swagger Comments / Swagger注释

```go
// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user with the provided information
// @Tags users
// @Accept json
// @Produce json
// @Param request body CreateUserRequest true "User creation request"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/users [post]
func (c *UserController) CreateUser(ctx *gin.Context) {
    // Implementation...
}
```

### Inline Comments / 行内注释

```go
// ✅ Good: Explain why, not what
// Use buffered channel to prevent goroutine leak
ch := make(chan int, 1)

// Retry up to 3 times due to network instability
for i := 0; i < 3; i++ {
    // ...
}

// ❌ Bad: Stating the obvious
// Increment i
i++

// Create a new user
user := &User{}
```

---

## Testing Standards / 测试标准

### Test File Naming / 测试文件命名

```go
// Source file / 源文件
user_service.go

// Test file / 测试文件
user_service_test.go
```

### Table-Driven Tests / 表驱动测试

```go
func TestUserService_GetUser(t *testing.T) {
    tests := []struct {
        name    string
        userID  int
        want    *User
        wantErr bool
    }{
        {
            name:    "existing user",
            userID:  1,
            want:    &User{ID: 1, Username: "admin"},
            wantErr: false,
        },
        {
            name:    "non-existing user",
            userID:  999,
            want:    nil,
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := svc.GetUser(tt.userID)
            if (err != nil) != tt.wantErr {
                t.Errorf("GetUser() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("GetUser() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

---

## Common Patterns / 常用模式

### Context Usage / Context使用

```go
// ✅ Good: Pass context as first parameter
func (s *UserService) GetUser(ctx context.Context, id int) (*User, error) {
    // Use context for cancellation, timeouts, values
    select {
    case <-ctx.Done():
        return nil, ctx.Err()
    default:
        return s.repo.FindByID(ctx, id)
    }
}

// ❌ Bad: Don't use context.Background() in business logic
func (s *UserService) GetUser(id int) (*User, error) {
    ctx := context.Background()  // Wrong!
    return s.repo.FindByID(ctx, id)
}
```

### Dependency Injection / 依赖注入

```go
// ✅ Good: Inject dependencies via constructor
type UserService struct {
    repo   UserRepository
    logger logger.Logger
}

func NewUserService(repo UserRepository, logger logger.Logger) *UserService {
    return &UserService{
        repo:   repo,
        logger: logger,
    }
}

// ❌ Bad: Global variables
var globalRepo UserRepository

func GetUser(id int) (*User, error) {
    return globalRepo.FindByID(id)
}
```

### Resource Cleanup / 资源清理

```go
// ✅ Good: Use defer for cleanup
func ReadFile(path string) ([]byte, error) {
    f, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer f.Close()  // Always close, even if errors occur below

    return io.ReadAll(f)
}

// ✅ Good: Named return for defer access
func ProcessData() (err error) {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer func() {
        if err != nil {
            tx.Rollback()
        } else {
            err = tx.Commit()
        }
    }()

    // Process data...
    return nil
}
```

---

## Performance Best Practices / 性能最佳实践

### Avoid Allocations / 避免分配

```go
// ✅ Good: Reuse slices
buf := make([]byte, 0, 1024)
for {
    buf = buf[:0]  // Reuse existing capacity
    // Use buf...
}

// ❌ Bad: Reallocate every iteration
for {
    buf := make([]byte, 1024)
    // Use buf...
}
```

### String Building / 字符串构建

```go
// ✅ Good: Use strings.Builder for concatenation
var builder strings.Builder
for _, s := range strings {
    builder.WriteString(s)
}
result := builder.String()

// ❌ Bad: Concatenation in loop
var result string
for _, s := range strings {
    result += s  // Creates new string each time
}
```

### Goroutine Management / Goroutine管理

```go
// ✅ Good: Wait for goroutines
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        // Work...
    }(i)
}
wg.Wait()

// ❌ Bad: Goroutine leak
for i := 0; i < 10; i++ {
    go func() {
        // Work that might never finish
    }()
}
// No wait, goroutines may leak
```

---

## Security Best Practices / 安全最佳实践

### Input Validation / 输入验证

```go
// ✅ Good: Validate all inputs
func (s *UserService) CreateUser(req *CreateUserRequest) error {
    if err := req.Validate(); err != nil {
        return fmt.Errorf("invalid request: %w", err)
    }
    // Continue processing...
}

// ✅ Good: Use validator tags
type CreateUserRequest struct {
    Username string `json:"username" binding:"required,min=3,max=50"`
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}
```

### Sensitive Data / 敏感数据

```go
// ✅ Good: Don't log sensitive data
type User struct {
    ID       uint   `json:"id"`
    Username string `json:"username"`
    Password string `json:"-"`  // Exclude from JSON
}

// ✅ Good: Redact logs
logger.Info("user login", "username", user.Username)  // OK
// logger.Info("user login", "password", password)  // NEVER!

// ✅ Good: Use environment variables for secrets
jwtSecret := os.Getenv("JWT_SECRET")
if jwtSecret == "" {
    log.Fatal("JWT_SECRET not set")
}
```

---

## Linter Configuration / 代码检查配置

Create `.golangci.yml` in project root:

在项目根目录创建 `.golangci.yml`:

```yaml
linters:
  enable:
    - gofmt
    - golint
    - govet
    - errcheck
    - staticcheck
    - unused
    - gosimple
    - structcheck
    - varcheck
    - ineffassign
    - deadcode
    - typecheck
    - gosec
    - gocyclo

linters-settings:
  gocyclo:
    min-complexity: 15
  govet:
    check-shadowing: true
  golint:
    min-confidence: 0.8

issues:
  exclude-rules:
    - path: _test\.go
      linters:
        - gocyclo
        - errcheck
```

---

## Summary Checklist / 总结检查清单

Before submitting code / 提交代码前:

- [ ] Run `gofmt` or `goimports` / 运行代码格式化
- [ ] Run `go vet ./...` / 运行代码检查
- [ ] Run `golangci-lint run` / 运行Linter
- [ ] All tests pass: `go test ./...` / 所有测试通过
- [ ] Code coverage adequate / 代码覆盖率充足
- [ ] No commented-out code / 无注释代码
- [ ] Swagger docs updated / Swagger文档已更新
- [ ] README updated if needed / 如需要已更新README

---

**Last Updated**: 2025-10-07
**Version**: 1.0.0
