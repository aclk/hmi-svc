package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/internal/application/services"
	"go-backend/internal/domain/core"
	"go-backend/internal/shared/types"
	"go-backend/internal/testing/framework"
)

// UserServiceTestSuite 用户服务测试套件
type UserServiceTestSuite struct {
	framework.Suite
	userService *services.UserService
	userRepo    *MockUserRepository
	eventPub    *MockEventPublisher
	logger      *MockLogger
}

// MockUserRepository Mock用户仓储
type MockUserRepository struct {
	users    map[string]*core.User
	mockRepo framework.MockSystem
}

// NewMockUserRepository 创建Mock用户仓储
func NewMockUserRepository(mockSystem *framework.MockSystem) *MockUserRepository {
	repo := &MockUserRepository{
		users:    make(map[string]*core.User),
		mockRepo: *mockSystem,
	}
	mockSystem.RegisterMock("user_repository", repo)
	return repo
}

// Create 创建用户
func (r *MockUserRepository) Create(ctx context.Context, user *core.User) error {
	r.users[user.ID] = user
	r.mockRepo.RecordCall("Create", []interface{}{ctx, user}, []interface{}{user}, nil, 1)
	return nil
}

// GetByID 根据ID获取用户
func (r *MockUserRepository) GetByID(ctx context.Context, id string) (*core.User, error) {
	user, exists := r.users[id]
	r.mockRepo.RecordCall("GetByID", []interface{}{ctx, id}, []interface{}{user}, nil, 1)
	if !exists {
		return nil, core.ErrUserNotFound
	}
	return user, nil
}

// GetByUsername 根据用户名获取用户
func (r *MockUserRepository) GetByUsername(ctx context.Context, username string) (*core.User, error) {
	for _, user := range r.users {
		if user.Username == username {
			r.mockRepo.RecordCall("GetByUsername", []interface{}{ctx, username}, []interface{}{user}, nil, 1)
			return user, nil
		}
	}
	r.mockRepo.RecordCall("GetByUsername", []interface{}{ctx, username}, []interface{}{nil}, core.ErrUserNotFound, 1)
	return nil, core.ErrUserNotFound
}

// Update 更新用户
func (r *MockUserRepository) Update(ctx context.Context, user *core.User) error {
	if _, exists := r.users[user.ID]; !exists {
		r.mockRepo.RecordCall("Update", []interface{}{ctx, user}, []interface{}{nil}, core.ErrUserNotFound, 1)
		return core.ErrUserNotFound
	}
	r.users[user.ID] = user
	r.mockRepo.RecordCall("Update", []interface{}{ctx, user}, []interface{}{user}, nil, 1)
	return nil
}

// Delete 删除用户
func (r *MockUserRepository) Delete(ctx context.Context, id string) error {
	if _, exists := r.users[id]; !exists {
		r.mockRepo.RecordCall("Delete", []interface{}{ctx, id}, []interface{}{nil}, core.ErrUserNotFound, 1)
		return core.ErrUserNotFound
	}
	delete(r.users, id)
	r.mockRepo.RecordCall("Delete", []interface{}{ctx, id}, []interface{}{true}, nil, 1)
	return nil
}

// List 列出用户
func (r *MockUserRepository) List(ctx context.Context, offset, limit int) ([]*core.User, error) {
	var users []*core.User
	count := 0
	for _, user := range r.users {
		if count >= offset && len(users) < limit {
			users = append(users, user)
		}
		count++
	}
	r.mockRepo.RecordCall("List", []interface{}{ctx, offset, limit}, []interface{}{users}, nil, 1)
	return users, nil
}

// MockEventPublisher Mock事件发布器
type MockEventPublisher struct {
	events []types.Event
	mock   framework.MockSystem
}

// NewMockEventPublisher 创建Mock事件发布器
func NewMockEventPublisher(mockSystem *framework.MockSystem) *MockEventPublisher {
	pub := &MockEventPublisher{
		events: make([]types.Event, 0),
		mock:   *mockSystem,
	}
	mockSystem.RegisterMock("event_publisher", pub)
	return pub
}

// Publish 发布事件
func (p *MockEventPublisher) Publish(ctx context.Context, event string, data interface{}) error {
	eventObj := types.Event{
		ID:        "test-event-" + generateRandomID(),
		Type:      event,
		Data:      data,
		Timestamp: time.Now(),
	}
	p.events = append(p.events, eventObj)
	p.mock.RecordCall("Publish", []interface{}{ctx, event, data}, []interface{}{eventObj}, nil, 1)
	return nil
}

