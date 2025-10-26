package database

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"go-backend/internal/domain/core"
	"go-backend/internal/infrastructure/persistence/gorm"
	"go-backend/internal/testing/framework"
)

// UserRepositoryIntegrationTestSuite 用户仓储集成测试套件
type UserRepositoryIntegrationTestSuite struct {
	framework.Suite
	userRepo core.UserRepository
	db       *gorm.DB
}

// SetupSuite 设置测试套件
func (s *UserRepositoryIntegrationTestSuite) SetupSuite() {
	// 配置测试选项
	opts := framework.DefaultTestOptions()
	opts.UseInMemoryDB = true
	opts.AutoMigrate = true
	opts.LoadFixtures = false

	s.Suite.SetupSuite()
	s.db = s.Framework.GetTestDB()
	s.userRepo = gorm.NewUserRepository(s.db)

	// 自动迁移用户表
	err := s.db.AutoMigrate(&core.User{})
	require.NoError(s.T(), err, "Failed to migrate user table")
}

// TearDownSuite 清理测试套件
func (s *UserRepositoryIntegrationTestSuite) TearDownSuite() {
	s.Suite.TearDownSuite()
}

// TestUserRepository_Create 测试创建用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Create() {
	ctx := context.Background()

	// 准备测试数据
	user := &core.User{
		ID:        "test-user-001",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "测试",
		LastName:  "用户",
		Password:  "hashed_password",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 执行操作
	err := s.userRepo.Create(ctx, user)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), user.ID)

	// 验证数据库中的数据
	var savedUser core.User
	err = s.db.First(&savedUser, "id = ?", user.ID).Error
	require.NoError(s.T(), err)

	assert.Equal(s.T(), user.Username, savedUser.Username)
	assert.Equal(s.T(), user.Email, savedUser.Email)
	assert.Equal(s.T(), user.FirstName, savedUser.FirstName)
	assert.Equal(s.T(), user.LastName, savedUser.LastName)
	assert.Equal(s.T(), user.Role, savedUser.Role)
	assert.Equal(s.T(), user.IsActive, savedUser.IsActive)
}

// TestUserRepository_Create_DuplicateUsername 测试创建重复用户名
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Create_DuplicateUsername() {
	ctx := context.Background()

	// 创建第一个用户
	user1 := &core.User{
		ID:        "user-001",
		Username:  "duplicate_user",
		Email:     "user1@example.com",
		FirstName: "用户1",
		LastName:  "测试",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, user1)
	require.NoError(s.T(), err)

	// 尝试创建第二个用户（相同用户名）
	user2 := &core.User{
		ID:        "user-002",
		Username:  "duplicate_user", // 重复用户名
		Email:     "user2@example.com",
		FirstName: "用户2",
		LastName:  "测试",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 执行操作
	err = s.userRepo.Create(ctx, user2)

	// 断言结果
	// 注意：实际的唯一约束错误取决于数据库配置
	// 这里我们假设用户名有唯一约束
	assert.Error(s.T(), err)
}

// TestUserRepository_GetByID 测试根据ID获取用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_GetByID() {
	ctx := context.Background()

	// 创建测试用户
	originalUser := &core.User{
		ID:        "test-user-002",
		Username:  "getbyid_user",
		Email:     "getbyid@example.com",
		FirstName: "获取",
		LastName:  "用户",
		Password:  "password123",
		Role:      "manager",
		IsActive:  true,
		CreatedAt: time.Now().Add(-1 * time.Hour),
		UpdatedAt: time.Now().Add(-1 * time.Hour),
	}
	err := s.userRepo.Create(ctx, originalUser)
	require.NoError(s.T(), err)

	// 执行操作
	retrievedUser, err := s.userRepo.GetByID(ctx, originalUser.ID)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotNil(s.T(), retrievedUser)

	assert.Equal(s.T(), originalUser.ID, retrievedUser.ID)
	assert.Equal(s.T(), originalUser.Username, retrievedUser.Username)
	assert.Equal(s.T(), originalUser.Email, retrievedUser.Email)
	assert.Equal(s.T(), originalUser.FirstName, retrievedUser.FirstName)
	assert.Equal(s.T(), originalUser.LastName, retrievedUser.LastName)
	assert.Equal(s.T(), originalUser.Role, retrievedUser.Role)
	assert.Equal(s.T(), originalUser.IsActive, retrievedUser.IsActive)
	assert.WithinDuration(s.T(), originalUser.CreatedAt, retrievedUser.CreatedAt, time.Second)
	assert.WithinDuration(s.T(), originalUser.UpdatedAt, retrievedUser.UpdatedAt, time.Second)
}

