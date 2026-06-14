package domain

import (
	"errors"
	"time"
)

type Marketplace string

const (
	MarketplaceOzon         Marketplace = "ozon"
	MarketplaceWildberries  Marketplace = "wildberries"
	MarketplaceYandexMarket Marketplace = "yandex_market"
)

type SyncStatus string

const (
	SyncStatusLinked SyncStatus = "linked"
	SyncStatusFailed SyncStatus = "failed"
)

type NormalizedError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type OrderLink struct {
	ID              string      `json:"id"`
	Marketplace     Marketplace `json:"marketplace"`
	ExternalOrderID string      `json:"external_order_id"`
	CRMOrderID      string      `json:"crm_order_id"`
	Status          SyncStatus  `json:"status"`
	Actor           string      `json:"actor"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type SyncState struct {
	Marketplace     Marketplace      `json:"marketplace"`
	ExternalOrderID string           `json:"external_order_id"`
	CRMOrderID      string           `json:"crm_order_id,omitempty"`
	Status          SyncStatus       `json:"status"`
	NormalizedError *NormalizedError `json:"normalized_error,omitempty"`
	RawError        string           `json:"raw_error,omitempty"`
	Actor           string           `json:"actor"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

var (
	ErrInvalidMarketplace = errors.New("invalid marketplace")
	ErrNotFound           = errors.New("sync state not found")
	ErrValidation         = errors.New("validation failed")
)

func ParseMarketplace(value string) (Marketplace, error) {
	switch Marketplace(value) {
	case MarketplaceOzon, MarketplaceWildberries, MarketplaceYandexMarket:
		return Marketplace(value), nil
	default:
		return "", ErrInvalidMarketplace
	}
}
