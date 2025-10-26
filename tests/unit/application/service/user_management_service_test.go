//go:build unit
// +build unit

package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"go-backend/internal/application/service"
	"go-backend/internal/domain/auth/entity"
	"go-backend/internal/shared/types"
	"go-backend/internal/testing/framework"
	"go-backend/internal/testing/mocks"
)

// UserManagementServiceTestSuite 用户管理服务测试套件
type UserManagementServiceTestSuite struct {
	framework.TestSuite

	// Mocks
	userRepo          *mocks.MockUserRepository
	authService       *mocks.MockAuthService
	eventPublisher    *mocks.MockEventPublisher
	transactionManager *mocks.MockTransactionManager

	// Service under test
	userService *service.UserManagementService
}

// SetupSuite 设置测试套件
func (suite *UserManagementServiceTestSuite) SetupSuite() {
	suite.Framework = framework.NewTestFramework(suite.T(), &framework.TestOptions{
		UseInMemoryDB:    false, // 使用Mock而不是真实数据库
		EnableWebSocket:  false,
		EnablePLCMock:    false,
	})

	// 初始化Mocks
	suite.userRepo = &mocks.MockUserRepository{}
	suite.authService = &mocks.MockAuthService{}
	suite.eventPublisher = &mocks.MockEventPublisher{}
	suite.transactionManager = &mocks.MockTransactionManager{}

	// 创建服务实例
	suite.userService = service.NewUserManagementService(
		suite.userRepo,
		suite.authService,
		suite.eventPublisher,
		suite.transactionManager,
		suite.Framework.Logger,
	)
}

// SetupTest 设置每个测试
func (suite *UserManagementServiceTestSuite) SetupTest() {
	// 重置所有Mock
	suite.userRepo.ExpectedCalls = nil
	suite.authService.ExpectedCalls = nil
	suite.eventPublisher.ExpectedCalls = nil
	suite.transactionManager.ExpectedCalls = nil

	// 设置默认期望
	suite.setupDefaultExpectations()
}

// setupDefaultExpectations 设置默认期望
func (suite *UserManagementServiceTestSuite) setupDefaultExpectations() {
	// 默认事务期望
	suite.transactionManager.On("Execute", mock.Anything, mock.Anything).Return(nil)

	// 默认事件发布期望
	suite.eventPublisher.On("Publish", mock.Anything, mock.Anything).Return(nil)
}

