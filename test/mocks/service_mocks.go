package mocks

import (
	"context"
	"time"

	"github.com/example/marketplace-integration-service/internal/domain"
	"github.com/stretchr/testify/mock"
)

type StateRepository struct {
	mock.Mock
}

func (m *StateRepository) LinkOrder(ctx context.Context, link domain.OrderLink) (domain.OrderLink, error) {
	args := m.Called(ctx, link)
	return args.Get(0).(domain.OrderLink), args.Error(1)
}

func (m *StateRepository) MarkFailed(ctx context.Context, state domain.SyncState) error {
	args := m.Called(ctx, state)
	return args.Error(0)
}

func (m *StateRepository) GetState(ctx context.Context, marketplace domain.Marketplace, externalOrderID string) (domain.SyncState, error) {
	args := m.Called(ctx, marketplace, externalOrderID)
	return args.Get(0).(domain.SyncState), args.Error(1)
}

type IdempotencyStore struct {
	mock.Mock
}

func (m *IdempotencyStore) Get(ctx context.Context, key string, dst any) (bool, error) {
	args := m.Called(ctx, key, dst)
	if fn, ok := args.Get(2).(func(any)); ok {
		fn(dst)
	}
	return args.Bool(0), args.Error(1)
}

func (m *IdempotencyStore) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

type EventPublisher struct {
	mock.Mock
}

func (m *EventPublisher) OrderLinked(ctx context.Context, link domain.OrderLink) error {
	args := m.Called(ctx, link)
	return args.Error(0)
}

func (m *EventPublisher) SyncFailed(ctx context.Context, state domain.SyncState) error {
	args := m.Called(ctx, state)
	return args.Error(0)
}

func (m *EventPublisher) Close() error {
	args := m.Called()
	return args.Error(0)
}