// GetEvents 获取已发布的事件
func (p *MockEventPublisher) GetEvents() []types.Event {
	return p.events
}

// ClearEvents 清空事件历史
func (p *MockEventPublisher) ClearEvents() {
	p.events = make([]types.Event, 0)
}

// MockLogger Mock日志器
type MockLogger struct {
	logs  []string
	level string
}

// NewMockLogger 创建Mock日志器
func NewMockLogger() *MockLogger {
	return &MockLogger{
		logs:  make([]string, 0),
		level: "debug",
	}
}

// Debug 记录调试日志
func (l *MockLogger) Debug(args ...interface{}) {
	l.logs = append(l.logs, "DEBUG: "+formatArgs(args...))
}

// Info 记录信息日志
func (l *MockLogger) Info(args ...interface{}) {
	l.logs = append(l.logs, "INFO: "+formatArgs(args...))
}

// Warn 记录警告日志
func (l *MockLogger) Warn(args ...interface{}) {
	l.logs = append(l.logs, "WARN: "+formatArgs(args...))
}

// Error 记录错误日志
func (l *MockLogger) Error(args ...interface{}) {
	l.logs = append(l.logs, "ERROR: "+formatArgs(args...))
}

// Fatal 记录致命错误日志
func (l *MockLogger) Fatal(args ...interface{}) {
	l.logs = append(l.logs, "FATAL: "+formatArgs(args...))
}

// WithFields 添加字段
func (l *MockLogger) WithFields(fields map[string]interface{}) types.Logger {
	return l
}

// WithContext 添加上下文
func (l *MockLogger) WithContext(ctx context.Context) types.Logger {
	return l
}

// GetLogs 获取日志记录
func (l *MockLogger) GetLogs() []string {
	return l.logs
}

// ClearLogs 清空日志记录
func (l *MockLogger) ClearLogs() {
	l.logs = make([]string, 0)
}

// HasLog 检查是否包含指定日志
func (l *MockLogger) HasLog(message string) bool {
	for _, log := range l.logs {
		if log == message {
			return true
		}
	}
	return false
}

// formatArgs 格式化参数
func formatArgs(args ...interface{}) string {
	result := ""
	for i, arg := range args {
		if i > 0 {
			result += " "
		}
		result += fmt.Sprintf("%v", arg)
	}
	return result
}

// generateRandomID 生成随机ID
func generateRandomID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// SetupSuite 设置测试套件
func (s *UserServiceTestSuite) SetupSuite() {
	s.Suite.SetupSuite()

	// 创建Mock对象
	s.userRepo = NewMockUserRepository(s.Framework.MockSystem)
	s.eventPub = NewMockEventPublisher(s.Framework.MockSystem)
	s.logger = NewMockLogger()

	// 创建用户服务
	s.userService = services.NewUserService(s.userRepo, s.eventPub, s.logger)
}

// TestUserService_CreateUser 测试创建用户
func (s *UserServiceTestSuite) TestUserService_CreateUser() {
	ctx := context.Background()

	// 准备测试数据
	req := &services.CreateUserRequest{
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "测试",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
	}

	// 执行操作
	user, err := s.userService.CreateUser(ctx, req)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotNil(s.T(), user)
	assert.Equal(s.T(), req.Username, user.Username)
	assert.Equal(s.T(), req.Email, user.Email)
	assert.Equal(s.T(), req.FirstName, user.FirstName)
	assert.Equal(s.T(), req.LastName, user.LastName)
	assert.Equal(s.T(), req.Role, user.Role)
	assert.NotEmpty(s.T(), user.ID)
	assert.False(s.T(), user.CreatedAt.IsZero())
	assert.False(s.T(), user.UpdatedAt.IsZero())

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("Create"))
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("Publish", 1))

	// 断言事件发布
	events := s.eventPub.GetEvents()
	require.Len(s.T(), events, 1)
	assert.Equal(s.T(), "user.created", events[0].Type)

	// 断言日志记录
	assert.True(s.T(), s.logger.HasLog("INFO: User created successfully"))
}

