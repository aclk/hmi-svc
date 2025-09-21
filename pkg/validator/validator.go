package validator

import (
	"go-backend/internal/shared/types"
)

// Service 验证器服务
type Service struct{}

// NewValidator 创建新的验证器
func NewValidator() types.ValidatorService {
	return &Service{}
}

func (s *Service) Validate(data interface{}) error {
	return nil
}

func (s *Service) ValidateVar(field interface{}, tag string) error {
	return nil
}