// TestCreateUser 测试创建用户
func (suite *UserManagementServiceTestSuite) TestCreateUser() {
	ctx := context.Background()

	tests := []struct {
		name          string
		input         service.CreateUserCommand
		setupMocks    func()
		expectError   bool
		expectedError string
		validate      func(*service.UserDTO)
	}{
		{
			name: "ValidUserCreation",
			input: service.CreateUserCommand{
				Username:  "testuser",
				Email:     "test@example.com",
				Password:  "SecurePassword123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks: func() {
				// 检查用户名是否已存在
				suite.userRepo.On("ExistsByUsername", ctx, "testuser").Return(false, nil)
				suite.userRepo.On("ExistsByEmail", ctx, "test@example.com").Return(false, nil)

				// 创建用户
				suite.userRepo.On("Create", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

				// 密码哈希
				suite.authService.On("HashPassword", "SecurePassword123!").Return("hashed_password", nil)
			},
			expectError: false,
			validate: func(user *service.UserDTO) {
				assert.Equal(suite.T(), "testuser", user.Username)
				assert.Equal(suite.T(), "test@example.com", user.Email)
				assert.Equal(suite.T(), "Test", user.FirstName)
				assert.Equal(suite.T(), "User", user.LastName)
				assert.Equal(suite.T(), "operator", user.Role)
				assert.False(user.IsLocked)
				assert.True(user.IsActive)
			},
		},
		{
			name: "DuplicateUsername",
			input: service.CreateUserCommand{
				Username:  "existinguser",
				Email:     "new@example.com",
				Password:  "SecurePassword123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks: func() {
				suite.userRepo.On("ExistsByUsername", ctx, "existinguser").Return(true, nil)
			},
			expectError:   true,
			expectedError: "username already exists",
		},
		{
			name: "DuplicateEmail",
			input: service.CreateUserCommand{
				Username:  "newuser",
				Email:     "existing@example.com",
				Password:  "SecurePassword123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks: func() {
				suite.userRepo.On("ExistsByUsername", ctx, "newuser").Return(false, nil)
				suite.userRepo.On("ExistsByEmail", ctx, "existing@example.com").Return(true, nil)
			},
			expectError:   true,
			expectedError: "email already exists",
		},
		{
			name: "RepositoryError",
			input: service.CreateUserCommand{
				Username:  "testuser",
				Email:     "test@example.com",
				Password:  "SecurePassword123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks: func() {
				suite.userRepo.On("ExistsByUsername", ctx, "testuser").Return(false, errors.New("database error"))
			},
			expectError:   true,
			expectedError: "database error",
		},
		{
			name: "InvalidPassword",
			input: service.CreateUserCommand{
				Username:  "testuser",
				Email:     "test@example.com",
				Password:  "123", // Too weak
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks:    func() {}, // No mocks needed as validation fails early
			expectError:   true,
			expectedError: "password does not meet security requirements",
		},
		{
			name: "InvalidEmail",
			input: service.CreateUserCommand{
				Username:  "testuser",
				Email:     "invalid-email",
				Password:  "SecurePassword123!",
				FirstName: "Test",
				LastName:  "User",
				Role:      "operator",
			},
			setupMocks:    func() {},
			expectError:   true,
			expectedError: "invalid email format",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// 设置Mock期望
			tt.setupMocks()

			// 执行测试
			result, err := suite.userService.CreateUser(ctx, tt.input)

			// 验证结果
			if tt.expectError {
				suite.Error(err)
				if tt.expectedError != "" {
					assert.Contains(suite.T(), err.Error(), tt.expectedError)
				}
				assert.Nil(suite.T(), result)
			} else {
				suite.NoError(err)
				assert.NotNil(suite.T(), result)
				if tt.validate != nil {
					tt.validate(result)
				}
			}

			// 验证所有Mock期望都被满足
			suite.userRepo.AssertExpectations(suite.T())
			suite.authService.AssertExpectations(suite.T())
			suite.eventPublisher.AssertExpectations(suite.T())
			suite.transactionManager.AssertExpectations(suite.T())
		})
	}
}

// TestAuthenticateUser 测试用户认证
func (suite *UserManagementServiceTestSuite) TestAuthenticateUser() {
	ctx := context.Background()

	// 创建测试用户
	testUser := &entity.User{
		ID:        "user123",
		Username:  "testuser",
		Email:     "test@example.com",
		Password:  "$2a$10$hashed_password_here", // 模拟哈希密码
		FirstName: "Test",
		LastName:  "User",
		Role:      "operator",
		IsActive:  true,
		IsLocked:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name          string
		input         service.AuthenticateCommand
		setupMocks    func()
		expectError   bool
		expectedError string
		validateToken bool
	}{
		{
			name: "ValidAuthentication",
			input: service.AuthenticateCommand{
				Username: "testuser",
				Password: "correct_password",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "correct_password", testUser.Password).Return(true)
				suite.authService.On("GenerateToken", mock.AnythingOfType("service.TokenClaims")).Return("jwt_token_here", nil)
			},
			expectError:   false,
			validateToken: true,
		},
		{
			name: "UserNotFound",
			input: service.AuthenticateCommand{
				Username: "nonexistent",
				Password: "password",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByUsername", ctx, "nonexistent").Return(nil, errors.New("user not found"))
			},
			expectError:   true,
			expectedError: "invalid credentials",
		},
		{
			name: "IncorrectPassword",
			input: service.AuthenticateCommand{
				Username: "testuser",
				Password: "wrong_password",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "wrong_password", testUser.Password).Return(false)
			},
			expectError:   true,
			expectedError: "invalid credentials",
		},
		{
			name: "InactiveUser",
			input: service.AuthenticateCommand{
				Username: "testuser",
				Password: "correct_password",
			},
			setupMocks: func() {
				inactiveUser := *testUser
				inactiveUser.IsActive = false

				suite.userRepo.On("FindByUsername", ctx, "testuser").Return(&inactiveUser, nil)
				suite.authService.On("VerifyPassword", "correct_password", inactiveUser.Password).Return(true)
			},
			expectError:   true,
			expectedError: "account is inactive",
		},
		{
			name: "LockedUser",
			input: service.AuthenticateCommand{
				Username: "testuser",
				Password: "correct_password",
			},
			setupMocks: func() {
				lockedUser := *testUser
				lockedUser.IsLocked = true

				suite.userRepo.On("FindByUsername", ctx, "testuser").Return(&lockedUser, nil)
				suite.authService.On("VerifyPassword", "correct_password", lockedUser.Password).Return(true)
			},
			expectError:   true,
			expectedError: "account is locked",
		},
		{
			name: "TokenGenerationFailed",
			input: service.AuthenticateCommand{
				Username: "testuser",
				Password: "correct_password",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByUsername", ctx, "testuser").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "correct_password", testUser.Password).Return(true)
				suite.authService.On("GenerateToken", mock.AnythingOfType("service.TokenClaims")).Return("", errors.New("token generation failed"))
			},
			expectError:   true,
			expectedError: "token generation failed",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// 设置Mock期望
			tt.setupMocks()

			// 执行测试
			result, err := suite.userService.AuthenticateUser(ctx, tt.input)

			// 验证结果
			if tt.expectError {
				suite.Error(err)
				if tt.expectedError != "" {
					assert.Contains(suite.T(), err.Error(), tt.expectedError)
				}
				assert.Nil(suite.T(), result)
			} else {
				suite.NoError(err)
				assert.NotNil(suite.T(), result)
				assert.NotEmpty(suite.T(), result.Token)
				assert.NotEmpty(suite.T(), result.RefreshToken)
				assert.NotZero(suite.T(), result.ExpiresAt)

				if tt.validateToken {
					suite.authService.AssertCalled(suite.T(), "GenerateToken", mock.AnythingOfType("service.TokenClaims"))
				}
			}

			// 验证所有Mock期望都被满足
			suite.userRepo.AssertExpectations(suite.T())
			suite.authService.AssertExpectations(suite.T())
		})
	}
}

