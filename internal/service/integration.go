package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/example/marketplace-integration-service/internal/domain"
)

type LinkOrderCommand struct {
	IdempotencyKey  string
	Marketplace     string
	ExternalOrderID string
	CRMOrderID      string
	Actor           string
}

type MarkFailedCommand struct {
	IdempotencyKey  string
	Marketplace     string
	ExternalOrderID string
	RawError        string
	Actor           string
}

type StateRepository interface {
	LinkOrder(ctx context.Context, link domain.OrderLink) (domain.OrderLink, error)
	MarkFailed(ctx context.Context, state domain.SyncState) error
	GetState(ctx context.Context, marketplace domain.Marketplace, externalOrderID string) (domain.SyncState, error)
}

type IdempotencyStore interface {
	Get(ctx context.Context, key string, dst any) (bool, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
}

type EventPublisher interface {
	OrderLinked(ctx context.Context, link domain.OrderLink) error
	SyncFailed(ctx context.Context, state domain.SyncState) error
	Close() error
}

type Metrics interface {
	ObserveOperation(operation, status string, duration time.Duration)
}

type IntegrationService struct {
	repo      StateRepository
	idem      IdempotencyStore
	publisher EventPublisher
	logger    *slog.Logger
	metrics   Metrics
	idemTTL   time.Duration
	now       func() time.Time
}

func NewIntegrationService(repo StateRepository, idem IdempotencyStore, publisher EventPublisher, metrics Metrics, logger *slog.Logger, idemTTL time.Duration) *IntegrationService {
	return &IntegrationService{
		repo:      repo,
		idem:      idem,
		publisher: publisher,
		metrics:   metrics,
		logger:    logger,
		idemTTL:   idemTTL,
		now:       time.Now,
	}
}

func (s *IntegrationService) LinkExternalOrder(ctx context.Context, cmd LinkOrderCommand) (domain.OrderLink, bool, error) {
	start := s.now()
	status := "ok"
	defer func() { s.metrics.ObserveOperation("link_external_order", status, time.Since(start)) }()

	if err := validateLink(cmd); err != nil {
		status = "validation_error"
		return domain.OrderLink{}, false, err
	}

	var cached domain.OrderLink
	if ok, err := s.idem.Get(ctx, cmd.IdempotencyKey, &cached); err != nil {
		status = "idempotency_error"
		return domain.OrderLink{}, false, err
	} else if ok {
		return cached, true, nil
	}

	marketplace, _ := domain.ParseMarketplace(cmd.Marketplace)
	link, err := s.repo.LinkOrder(ctx, domain.OrderLink{
		Marketplace:     marketplace,
		ExternalOrderID: cmd.ExternalOrderID,
		CRMOrderID:      cmd.CRMOrderID,
		Status:          domain.SyncStatusLinked,
		Actor:           cmd.Actor,
	})
	if err != nil {
		status = "repo_error"
		return domain.OrderLink{}, false, err
	}

	if err := s.publisher.OrderLinked(ctx, link); err != nil {
		s.logger.WarnContext(ctx, "failed to publish order linked event", slog.String("error", err.Error()), slog.String("link_id", link.ID))
	}
	if err := s.idem.Set(ctx, cmd.IdempotencyKey, link, s.idemTTL); err != nil {
		status = "idempotency_error"
		return domain.OrderLink{}, false, err
	}
	return link, false, nil
}

func (s *IntegrationService) MarkSyncFailed(ctx context.Context, cmd MarkFailedCommand) (domain.SyncState, bool, error) {
	start := s.now()
	status := "ok"
	defer func() { s.metrics.ObserveOperation("mark_sync_failed", status, time.Since(start)) }()

	if err := validateFailed(cmd); err != nil {
		status = "validation_error"
		return domain.SyncState{}, false, err
	}

	var cached domain.SyncState
	if ok, err := s.idem.Get(ctx, cmd.IdempotencyKey, &cached); err != nil {
		status = "idempotency_error"
		return domain.SyncState{}, false, err
	} else if ok {
		return cached, true, nil
	}

	marketplace, _ := domain.ParseMarketplace(cmd.Marketplace)
	normalized := domain.NormalizeError(cmd.RawError)
	state := domain.SyncState{
		Marketplace:     marketplace,
		ExternalOrderID: cmd.ExternalOrderID,
		Status:          domain.SyncStatusFailed,
		NormalizedError: &normalized,
		RawError:        cmd.RawError,
		Actor:           cmd.Actor,
		UpdatedAt:       s.now(),
	}

	if err := s.repo.MarkFailed(ctx, state); err != nil {
		status = "repo_error"
		return domain.SyncState{}, false, err
	}
	if err := s.publisher.SyncFailed(ctx, state); err != nil {
		s.logger.WarnContext(ctx, "failed to publish sync failed event", slog.String("error", err.Error()))
	}
	if err := s.idem.Set(ctx, cmd.IdempotencyKey, state, s.idemTTL); err != nil {
		status = "idempotency_error"
		return domain.SyncState{}, false, err
	}
	return state, false, nil
}

func (s *IntegrationService) GetSyncState(ctx context.Context, marketplaceValue, externalOrderID string) (domain.SyncState, error) {
	start := s.now()
	status := "ok"
	defer func() { s.metrics.ObserveOperation("get_sync_state", status, time.Since(start)) }()

	marketplace, err := domain.ParseMarketplace(marketplaceValue)
	if err != nil || externalOrderID == "" {
		status = "validation_error"
		return domain.SyncState{}, domain.ErrValidation
	}
	state, err := s.repo.GetState(ctx, marketplace, externalOrderID)
	if err != nil {
		status = "repo_error"
		return domain.SyncState{}, err
	}
	return state, nil
}

func validateLink(cmd LinkOrderCommand) error {
	if cmd.IdempotencyKey == "" || cmd.ExternalOrderID == "" || cmd.CRMOrderID == "" || cmd.Actor == "" {
		return domain.ErrValidation
	}
	if _, err := domain.ParseMarketplace(cmd.Marketplace); err != nil {
		return domain.ErrValidation
	}
	return nil
}

func validateFailed(cmd MarkFailedCommand) error {
	if cmd.IdempotencyKey == "" || cmd.ExternalOrderID == "" || cmd.RawError == "" || cmd.Actor == "" {
		return domain.ErrValidation
	}
	if _, err := domain.ParseMarketplace(cmd.Marketplace); err != nil {
		return domain.ErrValidation
	}
	return nil
}

func EncodeIdempotencyValue(value any) ([]byte, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal idempotency value: %w", err)
	}
	return b, nil
}

func DecodeIdempotencyValue(data []byte, dst any) error {
	if len(data) == 0 {
		return errors.New("empty idempotency value")
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("unmarshal idempotency value: %w", err)
	}
	return nil
}