// TestUserRepository_GetByID_NotFound 测试获取不存在的用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_GetByID_NotFound() {
	ctx := context.Background()

	// 执行操作
	user, err := s.userRepo.GetByID(ctx, "non-existent-id")

	// 断言结果
	assert.Error(s.T(), err)
	assert.Nil(s.T(), user)
	assert.Equal(s.T(), core.ErrUserNotFound, err)
}

// TestUserRepository_GetByUsername 测试根据用户名获取用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_GetByUsername() {
	ctx := context.Background()

	// 创建测试用户
	originalUser := &core.User{
		ID:        "test-user-003",
		Username:  "getbyuser_user",
		Email:     "getbyuser@example.com",
		FirstName: "用户名",
		LastName:  "获取",
		Password:  "password123",
		Role:      "supervisor",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, originalUser)
	require.NoError(s.T(), err)

	// 执行操作
	retrievedUser, err := s.userRepo.GetByUsername(ctx, originalUser.Username)

	// 断言结果
	require.NoError(s.T(), err)
	require.NotNil(s.T(), retrievedUser)

	assert.Equal(s.T(), originalUser.ID, retrievedUser.ID)
	assert.Equal(s.T(), originalUser.Username, retrievedUser.Username)
	assert.Equal(s.T(), originalUser.Email, retrievedUser.Email)
}

// TestUserRepository_GetByUsername_NotFound 测试获取不存在的用户名
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_GetByUsername_NotFound() {
	ctx := context.Background()

	// 执行操作
	user, err := s.userRepo.GetByUsername(ctx, "non-existent-username")

	// 断言结果
	assert.Error(s.T(), err)
	assert.Nil(s.T(), user)
	assert.Equal(s.T(), core.ErrUserNotFound, err)
}

// TestUserRepository_Update 测试更新用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Update() {
	ctx := context.Background()

	// 创建测试用户
	originalUser := &core.User{
		ID:        "test-user-004",
		Username:  "update_user",
		Email:     "update@example.com",
		FirstName: "原始",
		LastName:  "用户",
		Password:  "old_password",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now().Add(-2 * time.Hour),
		UpdatedAt: time.Now().Add(-2 * time.Hour),
	}
	err := s.userRepo.Create(ctx, originalUser)
	require.NoError(s.T(), err)

	// 等待一段时间确保UpdatedAt时间不同
	time.Sleep(10 * time.Millisecond)

	// 修改用户数据
	originalUser.FirstName = "已更新"
	originalUser.LastName = "测试用户"
	originalUser.Email = "updated@example.com"
	originalUser.Role = "manager"
	originalUser.IsActive = false
	originalUser.UpdatedAt = time.Now()

	// 执行操作
	err = s.userRepo.Update(ctx, originalUser)

	// 断言结果
	require.NoError(s.T(), err)

	// 验证数据库中的数据
	var updatedUser core.User
	err = s.db.First(&updatedUser, "id = ?", originalUser.ID).Error
	require.NoError(s.T(), err)

	assert.Equal(s.T(), originalUser.ID, updatedUser.ID)
	assert.Equal(s.T(), originalUser.Username, updatedUser.Username) // 用户名未改变
	assert.Equal(s.T(), "已更新", updatedUser.FirstName)
	assert.Equal(s.T(), "测试用户", updatedUser.LastName)
	assert.Equal(s.T(), "updated@example.com", updatedUser.Email)
	assert.Equal(s.T(), "manager", updatedUser.Role)
	assert.Equal(s.T(), false, updatedUser.IsActive)
	assert.True(s.T(), updatedUser.UpdatedAt.After(originalUser.CreatedAt))
}

// TestUserRepository_Update_NotFound 测试更新不存在的用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Update_NotFound() {
	ctx := context.Background()

	// 创建一个用户对象（但不保存到数据库）
	user := &core.User{
		ID:        "non-existent-user",
		Username:  "nonexistent",
		Email:     "nonexistent@example.com",
		FirstName: "不存在",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 执行操作
	err := s.userRepo.Update(ctx, user)

	// 断言结果
	assert.Error(s.T(), err)
	assert.Equal(s.T(), core.ErrUserNotFound, err)
}