// TestUpdateUserProfile 测试更新用户资料
func (suite *UserManagementServiceTestSuite) TestUpdateUserProfile() {
	ctx := context.Background()

	// 创建测试用户
	testUser := &entity.User{
		ID:        "user123",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Role:      "operator",
		IsActive:  true,
		IsLocked:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name          string
		userID        string
		input         service.UpdateProfileCommand
		setupMocks    func()
		expectError   bool
		expectedError string
	}{
		{
			name:   "ValidProfileUpdate",
			userID: "user123",
			input: service.UpdateProfileCommand{
				FirstName: "Updated",
				LastName:  "Name",
				Email:     "updated@example.com",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
				suite.userRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
				suite.userRepo.On("ExistsByEmail", ctx, "updated@example.com").Return(false, nil)
			},
			expectError: false,
		},
		{
			name:   "UserNotFound",
			userID: "nonexistent",
			input: service.UpdateProfileCommand{
				FirstName: "Updated",
				LastName:  "Name",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "nonexistent").Return(nil, errors.New("user not found"))
			},
			expectError:   true,
			expectedError: "user not found",
		},
		{
			name:   "DuplicateEmail",
			userID: "user123",
			input: service.UpdateProfileCommand{
				Email: "existing@example.com",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
				suite.userRepo.On("ExistsByEmail", ctx, "existing@example.com").Return(true, nil)
			},
			expectError:   true,
			expectedError: "email already exists",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// 设置Mock期望
			tt.setupMocks()

			// 执行测试
			result, err := suite.userService.UpdateUserProfile(ctx, tt.userID, tt.input)

			// 验证结果
			if tt.expectError {
				suite.Error(err)
				if tt.expectedError != "" {
					assert.Contains(suite.T(), err.Error(), tt.expectedError)
				}
				assert.Nil(suite.T(), result)
			} else {
				suite.NoError(err)
				assert.NotNil(suite.T(), result)

				// 验证更新后的字段
				if tt.input.FirstName != "" {
					assert.Equal(suite.T(), tt.input.FirstName, result.FirstName)
				}
				if tt.input.LastName != "" {
					assert.Equal(suite.T(), tt.input.LastName, result.LastName)
				}
				if tt.input.Email != "" {
					assert.Equal(suite.T(), tt.input.Email, result.Email)
				}
			}

			// 验证所有Mock期望都被满足
			suite.userRepo.AssertExpectations(suite.T())
		})
	}
}

