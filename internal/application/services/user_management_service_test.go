package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"go-backend/internal/domain/core/entity"
	"go-backend/internal/testing/fixtures"
	"go-backend/internal/testing/helpers"
	"go-backend/internal/testing/mocks"
)

func setupUserManagementService(t *testing.T) (*UserManagementService, *mocks.MockUserRepository, *mocks.MockUserTrayPermissionRepository) {
	t.Helper()

	mockUserRepo := new(mocks.MockUserRepository)
	mockTrayPermRepo := new(mocks.MockUserTrayPermissionRepository)
	mockLogRepo := new(mocks.MockOperationLogRepository)
	mockLogger := new(mocks.MockLogger)
	mockEventBus := new(mocks.MockEventPublisher)

	// Setup logger to accept any calls
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything).Return()

	service := NewUserManagementService(
		mockLogger,
		mockEventBus,
		mockUserRepo,
		mockTrayPermRepo,
		mockLogRepo,
	)

	return service, mockUserRepo, mockTrayPermRepo
}

func TestUserManagementService_CreateUser_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByUsername", ctx, "newuser").Return(nil, nil)
	mockUserRepo.On("Save", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

	cmd := &CreateUserCommand{
		Username:          "newuser",
		Password:          "password123",
		DisplayName:       "New User",
		Email:             "newuser@example.com",
		Phone:             "13800138000",
		Role:              entity.UserRoleOperator,
		Language:          "zh_CN",
		AutoLogoutMinutes: 30,
		CanExtractTray:    true,
		ShowWarnings:      true,
		CreatedBy:         "admin",
	}

	// When
	result, err := service.CreateUser(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, "newuser", result.Username, "Username should match")
	assert.Equal(t, entity.UserStatusActive, result.Status, "Status should be active")
	assert.Equal(t, entity.UserRoleOperator, result.Role, "Role should match")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_CreateUser_UsernameExists(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given - existing user
	existingUser := fixtures.TestUser()
	mockUserRepo.On("FindByUsername", ctx, "testuser").Return(existingUser, nil)

	cmd := &CreateUserCommand{
		Username: "testuser",
		Password: "password123",
		Role:     entity.UserRoleOperator,
	}

	// When
	result, err := service.CreateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "已存在", "Error should mention username exists")

	mockUserRepo.AssertNotCalled(t, "Save")
}

func TestUserManagementService_UpdateUser_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()
	newDisplayName := "Updated Name"
	newEmail := "updated@example.com"

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(nil)

	cmd := &UpdateUserCommand{
		UserID:      testUser.ID,
		DisplayName: &newDisplayName,
		Email:       &newEmail,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateUser(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, newDisplayName, result.DisplayName, "DisplayName should be updated")
	assert.Equal(t, newEmail, result.Email, "Email should be updated")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_UpdateUser_UserNotFound(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	newDisplayName := "Updated Name"
	cmd := &UpdateUserCommand{
		UserID:      999,
		DisplayName: &newDisplayName,
		UpdatedBy:   "admin",
	}

	// When
	result, err := service.UpdateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "不存在", "Error should mention user not found")

	mockUserRepo.AssertNotCalled(t, "Update")
}

