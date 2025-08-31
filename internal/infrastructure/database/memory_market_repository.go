package database

import (
	"context"
	"sync"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/google/uuid"
)

// memoryMarketRepository implements MarketRepository using in-memory storage
type memoryMarketRepository struct {
	markets         map[uuid.UUID]*entity.Market
	marketsBySymbol map[string]*entity.Market
	mu              sync.RWMutex
}

// NewMemoryMarketRepository creates a new in-memory market repository
func NewMemoryMarketRepository() repository.MarketRepository {
	return &memoryMarketRepository{
		markets:         make(map[uuid.UUID]*entity.Market),
		marketsBySymbol: make(map[string]*entity.Market),
	}
}

// Create creates a new market
func (r *memoryMarketRepository) Create(ctx context.Context, market *entity.Market) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.markets[market.ID] = market
	r.marketsBySymbol[market.Symbol] = market
	return nil
}

// GetByID retrieves a market by ID
func (r *memoryMarketRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Market, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	market, exists := r.markets[id]
	if !exists {
		return nil, entity.ErrMarketNotFound
	}

	// Return a copy to prevent external modifications
	marketCopy := *market
	return &marketCopy, nil
}

// GetBySymbol retrieves a market by symbol
func (r *memoryMarketRepository) GetBySymbol(ctx context.Context, symbol string) (*entity.Market, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	market, exists := r.marketsBySymbol[symbol]
	if !exists {
		return nil, entity.ErrMarketNotFound
	}

	// Return a copy to prevent external modifications
	marketCopy := *market
	return &marketCopy, nil
}

// GetAll retrieves all markets
func (r *memoryMarketRepository) GetAll(ctx context.Context) ([]*entity.Market, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var allMarkets []*entity.Market
	for _, market := range r.markets {
		marketCopy := *market
		allMarkets = append(allMarkets, &marketCopy)
	}

	return allMarkets, nil
}

// GetActive retrieves all active markets
func (r *memoryMarketRepository) GetActive(ctx context.Context) ([]*entity.Market, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var activeMarkets []*entity.Market
	for _, market := range r.markets {
		if market.IsActive {
			marketCopy := *market
			activeMarkets = append(activeMarkets, &marketCopy)
		}
	}

	return activeMarkets, nil
}

// Update updates an existing market
func (r *memoryMarketRepository) Update(ctx context.Context, market *entity.Market) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.markets[market.ID]; !exists {
		return entity.ErrMarketNotFound
	}

	r.markets[market.ID] = market
	r.marketsBySymbol[market.Symbol] = market
	return nil
}

// Delete deletes a market
func (r *memoryMarketRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	market, exists := r.markets[id]
	if !exists {
		return entity.ErrMarketNotFound
	}

	delete(r.markets, id)
	delete(r.marketsBySymbol, market.Symbol)
	return nil
}

// UpdatePrice updates market price and statistics
func (r *memoryMarketRepository) UpdatePrice(ctx context.Context, symbol string, price, volume float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	market, exists := r.marketsBySymbol[symbol]
	if !exists {
		return entity.ErrMarketNotFound
	}

	market.UpdatePrice(price, volume)
	return nil
}