// TestUserRepository_Delete 测试删除用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Delete() {
	ctx := context.Background()

	// 创建测试用户
	user := &core.User{
		ID:        "test-user-005",
		Username:  "delete_user",
		Email:     "delete@example.com",
		FirstName: "删除",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	err := s.userRepo.Create(ctx, user)
	require.NoError(s.T(), err)

	// 验证用户存在
	var existsUser core.User
	err = s.db.First(&existsUser, "id = ?", user.ID).Error
	require.NoError(s.T(), err)

	// 执行操作
	err = s.userRepo.Delete(ctx, user.ID)

	// 断言结果
	require.NoError(s.T(), err)

	// 验证用户已被删除
	var deletedUser core.User
	err = s.db.First(&deletedUser, "id = ?", user.ID).Error
	assert.Error(s.T(), err)
	assert.Equal(s.T(), gorm.ErrRecordNotFound, err)
}

// TestUserRepository_Delete_NotFound 测试删除不存在的用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_Delete_NotFound() {
	ctx := context.Background()

	// 执行操作
	err := s.userRepo.Delete(ctx, "non-existent-id")

	// 断言结果
	assert.Error(s.T(), err)
	assert.Equal(s.T(), core.ErrUserNotFound, err)
}

// TestUserRepository_List 测试列出用户
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_List() {
	ctx := context.Background()

	// 清理现有数据
	s.db.Exec("DELETE FROM users")

	// 创建测试用户
	users := make([]*core.User, 10)
	for i := 0; i < 10; i++ {
		users[i] = &core.User{
			ID:        fmt.Sprintf("list-user-%03d", i+1),
			Username:  fmt.Sprintf("listuser%d", i+1),
			Email:     fmt.Sprintf("listuser%d@example.com", i+1),
			FirstName: fmt.Sprintf("用户%d", i+1),
			LastName:  "列表",
			Password:  "password123",
			Role:      "operator",
			IsActive:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		err := s.userRepo.Create(ctx, users[i])
		require.NoError(s.T(), err)
	}

	// 测试获取所有用户（无分页）
	allUsers, err := s.userRepo.List(ctx, 0, 20)
	require.NoError(s.T(), err)
	assert.Len(s.T(), allUsers, 10)

	// 测试分页
	// 第一页：获取前5个用户
	page1Users, err := s.userRepo.List(ctx, 0, 5)
	require.NoError(s.T(), err)
	assert.Len(s.T(), page1Users, 5)

	// 第二页：获取后5个用户
	page2Users, err := s.userRepo.List(ctx, 5, 5)
	require.NoError(s.T(), err)
	assert.Len(s.T(), page2Users, 5)

	// 验证分页结果不重复
	page1IDs := make(map[string]bool)
	for _, user := range page1Users {
		page1IDs[user.ID] = true
	}

	for _, user := range page2Users {
		assert.False(s.T(), page1IDs[user.ID], "Pagination results should not overlap")
	}

	// 测试超出范围的分页
	outOfRangeUsers, err := s.userRepo.List(ctx, 20, 5)
	require.NoError(s.T(), err)
	assert.Len(s.T(), outOfRangeUsers, 0)
}

// TestUserRepository_List_Empty 测试列出空用户列表
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_List_Empty() {
	ctx := context.Background()

	// 清理所有数据
	s.db.Exec("DELETE FROM users")

	// 执行操作
	users, err := s.userRepo.List(ctx, 0, 10)

	// 断言结果
	require.NoError(s.T(), err)
	assert.Len(s.T(), users, 0)
}

// TestUserRepository_ConcurrentOperations 测试并发操作
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_ConcurrentOperations() {
	ctx := context.Background()

	// 并发创建用户
	userCount := 50
	users := make([]*core.User, userCount)

	// 创建WaitGroup等待所有goroutine完成
	done := make(chan error, userCount)

	for i := 0; i < userCount; i++ {
		go func(index int) {
			user := &core.User{
				ID:        fmt.Sprintf("concurrent-user-%03d", index),
				Username:  fmt.Sprintf("concurrentuser%d", index),
				Email:     fmt.Sprintf("concurrent%d@example.com", index),
				FirstName: fmt.Sprintf("并发%d", index),
				LastName:  "用户",
				Password:  "password123",
				Role:      "operator",
				IsActive:  true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			err := s.userRepo.Create(ctx, user)
			if err != nil {
				done <- err
				return
			}
			users[index] = user
			done <- nil
		}(i)
	}

	// 等待所有操作完成
	for i := 0; i < userCount; i++ {
		err := <-done
		require.NoError(s.T(), err)
	}

	// 验证所有用户都已创建
	for _, user := range users {
		retrievedUser, err := s.userRepo.GetByID(ctx, user.ID)
		require.NoError(s.T(), err)
		assert.Equal(s.T(), user.Username, retrievedUser.Username)
	}

	// 验证数据库中的用户数量
	var count int64
	err := s.db.Model(&core.User{}).Count(&count).Error
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int64(userCount), count)
}

// TestUserRepository_TransactionConsistency 测试事务一致性
func (s *UserRepositoryIntegrationTestSuite) TestUserRepository_TransactionConsistency() {
	ctx := context.Background()

	// 开始事务
	tx := s.db.Begin()
	defer tx.Rollback()

	// 在事务中创建用户
	user := &core.User{
		ID:        "transaction-user",
		Username:  "transaction_user",
		Email:     "transaction@example.com",
		FirstName: "事务",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// 在事务中创建用户（使用事务DB）
	userRepo := gorm.NewUserRepository(tx)
	err := userRepo.Create(ctx, user)
	require.NoError(s.T(), err)

	// 在事务中应该能找到用户
	retrievedUser, err := userRepo.GetByID(ctx, user.ID)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), retrievedUser)

	// 在原始连接中应该找不到用户（事务未提交）
	_, err = s.userRepo.GetByID(ctx, user.ID)
	assert.Error(s.T(), err)
	assert.Equal(s.T(), core.ErrUserNotFound, err)

	// 提交事务
	err = tx.Commit().Error
	require.NoError(s.T(), err)

	// 提交后应该能找到用户
	retrievedUser, err = s.userRepo.GetByID(ctx, user.ID)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), user.Username, retrievedUser.Username)
}