func TestUserManagementService_DeleteUser_Success(t *testing.T) {
	service, mockUserRepo, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	testUser := fixtures.TestUser()

	mockUserRepo.On("FindByID", ctx, testUser.ID).Return(testUser, nil)
	mockUserRepo.On("Delete", ctx, testUser.ID).Return(nil)
	mockTrayPermRepo.On("DeleteByUserID", ctx, testUser.ID).Return(nil)

	// When
	err := service.DeleteUser(ctx, testUser.ID, "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_DeleteUser_UserNotFound(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	// When
	err := service.DeleteUser(ctx, 999, "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "不存在", "Error should mention user not found")

	mockUserRepo.AssertNotCalled(t, "Delete")
}

func TestUserManagementService_LockUser_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("Lock", ctx, uint(1)).Return(nil)

	// When
	err := service.LockUser(ctx, 1, "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_UnlockUser_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("Unlock", ctx, uint(1)).Return(nil)

	// When
	err := service.UnlockUser(ctx, 1, "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_GetUser_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	expectedUser := &entity.User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
	}

	mockUserRepo.On("FindByID", ctx, uint(1)).Return(expectedUser, nil)

	// When
	result, err := service.GetUser(ctx, 1)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, uint(1), result.ID)
	assert.Equal(t, "testuser", result.Username)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_ListUsers_Success(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	users := []*entity.User{
		{ID: 1, Username: "user1"},
		{ID: 2, Username: "user2"},
	}

	mockUserRepo.On("List", ctx, 0, 10).Return(users, int64(2), nil)

	query := &ListUsersQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListUsers(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.True(t, len(result.Users) > 0)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_GetUser_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(1)).Return(nil, errors.New("database error"))

	// When
	result, err := service.GetUser(ctx, 1)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "查询用户失败")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_ListUsers_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("List", ctx, 0, 10).Return(nil, int64(0), errors.New("database error"))

	query := &ListUsersQuery{
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListUsers(ctx, query)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_UpdateUser_UpdateError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingUser := &entity.User{
		ID:       1,
		Username: "testuser",
		Email:    "old@example.com",
	}

	newEmail := "new@example.com"
	mockUserRepo.On("FindByID", ctx, uint(1)).Return(existingUser, nil)
	mockUserRepo.On("Update", ctx, mock.AnythingOfType("*entity.User")).Return(errors.New("update failed"))

	cmd := &UpdateUserCommand{
		UserID: 1,
		Email:  &newEmail,
	}

	// When
	result, err := service.UpdateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "更新用户失败")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_ListUsers_ByRole(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	adminRole := entity.UserRoleAdmin
	users := []*entity.User{
		{ID: 1, Username: "admin1", Role: entity.UserRoleAdmin},
		{ID: 2, Username: "admin2", Role: entity.UserRoleAdmin},
	}

	mockUserRepo.On("ListByRole", ctx, entity.UserRoleAdmin).Return(users, nil)

	query := &ListUsersQuery{
		Role:     &adminRole,
		Page:     1,
		PageSize: 10,
	}

	// When
	result, err := service.ListUsers(ctx, query)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result.Users))
	assert.Equal(t, int64(2), result.Total)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_DeleteUser_WithPermissions(t *testing.T) {
	service, mockUserRepo, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingUser := &entity.User{
		ID:       1,
		Username: "testuser",
	}

	mockUserRepo.On("FindByID", ctx, uint(1)).Return(existingUser, nil)
	mockUserRepo.On("Delete", ctx, uint(1)).Return(nil)
	mockTrayPermRepo.On("DeleteByUserID", ctx, uint(1)).Return(nil)

	// When
	err := service.DeleteUser(ctx, 1, "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_CreateUser_DuplicateUsername(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingUser := &entity.User{
		ID:       1,
		Username: "existinguser",
	}

	mockUserRepo.On("FindByUsername", ctx, "existinguser").Return(existingUser, nil)

	cmd := &CreateUserCommand{
		Username: "existinguser",
		Password: "password123",
		Role:     entity.UserRoleOperator,
	}

	// When
	result, err := service.CreateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "用户名已存在")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_CreateUser_SaveError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByUsername", ctx, "newuser").Return(nil, nil)
	mockUserRepo.On("Save", ctx, mock.AnythingOfType("*entity.User")).Return(errors.New("database error"))

	cmd := &CreateUserCommand{
		Username: "newuser",
		Password: "password123",
		Role:     entity.UserRoleOperator,
	}

	// When
	result, err := service.CreateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "保存用户失败")

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_UpdateUser_NotFound(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	newEmail := "new@example.com"
	cmd := &UpdateUserCommand{
		UserID: 999,
		Email:  &newEmail,
	}

	// When
	result, err := service.UpdateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)
	helpers.AssertContains(t, err.Error(), "用户不存在")

	mockUserRepo.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "Update")
}

func TestUserManagementService_DeleteUser_NotFound(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(999)).Return(nil, nil)

	// When
	err := service.DeleteUser(ctx, 999, "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "用户不存在")

	mockUserRepo.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "Delete")
}

func TestUserManagementService_UpdateUser_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(1)).Return(nil, errors.New("database error"))

	newEmail := "new@example.com"
	cmd := &UpdateUserCommand{
		UserID: 1,
		Email:  &newEmail,
	}

	// When
	result, err := service.UpdateUser(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockUserRepo.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "Update")
}

func TestUserManagementService_DeleteUser_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("FindByID", ctx, uint(1)).Return(nil, errors.New("database error"))

	// When
	err := service.DeleteUser(ctx, 1, "admin")

	// Then
	helpers.AssertError(t, err)

	mockUserRepo.AssertExpectations(t)
	mockUserRepo.AssertNotCalled(t, "Delete")
}

func TestUserManagementService_LockUser_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("Lock", ctx, uint(1)).Return(errors.New("lock failed"))

	// When
	err := service.LockUser(ctx, 1, "admin")

	// Then
	helpers.AssertError(t, err)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_UnlockUser_RepositoryError(t *testing.T) {
	service, mockUserRepo, _ := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockUserRepo.On("Unlock", ctx, uint(1)).Return(errors.New("unlock failed"))

	// When
	err := service.UnlockUser(ctx, 1, "admin")

	// Then
	helpers.AssertError(t, err)

	mockUserRepo.AssertExpectations(t)
}

