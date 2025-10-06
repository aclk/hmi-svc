package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"

	"go-backend/internal/infrastructure/events"
	"go-backend/internal/shared/types"
)

// MockEventPublisher is a mock implementation of EventPublisher
type MockEventPublisher struct {
	mock.Mock
}

func (m *MockEventPublisher) PublishEvent(ctx context.Context, event types.DomainEvent) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockEventPublisher) PublishEvents(ctx context.Context, eventList []types.DomainEvent) error {
	args := m.Called(ctx, eventList)
	return args.Error(0)
}

func (m *MockEventPublisher) Subscribe(eventType string, handler events.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventPublisher) Unsubscribe(eventType string, handler events.EventHandler) error {
	args := m.Called(eventType, handler)
	return args.Error(0)
}

func (m *MockEventPublisher) Close() error {
	args := m.Called()
	return args.Error(0)
}
