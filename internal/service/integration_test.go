package service_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/example/marketplace-integration-service/internal/domain"
	"github.com/example/marketplace-integration-service/internal/service"
	"github.com/example/marketplace-integration-service/test/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestIntegrationService_LinkExternalOrder_CreatesLinkAndStoresIdempotency(t *testing.T) {
	ctx := context.Background()
	repo := new(mocks.StateRepository)
	idem := new(mocks.IdempotencyStore)
	publisher := new(mocks.EventPublisher)
	svc := service.NewIntegrationService(repo, idem, publisher, service.NoopMetrics{}, slog.Default(), time.Hour)

	cmd := service.LinkOrderCommand{
		IdempotencyKey:  "idem-1",
		Marketplace:     "ozon",
		ExternalOrderID: "ozon-42",
		CRMOrderID:      "crm-42",
		Actor:           "order-service",
	}
	created := domain.OrderLink{
		ID:              "link-1",
		Marketplace:     domain.MarketplaceOzon,
		ExternalOrderID: "ozon-42",
		CRMOrderID:      "crm-42",
		Status:          domain.SyncStatusLinked,
		Actor:           "order-service",
	}

	idem.On("Get", ctx, "idem-1", mock.Anything).Return(false, nil, nil).Once()
	repo.On("LinkOrder", ctx, mock.MatchedBy(func(link domain.OrderLink) bool {
		return link.Marketplace == domain.MarketplaceOzon &&
			link.ExternalOrderID == "ozon-42" &&
			link.CRMOrderID == "crm-42" &&
			link.Status == domain.SyncStatusLinked
	})).Return(created, nil).Once()
	publisher.On("OrderLinked", ctx, created).Return(nil).Once()
	idem.On("Set", ctx, "idem-1", created, time.Hour).Return(nil).Once()

	got, replayed, err := svc.LinkExternalOrder(ctx, cmd)

	require.NoError(t, err)
	assert.False(t, replayed)
	assert.Equal(t, created, got)
	repo.AssertExpectations(t)
	idem.AssertExpectations(t)
	publisher.AssertExpectations(t)
}

func TestIntegrationService_LinkExternalOrder_ReplaysIdempotentResult(t *testing.T) {
	ctx := context.Background()
	repo := new(mocks.StateRepository)
	idem := new(mocks.IdempotencyStore)
	publisher := new(mocks.EventPublisher)
	svc := service.NewIntegrationService(repo, idem, publisher, service.NoopMetrics{}, slog.Default(), time.Hour)

	cached := domain.OrderLink{ID: "cached-link", Status: domain.SyncStatusLinked}
	idem.On("Get", ctx, "idem-1", mock.Anything).Return(true, nil, func(dst any) {
		*(dst.(*domain.OrderLink)) = cached
	}).Once()

	got, replayed, err := svc.LinkExternalOrder(ctx, service.LinkOrderCommand{
		IdempotencyKey:  "idem-1",
		Marketplace:     "ozon",
		ExternalOrderID: "ozon-42",
		CRMOrderID:      "crm-42",
		Actor:           "order-service",
	})

	require.NoError(t, err)
	assert.True(t, replayed)
	assert.Equal(t, cached, got)
	repo.AssertNotCalled(t, "LinkOrder", mock.Anything, mock.Anything)
	publisher.AssertNotCalled(t, "OrderLinked", mock.Anything, mock.Anything)
}

func TestIntegrationService_MarkSyncFailed_NormalizesError(t *testing.T) {
	ctx := context.Background()
	repo := new(mocks.StateRepository)
	idem := new(mocks.IdempotencyStore)
	publisher := new(mocks.EventPublisher)
	svc := service.NewIntegrationService(repo, idem, publisher, service.NoopMetrics{}, slog.Default(), time.Hour)

	idem.On("Get", ctx, "fail-1", mock.Anything).Return(false, nil, nil).Once()
	repo.On("MarkFailed", ctx, mock.MatchedBy(func(state domain.SyncState) bool {
		return state.Marketplace == domain.MarketplaceWildberries &&
			state.ExternalOrderID == "wb-1" &&
			state.NormalizedError != nil &&
			state.NormalizedError.Code == "EXTERNAL_TIMEOUT"
	})).Return(nil).Once()
	publisher.On("SyncFailed", ctx, mock.MatchedBy(func(state domain.SyncState) bool {
		return state.NormalizedError != nil && state.NormalizedError.Code == "EXTERNAL_TIMEOUT"
	})).Return(nil).Once()
	idem.On("Set", ctx, "fail-1", mock.AnythingOfType("domain.SyncState"), time.Hour).Return(nil).Once()

	state, replayed, err := svc.MarkSyncFailed(ctx, service.MarkFailedCommand{
		IdempotencyKey:  "fail-1",
		Marketplace:     "wildberries",
		ExternalOrderID: "wb-1",
		RawError:        "adapter deadline exceeded",
		Actor:           "adapter-wb",
	})

	require.NoError(t, err)
	assert.False(t, replayed)
	require.NotNil(t, state.NormalizedError)
	assert.Equal(t, "EXTERNAL_TIMEOUT", state.NormalizedError.Code)
}