func TestUserManagementService_GrantTrayPermission_Success(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(nil, nil)
	mockTrayPermRepo.On("Save", ctx, mock.AnythingOfType("*entity.UserTrayPermission")).Return(nil)

	cmd := &GrantTrayPermissionCommand{
		UserID:    1,
		TrayCode:  "TRAY001",
		CanRead:   true,
		CanWrite:  false,
		GrantedBy: "admin",
	}

	// When
	err := service.GrantTrayPermission(ctx, cmd)

	// Then
	helpers.AssertNoError(t, err)

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_GrantTrayPermission_AlreadyExists(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingPerm := &entity.UserTrayPermission{
		ID:       1,
		UserID:   1,
		TrayCode: "TRAY001",
		CanRead:  true,
	}

	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(existingPerm, nil)

	cmd := &GrantTrayPermissionCommand{
		UserID:    1,
		TrayCode:  "TRAY001",
		CanRead:   true,
		CanWrite:  false,
		GrantedBy: "admin",
	}

	// When
	err := service.GrantTrayPermission(ctx, cmd)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "已存在")

	mockTrayPermRepo.AssertNotCalled(t, "Save")
}

func TestUserManagementService_GrantTrayPermission_RepositoryError(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(nil, errors.New("db error"))

	cmd := &GrantTrayPermissionCommand{
		UserID:    1,
		TrayCode:  "TRAY001",
		CanRead:   true,
		CanWrite:  false,
		GrantedBy: "admin",
	}

	// When
	err := service.GrantTrayPermission(ctx, cmd)

	// Then
	helpers.AssertError(t, err)

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_RevokeTrayPermission_Success(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	existingPerm := &entity.UserTrayPermission{
		ID:       1,
		UserID:   1,
		TrayCode: "TRAY001",
		CanRead:  true,
	}

	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(existingPerm, nil)
	mockTrayPermRepo.On("Delete", ctx, uint(1)).Return(nil)

	// When
	err := service.RevokeTrayPermission(ctx, 1, "TRAY001", "admin")

	// Then
	helpers.AssertNoError(t, err)

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_RevokeTrayPermission_NotFound(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(nil, nil)

	// When
	err := service.RevokeTrayPermission(ctx, 1, "TRAY001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "不存在")

	mockTrayPermRepo.AssertNotCalled(t, "Delete")
}

func TestUserManagementService_RevokeTrayPermission_FindByUserAndTrayError(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(nil, errors.New("database error"))

	// When
	err := service.RevokeTrayPermission(ctx, 1, "TRAY001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "查询托盘权限失败")

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_RevokeTrayPermission_DeleteError(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	perm := &entity.UserTrayPermission{
		ID:       1,
		UserID:   1,
		TrayCode: "TRAY001",
		CanRead:  true,
	}
	mockTrayPermRepo.On("FindByUserAndTray", ctx, uint(1), "TRAY001").Return(perm, nil)
	mockTrayPermRepo.On("Delete", ctx, uint(1)).Return(errors.New("delete failed"))

	// When
	err := service.RevokeTrayPermission(ctx, 1, "TRAY001", "admin")

	// Then
	helpers.AssertError(t, err)
	helpers.AssertContains(t, err.Error(), "删除托盘权限失败")

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_GetUserTrayPermissions_Success(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	perms := []*entity.UserTrayPermission{
		{ID: 1, UserID: 1, TrayCode: "TRAY001", CanRead: true},
		{ID: 2, UserID: 1, TrayCode: "TRAY002", CanRead: true, CanWrite: true},
	}

	mockTrayPermRepo.On("FindByUserID", ctx, uint(1)).Return(perms, nil)

	// When
	result, err := service.GetUserTrayPermissions(ctx, 1)

	// Then
	helpers.AssertNoError(t, err)
	helpers.AssertNotNil(t, result)
	assert.Equal(t, 2, len(result))

	mockTrayPermRepo.AssertExpectations(t)
}

func TestUserManagementService_GetUserTrayPermissions_RepositoryError(t *testing.T) {
	service, _, mockTrayPermRepo := setupUserManagementService(t)
	ctx := helpers.TestContext(t)

	// Given
	mockTrayPermRepo.On("FindByUserID", ctx, uint(1)).Return(nil, errors.New("db error"))

	// When
	result, err := service.GetUserTrayPermissions(ctx, 1)

	// Then
	helpers.AssertError(t, err)
	helpers.AssertNil(t, result)

	mockTrayPermRepo.AssertExpectations(t)
}