// 运行测试套件
func TestUserRepositoryIntegrationSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryIntegrationTestSuite))
}

// 基准测试
func BenchmarkUserRepository_Create(b *testing.B) {
	opts := framework.DefaultTestOptions()
	opts.UseInMemoryDB = true
	opts.AutoMigrate = true
	opts.LoadFixtures = false

	fw := framework.NewTestFramework(&testing.T{}, opts)
	defer fw.Cleanup(&testing.T{})

	db := fw.GetTestDB()
	userRepo := gorm.NewUserRepository(db)

	// 自动迁移表
	err := db.AutoMigrate(&core.User{})
	if err != nil {
		b.Fatalf("Failed to migrate user table: %v", err)
	}

	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		user := &core.User{
			ID:        fmt.Sprintf("bench-user-%d", i),
			Username:  fmt.Sprintf("benchuser%d", i),
			Email:     fmt.Sprintf("bench%d@example.com", i),
			FirstName: "基准",
			LastName:  "用户",
			Password:  "password123",
			Role:      "operator",
			IsActive:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := userRepo.Create(ctx, user); err != nil {
			b.Fatalf("Failed to create user: %v", err)
		}
	}
}

func BenchmarkUserRepository_GetByID(b *testing.B) {
	opts := framework.DefaultTestOptions()
	opts.UseInMemoryDB = true
	opts.AutoMigrate = true
	opts.LoadFixtures = false

	fw := framework.NewTestFramework(&testing.T{}, opts)
	defer fw.Cleanup(&testing.T{})

	db := fw.GetTestDB()
	userRepo := gorm.NewUserRepository(db)

	// 自动迁移表
	err := db.AutoMigrate(&core.User{})
	if err != nil {
		b.Fatalf("Failed to migrate user table: %v", err)
	}

	// 预先创建测试数据
	ctx := context.Background()
	testUser := &core.User{
		ID:        "benchmark-user",
		Username:  "benchmark_user",
		Email:     "benchmark@example.com",
		FirstName: "基准",
		LastName:  "用户",
		Password:  "password123",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = userRepo.Create(ctx, testUser)
	if err != nil {
		b.Fatalf("Failed to create test user: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := userRepo.GetByID(ctx, testUser.ID)
		if err != nil {
			b.Fatalf("Failed to get user: %v", err)
		}
	}
}