// TestUserService_CreateUser_DuplicateUsername 测试创建重复用户名的用户
func (s *UserServiceTestSuite) TestUserService_CreateUser_DuplicateUsername() {
	ctx := context.Background()

	// 先创建一个用户
	existingUser := &core.User{
		ID:        "existing-user",
		Username:  "existinguser",
		Email:     "existing@example.com",
		FirstName: "已存在",
		LastName:  "用户",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, existingUser)
	require.NoError(s.T(), err)

	// 尝试创建相同用户名的用户
	req := &services.CreateUserRequest{
		Username:  "existinguser", // 重复的用户名
		Email:     "new@example.com",
		FirstName: "新",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
	}

	// 执行操作
	user, err := s.userService.CreateUser(ctx, req)

	// 断言结果
	assert.Error(s.T(), err)
	assert.Nil(s.T(), user)
	assert.Contains(s.T(), err.Error(), "username already exists")

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("GetByUsername"))
	assert.False(s.T(), s.Framework.MockSystem.AssertMethodCalled("Create"))

	// 断言事件未发布
	events := s.eventPub.GetEvents()
	assert.Len(s.T(), events, 0)
}

// TestUserService_GetUserByID 测试根据ID获取用户
func (s *UserServiceTestSuite) TestUserService_GetUserByID() {
	ctx := context.Background()

	// 创建测试用户
	user := &core.User{
		ID:        "test-user-123",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "测试",
		LastName:  "用户",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, user)
	require.NoError(s.T(), err)

	// 执行操作
	result, err := s.userService.GetUserByID(ctx, user.ID)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotNil(s.T(), result)
	assert.Equal(s.T(), user.ID, result.ID)
	assert.Equal(s.T(), user.Username, result.Username)
	assert.Equal(s.T(), user.Email, result.Email)

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("GetByID", 1))
}

// TestUserService_GetUserByID_NotFound 测试获取不存在的用户
func (s *UserServiceTestSuite) TestUserService_GetUserByID_NotFound() {
	ctx := context.Background()

	// 执行操作
	user, err := s.userService.GetUserByID(ctx, "non-existent-id")

	// 断言结果
	assert.Error(s.T(), err)
	assert.Nil(s.T(), user)
	assert.Contains(s.T(), err.Error(), "user not found")

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("GetByID", 1))
}

// TestUserService_UpdateUser 测试更新用户
func (s *UserServiceTestSuite) TestUserService_UpdateUser() {
	ctx := context.Background()

	// 创建测试用户
	user := &core.User{
		ID:        "test-user-456",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "测试",
		LastName:  "用户",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now().Add(-24 * time.Hour),
	}
	err := s.userRepo.Create(ctx, user)
	require.NoError(s.T(), err)

	// 准备更新请求
	req := &services.UpdateUserRequest{
		FirstName: "已更新",
		LastName:  "测试用户",
		Email:     "updated@example.com",
		Role:      "manager",
		IsActive:  new(bool),
	}
	*req.IsActive = false

	// 执行操作
	updatedUser, err := s.userService.UpdateUser(ctx, user.ID, req)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotNil(s.T(), updatedUser)
	assert.Equal(s.T(), user.ID, updatedUser.ID)
	assert.Equal(s.T(), user.Username, updatedUser.Username) // 用户名不应更改
	assert.Equal(s.T(), req.FirstName, updatedUser.FirstName)
	assert.Equal(s.T(), req.LastName, updatedUser.LastName)
	assert.Equal(s.T(), req.Email, updatedUser.Email)
	assert.Equal(s.T(), req.Role, updatedUser.Role)
	assert.Equal(s.T(), *req.IsActive, updatedUser.IsActive)
	assert.True(s.T(), updatedUser.UpdatedAt.After(user.UpdatedAt))

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("GetByID", 1))
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("Update", 1))

	// 断言事件发布
	events := s.eventPub.GetEvents()
	require.Len(s.T(), events, 1)
	assert.Equal(s.T(), "user.updated", events[0].Type)
}

// TestUserService_DeleteUser 测试删除用户
func (s *UserServiceTestSuite) TestUserService_DeleteUser() {
	ctx := context.Background()

	// 创建测试用户
	user := &core.User{
		ID:        "test-user-789",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "测试",
		LastName:  "用户",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, user)
	require.NoError(s.T(), err)

	// 执行操作
	err = s.userService.DeleteUser(ctx, user.ID)

	// 断言结果
	require.NoError(s.T(), err)

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("GetByID", 1))
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("Delete", 1))

	// 断言事件发布
	events := s.eventPub.GetEvents()
	require.Len(s.T(), events, 1)
	assert.Equal(s.T(), "user.deleted", events[0].Type)

	// 验证用户已删除
	_, err = s.userRepo.GetByID(ctx, user.ID)
	assert.Error(s.T(), err)
	assert.Contains(s.T(), err.Error(), "user not found")
}

