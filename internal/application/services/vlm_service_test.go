package services

import (
	"testing"

	"go-backend/internal/testing/helpers"

	"github.com/stretchr/testify/assert"
)

// ==================== NewVLMService Tests ====================

func TestNewVLMService_Success(t *testing.T) {
	// When
	service := NewVLMService(nil, nil, nil, nil, nil, nil)

	// Then
	helpers.AssertNotNil(t, service)
	assert.Nil(t, service.plcClient)
	assert.Nil(t, service.vlmSystemRepo)
	assert.Nil(t, service.trayRepo)
	assert.Nil(t, service.materialBoxRepo)
	assert.Nil(t, service.hardwareRepo)
	assert.Nil(t, service.assemblyRequestRepo)
	// Cache should be initialized
	helpers.AssertNotNil(t, service.cache)
}
