package fixtures

import (
	"time"

	"go-backend/internal/domain/core/entity"
)

// TestSession creates a test session
func TestSession(userID uint) *entity.UserSession {
	return &entity.UserSession{
		ID:           1,
		UserID:       userID,
		SessionToken: "test-session-token-123456",
		IPAddress:    "127.0.0.1",
		UserAgent:    "test-agent",
		LoginAt:      time.Now(),
		ExpiresAt:    time.Now().Add(30 * time.Minute),
		IsActive:     true,
	}
}

// ExpiredSession creates an expired session
func ExpiredSession(userID uint) *entity.UserSession {
	return &entity.UserSession{
		ID:           2,
		UserID:       userID,
		SessionToken: "expired-session-token",
		IPAddress:    "127.0.0.1",
		UserAgent:    "test-agent",
		LoginAt:      time.Now().Add(-2 * time.Hour),
		ExpiresAt:    time.Now().Add(-1 * time.Hour), // Expired 1 hour ago
		IsActive:     true,
	}
}
