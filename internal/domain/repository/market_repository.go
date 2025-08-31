package repository

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// MarketRepository defines the interface for market data operations
type MarketRepository interface {
	// Create creates a new market
	Create(ctx context.Context, market *entity.Market) error

	// GetByID retrieves a market by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Market, error)

	// GetBySymbol retrieves a market by symbol
	GetBySymbol(ctx context.Context, symbol string) (*entity.Market, error)

	// GetAll retrieves all markets
	GetAll(ctx context.Context) ([]*entity.Market, error)

	// GetActive retrieves all active markets
	GetActive(ctx context.Context) ([]*entity.Market, error)

	// Update updates an existing market
	Update(ctx context.Context, market *entity.Market) error

	// Delete deletes a market
	Delete(ctx context.Context, id uuid.UUID) error

	// UpdatePrice updates market price and statistics
	UpdatePrice(ctx context.Context, symbol string, price, volume float64) error
}