// TestChangeUserPassword 测试修改用户密码
func (suite *UserManagementServiceTestSuite) TestChangeUserPassword() {
	ctx := context.Background()

	testUser := &entity.User{
		ID:        "user123",
		Username:  "testuser",
		Password:  "$2a$10$old_hashed_password",
		IsActive:  true,
		IsLocked:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name          string
		userID        string
		input         service.ChangePasswordCommand
		setupMocks    func()
		expectError   bool
		expectedError string
	}{
		{
			name:   "ValidPasswordChange",
			userID: "user123",
			input: service.ChangePasswordCommand{
				CurrentPassword: "old_password",
				NewPassword:     "new_password123!",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "old_password", testUser.Password).Return(true)
				suite.authService.On("HashPassword", "new_password123!").Return("$2a$10$new_hashed_password", nil)
				suite.userRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)
			},
			expectError: false,
		},
		{
			name:   "IncorrectCurrentPassword",
			userID: "user123",
			input: service.ChangePasswordCommand{
				CurrentPassword: "wrong_password",
				NewPassword:     "new_password123!",
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "wrong_password", testUser.Password).Return(false)
			},
			expectError:   true,
			expectedError: "current password is incorrect",
		},
		{
			name:   "WeakNewPassword",
			userID: "user123",
			input: service.ChangePasswordCommand{
				CurrentPassword: "old_password",
				NewPassword:     "123", // Too weak
			},
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
				suite.authService.On("VerifyPassword", "old_password", testUser.Password).Return(true)
			},
			expectError:   true,
			expectedError: "new password does not meet security requirements",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// 设置Mock期望
			tt.setupMocks()

			// 执行测试
			err := suite.userService.ChangeUserPassword(ctx, tt.userID, tt.input)

			// 验证结果
			if tt.expectError {
				suite.Error(err)
				if tt.expectedError != "" {
					assert.Contains(suite.T(), err.Error(), tt.expectedError)
				}
			} else {
				suite.NoError(err)
			}

			// 验证所有Mock期望都被满足
			suite.userRepo.AssertExpectations(suite.T())
			suite.authService.AssertExpectations(suite.T())
		})
	}
}

// TestGetUserByID 测试根据ID获取用户
func (suite *UserManagementServiceTestSuite) TestGetUserByID() {
	ctx := context.Background()

	testUser := &entity.User{
		ID:        "user123",
		Username:  "testuser",
		Email:     "test@example.com",
		FirstName: "Test",
		LastName:  "User",
		Role:      "operator",
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name          string
		userID        string
		setupMocks    func()
		expectError   bool
		expectedError string
	}{
		{
			name:   "UserFound",
			userID: "user123",
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "user123").Return(testUser, nil)
			},
			expectError: false,
		},
		{
			name:   "UserNotFound",
			userID: "nonexistent",
			setupMocks: func() {
				suite.userRepo.On("FindByID", ctx, "nonexistent").Return(nil, errors.New("user not found"))
			},
			expectError:   true,
			expectedError: "user not found",
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// 设置Mock期望
			tt.setupMocks()

			// 执行测试
			result, err := suite.userService.GetUserByID(ctx, tt.userID)

			// 验证结果
			if tt.expectError {
				suite.Error(err)
				if tt.expectedError != "" {
					assert.Contains(suite.T(), err.Error(), tt.expectedError)
				}
				assert.Nil(suite.T(), result)
			} else {
				suite.NoError(err)
				assert.NotNil(suite.T(), result)
				assert.Equal(suite.T(), testUser.ID, result.ID)
				assert.Equal(suite.T(), testUser.Username, result.Username)
				assert.Equal(suite.T(), testUser.Email, result.Email)
			}

			// 验证所有Mock期望都被满足
			suite.userRepo.AssertExpectations(suite.T())
		})
	}
}

// TestUserManagementServiceTestSuite 运行测试套件
func TestUserManagementServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserManagementServiceTestSuite))
}