package entities

import "fmt"

// UserError 用户领域错误
type UserError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Error 实现error接口
func (e *UserError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("User Error [%s]: %s - %s", e.Code, e.Message, e.Details)
	}
	return fmt.Sprintf("User Error [%s]: %s", e.Code, e.Message)
}

// NewUserError 创建用户错误
func NewUserError(code, message string) *UserError {
	return &UserError{
		Code:    code,
		Message: message,
	}
}

// NewUserErrorWithDetails 创建带详细信息的用户错误
func NewUserErrorWithDetails(code, message, details string) *UserError {
	return &UserError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// 常见的用户错误常量
const (
	// 认证相关错误
	ErrorInvalidCredentials = "INVALID_CREDENTIALS"
	ErrorUserLocked         = "USER_LOCKED"
	ErrorUserSuspended      = "USER_SUSPENDED"
	ErrorUserInactive       = "USER_INACTIVE"
	ErrorUserCannotLogin    = "USER_CANNOT_LOGIN"
	ErrorSessionExpired     = "SESSION_EXPIRED"
	ErrorSessionNotFound    = "SESSION_NOT_FOUND"
	ErrorInvalidToken       = "INVALID_TOKEN"

	// 密码相关错误
	ErrorWeakPassword       = "WEAK_PASSWORD"
	ErrorInvalidOldPassword = "INVALID_OLD_PASSWORD"
	ErrorPasswordNotMatch   = "PASSWORD_NOT_MATCH"

	// 用户状态相关错误
	ErrorAlreadyActive      = "ALREADY_ACTIVE"
	ErrorAlreadyInactive    = "ALREADY_INACTIVE"
	ErrorAlreadySuspended   = "ALREADY_SUSPENDED"
	ErrorNotLocked          = "NOT_LOCKED"
	ErrorSameRole           = "SAME_ROLE"

	// 数据验证错误
	ErrorInvalidUserID      = "INVALID_USER_ID"
	ErrorInvalidUsername    = "INVALID_USERNAME"
	ErrorInvalidEmail       = "INVALID_EMAIL"
	ErrorInvalidRole        = "INVALID_ROLE"
	ErrorInvalidProfile     = "INVALID_PROFILE"
	ErrorInvalidSettings    = "INVALID_SETTINGS"

	// 业务规则错误
	ErrorUserAlreadyExists  = "USER_ALREADY_EXISTS"
	ErrorUserNotFound       = "USER_NOT_FOUND"
	ErrorEmailAlreadyExists = "EMAIL_ALREADY_EXISTS"
	ErrorCannotDeleteSelf   = "CANNOT_DELETE_SELF"
	ErrorLastAdmin          = "LAST_ADMIN"
)

// 预定义的常见错误
var (
	ErrInvalidCredentials = &UserError{
		Code:    ErrorInvalidCredentials,
		Message: "Invalid username or password",
	}

	ErrUserLocked = &UserError{
		Code:    ErrorUserLocked,
		Message: "User account is locked",
	}

	ErrUserSuspended = &UserError{
		Code:    ErrorUserSuspended,
		Message: "User account is suspended",
	}

	ErrUserInactive = &UserError{
		Code:    ErrorUserInactive,
		Message: "User account is inactive",
	}

	ErrSessionExpired = &UserError{
		Code:    ErrorSessionExpired,
		Message: "Session has expired",
	}

	ErrSessionNotFound = &UserError{
		Code:    ErrorSessionNotFound,
		Message: "Session not found",
	}

	ErrWeakPassword = &UserError{
		Code:    ErrorWeakPassword,
		Message: "Password does not meet security requirements",
	}

	ErrUserNotFound = &UserError{
		Code:    ErrorUserNotFound,
		Message: "User not found",
	}

	ErrUserAlreadyExists = &UserError{
		Code:    ErrorUserAlreadyExists,
		Message: "User already exists",
	}

	ErrEmailAlreadyExists = &UserError{
		Code:    ErrorEmailAlreadyExists,
		Message: "Email address already exists",
	}
)

// IsUserError 检查是否为用户错误
func IsUserError(err error) bool {
	_, ok := err.(*UserError)
	return ok
}

// GetUserErrorCode 获取用户错误代码
func GetUserErrorCode(err error) string {
	if userErr, ok := err.(*UserError); ok {
		return userErr.Code
	}
	return ""
}

// IsAuthenticationError 检查是否为认证错误
func IsAuthenticationError(err error) bool {
	if userErr, ok := err.(*UserError); ok {
		switch userErr.Code {
		case ErrorInvalidCredentials, ErrorUserLocked, ErrorUserSuspended,
			ErrorUserInactive, ErrorUserCannotLogin, ErrorSessionExpired,
			ErrorSessionNotFound, ErrorInvalidToken:
			return true
		}
	}
	return false
}

// IsPasswordError 检查是否为密码错误
func IsPasswordError(err error) bool {
	if userErr, ok := err.(*UserError); ok {
		switch userErr.Code {
		case ErrorWeakPassword, ErrorInvalidOldPassword, ErrorPasswordNotMatch:
			return true
		}
	}
	return false
}

// IsValidationError 检查是否为验证错误
func IsValidationError(err error) bool {
	if userErr, ok := err.(*UserError); ok {
		switch userErr.Code {
		case ErrorInvalidUserID, ErrorInvalidUsername, ErrorInvalidEmail,
			ErrorInvalidRole, ErrorInvalidProfile, ErrorInvalidSettings:
			return true
		}
	}
	return false
}

// IsBusinessRuleError 检查是否为业务规则错误
func IsBusinessRuleError(err error) bool {
	if userErr, ok := err.(*UserError); ok {
		switch userErr.Code {
		case ErrorUserAlreadyExists, ErrorEmailAlreadyExists,
			ErrorCannotDeleteSelf, ErrorLastAdmin:
			return true
		}
	}
	return false
}

// GetHTTPStatusCode 根据错误类型获取HTTP状态码
func GetHTTPStatusCode(err error) int {
	if userErr, ok := err.(*UserError); ok {
		switch userErr.Code {
		// 400 Bad Request
		case ErrorInvalidUserID, ErrorInvalidUsername, ErrorInvalidEmail,
			ErrorInvalidRole, ErrorInvalidProfile, ErrorInvalidSettings,
			ErrorWeakPassword, ErrorInvalidOldPassword, ErrorPasswordNotMatch,
			ErrorAlreadyActive, ErrorAlreadyInactive, ErrorAlreadySuspended,
			ErrorNotLocked, ErrorSameRole:
			return 400

		// 401 Unauthorized
		case ErrorInvalidCredentials, ErrorSessionExpired, ErrorInvalidToken:
			return 401

		// 403 Forbidden
		case ErrorUserLocked, ErrorUserSuspended, ErrorUserInactive,
			ErrorUserCannotLogin, ErrorCannotDeleteSelf, ErrorLastAdmin:
			return 403

		// 404 Not Found
		case ErrorUserNotFound, ErrorSessionNotFound:
			return 404

		// 409 Conflict
		case ErrorUserAlreadyExists, ErrorEmailAlreadyExists:
			return 409

		default:
			return 500
		}
	}
	return 500
}