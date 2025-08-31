package entity

import (
	"time"

	"github.com/google/uuid"
)

// Market represents a trading market/symbol
type Market struct {
	ID          uuid.UUID `json:"id"`
	Symbol      string    `json:"symbol"`
	BaseAsset   string    `json:"base_asset"`
	QuoteAsset  string    `json:"quote_asset"`
	LastPrice   float64   `json:"last_price"`
	Volume24h   float64   `json:"volume_24h"`
	Change24h   float64   `json:"change_24h"`
	High24h     float64   `json:"high_24h"`
	Low24h      float64   `json:"low_24h"`
	IsActive    bool      `json:"is_active"`
	MinQuantity float64   `json:"min_quantity"`
	MaxQuantity float64   `json:"max_quantity"`
	MinPrice    float64   `json:"min_price"`
	MaxPrice    float64   `json:"max_price"`
	PriceTick   float64   `json:"price_tick"`
	QtyTick     float64   `json:"qty_tick"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewMarket creates a new market
func NewMarket(symbol, baseAsset, quoteAsset string) *Market {
	now := time.Now()
	return &Market{
		ID:         uuid.New(),
		Symbol:     symbol,
		BaseAsset:  baseAsset,
		QuoteAsset: quoteAsset,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// UpdatePrice updates the market price and statistics
func (m *Market) UpdatePrice(price, volume float64) {
	m.LastPrice = price
	m.Volume24h += volume
	m.UpdatedAt = time.Now()

	// Update high/low (simplified logic)
	if price > m.High24h {
		m.High24h = price
	}
	if price < m.Low24h || m.Low24h == 0 {
		m.Low24h = price
	}
}

// ValidateOrder validates if an order is valid for this market
func (m *Market) ValidateOrder(order *Order) error {
	if !m.IsActive {
		return ErrMarketClosed
	}

	if order.Quantity < m.MinQuantity || (m.MaxQuantity > 0 && order.Quantity > m.MaxQuantity) {
		return ErrInvalidQuantity
	}

	if order.Type != OrderTypeMarket {
		if order.Price < m.MinPrice || (m.MaxPrice > 0 && order.Price > m.MaxPrice) {
			return ErrInvalidPrice
		}
	}

	return nil
}
