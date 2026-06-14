package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/example/marketplace-integration-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) LinkOrder(ctx context.Context, link domain.OrderLink) (domain.OrderLink, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.OrderLink{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	row := tx.QueryRow(ctx, `
		INSERT INTO order_links (marketplace, external_order_id, crm_order_id, status, actor)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (marketplace, external_order_id)
		DO UPDATE SET crm_order_id = EXCLUDED.crm_order_id, status = EXCLUDED.status, actor = EXCLUDED.actor, updated_at = now()
		RETURNING id::text, marketplace, external_order_id, crm_order_id, status, actor, created_at, updated_at
	`, link.Marketplace, link.ExternalOrderID, link.CRMOrderID, link.Status, link.Actor)
	if err := row.Scan(&link.ID, &link.Marketplace, &link.ExternalOrderID, &link.CRMOrderID, &link.Status, &link.Actor, &link.CreatedAt, &link.UpdatedAt); err != nil {
		return domain.OrderLink{}, fmt.Errorf("upsert order link: %w", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sync_states (marketplace, external_order_id, crm_order_id, status, actor)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (marketplace, external_order_id)
		DO UPDATE SET crm_order_id = EXCLUDED.crm_order_id, status = EXCLUDED.status, normalized_error_code = NULL,
			normalized_error_message = NULL, raw_error = NULL, actor = EXCLUDED.actor, updated_at = now()
	`, link.Marketplace, link.ExternalOrderID, link.CRMOrderID, link.Status, link.Actor)
	if err != nil {
		return domain.OrderLink{}, fmt.Errorf("upsert sync state: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.OrderLink{}, fmt.Errorf("commit tx: %w", err)
	}
	return link, nil
}

func (r *Repository) MarkFailed(ctx context.Context, state domain.SyncState) error {
	var code, message string
	if state.NormalizedError != nil {
		code = state.NormalizedError.Code
		message = state.NormalizedError.Message
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO sync_states (marketplace, external_order_id, status, normalized_error_code, normalized_error_message, raw_error, actor)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (marketplace, external_order_id)
		DO UPDATE SET status = EXCLUDED.status, normalized_error_code = EXCLUDED.normalized_error_code,
			normalized_error_message = EXCLUDED.normalized_error_message, raw_error = EXCLUDED.raw_error,
			actor = EXCLUDED.actor, updated_at = now()
	`, state.Marketplace, state.ExternalOrderID, state.Status, code, message, state.RawError, state.Actor)
	if err != nil {
		return fmt.Errorf("mark sync failed: %w", err)
	}
	return nil
}

func (r *Repository) GetState(ctx context.Context, marketplace domain.Marketplace, externalOrderID string) (domain.SyncState, error) {
	var state domain.SyncState
	var code, message *string
	err := r.pool.QueryRow(ctx, `
		SELECT marketplace, external_order_id, coalesce(crm_order_id, ''), status,
			normalized_error_code, normalized_error_message, coalesce(raw_error, ''), actor, updated_at
		FROM sync_states
		WHERE marketplace = $1 AND external_order_id = $2
	`, marketplace, externalOrderID).Scan(
		&state.Marketplace,
		&state.ExternalOrderID,
		&state.CRMOrderID,
		&state.Status,
		&code,
		&message,
		&state.RawError,
		&state.Actor,
		&state.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.SyncState{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.SyncState{}, fmt.Errorf("get sync state: %w", err)
	}
	if code != nil || message != nil {
		state.NormalizedError = &domain.NormalizedError{}
		if code != nil {
			state.NormalizedError.Code = *code
		}
		if message != nil {
			state.NormalizedError.Message = *message
		}
	}
	return state, nil
}