// TestUserService_ListUsers 测试列出用户
func (s *UserServiceTestSuite) TestUserService_ListUsers() {
	ctx := context.Background()

	// 创建测试用户
	users := []*core.User{
		{ID: "user1", Username: "user1", Email: "user1@example.com", FirstName: "用户1", LastName: "测试", Role: "operator", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "user2", Username: "user2", Email: "user2@example.com", FirstName: "用户2", LastName: "测试", Role: "operator", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: "user3", Username: "user3", Email: "user3@example.com", FirstName: "用户3", LastName: "测试", Role: "operator", IsActive: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	for _, user := range users {
		err := s.userRepo.Create(ctx, user)
		require.NoError(s.T(), err)
	}

	// 执行操作
	result, err := s.userService.ListUsers(ctx, 0, 10)

	// 断言结果
	require.NoError(s.T(), err)
	require.Len(s.T(), result, 3)

	// 断言仓储调用
	assert.True(s.T(), s.Framework.MockSystem.AssertMethodCalled("List", 1))

	// 测试分页
	result2, err := s.userService.ListUsers(ctx, 1, 2)
	require.NoError(s.T(), err)
	require.Len(s.T(), result2, 2)
}

// TestUserService_ValidateUserData 测试用户数据验证
func (s *UserServiceTestSuite) TestUserService_ValidateUserData() {
	testCases := []struct {
		name    string
		req     *services.CreateUserRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid user",
			req: &services.CreateUserRequest{
				Username:  "validuser",
				Email:     "valid@example.com",
				FirstName: "有效",
				LastName:  "用户",
				Password:  "password123",
				Role:      "operator",
			},
			wantErr: false,
		},
		{
			name: "empty username",
			req: &services.CreateUserRequest{
				Username:  "",
				Email:     "test@example.com",
				FirstName: "测试",
				LastName:  "用户",
				Password:  "password123",
				Role:      "operator",
			},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "invalid email",
			req: &services.CreateUserRequest{
				Username:  "testuser",
				Email:     "invalid-email",
				FirstName: "测试",
				LastName:  "用户",
				Password:  "password123",
				Role:      "operator",
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "short password",
			req: &services.CreateUserRequest{
				Username:  "testuser",
				Email:     "test@example.com",
				FirstName: "测试",
				LastName:  "用户",
				Password:  "123",
				Role:      "operator",
			},
			wantErr: true,
			errMsg:  "password must be at least 6 characters",
		},
		{
			name: "invalid role",
			req: &services.CreateUserRequest{
				Username:  "testuser",
				Email:     "test@example.com",
				FirstName: "测试",
				LastName:  "用户",
				Password:  "password123",
				Role:      "invalid_role",
			},
			wantErr: true,
			errMsg:  "invalid role",
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			// 执行操作
			user, err := s.userService.CreateUser(ctx, tc.req)

			// 断言结果
			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, user)
				assert.Contains(t, err.Error(), tc.errMsg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, user)
			}
		})
	}
}

// 运行测试套件
func TestUserServiceSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

// 运行基准测试
func BenchmarkUserService_CreateUser(b *testing.B) {
	// 创建测试框架
	opts := framework.DefaultTestOptions()
	opts.LoadFixtures = false
	fw := framework.NewTestFramework(&testing.T{}, opts)
	defer fw.Cleanup(&testing.T{})

	// 创建Mock对象
	mockSystem := framework.NewMockSystem(fw.GetTestLogger())
	userRepo := NewMockUserRepository(mockSystem)
	eventPub := NewMockEventPublisher(mockSystem)
	logger := NewMockLogger()

	// 创建用户服务
	userService := services.NewUserService(userRepo, eventPub, logger)

	// 准备测试数据
	ctx := context.Background()
	req := &services.CreateUserRequest{
		Username:  "benchmark_user",
		Email:     "benchmark@example.com",
		FirstName: "基准测试",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req.Username = fmt.Sprintf("user_%d", i)
		req.Email = fmt.Sprintf("user_%d@example.com", i)
		_, err := userService.CreateUser(ctx, req)
		if err != nil {
			b.Fatalf("Failed to create user: %v", err)
		}
	}
}