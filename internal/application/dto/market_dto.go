package dto

import (
	"time"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// MarketResponse represents a market response
type MarketResponse struct {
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

// CreateMarketRequest represents a request to create a new market
type CreateMarketRequest struct {
	Symbol      string  `json:"symbol" binding:"required"`
	BaseAsset   string  `json:"base_asset" binding:"required"`
	QuoteAsset  string  `json:"quote_asset" binding:"required"`
	MinQuantity float64 `json:"min_quantity,omitempty"`
	MaxQuantity float64 `json:"max_quantity,omitempty"`
	MinPrice    float64 `json:"min_price,omitempty"`
	MaxPrice    float64 `json:"max_price,omitempty"`
	PriceTick   float64 `json:"price_tick,omitempty"`
	QtyTick     float64 `json:"qty_tick,omitempty"`
}

// UpdateMarketPriceRequest represents a request to update market price
type UpdateMarketPriceRequest struct {
	Symbol string  `json:"symbol" binding:"required"`
	Price  float64 `json:"price" binding:"required,gt=0"`
	Volume float64 `json:"volume" binding:"required,gt=0"`
}

// MarketListResponse represents a list of markets
type MarketListResponse struct {
	Markets []MarketResponse `json:"markets"`
	Total   int              `json:"total"`
}

// ToMarketResponse converts entity.Market to MarketResponse
func ToMarketResponse(market *entity.Market) MarketResponse {
	return MarketResponse{
		ID:          market.ID,
		Symbol:      market.Symbol,
		BaseAsset:   market.BaseAsset,
		QuoteAsset:  market.QuoteAsset,
		LastPrice:   market.LastPrice,
		Volume24h:   market.Volume24h,
		Change24h:   market.Change24h,
		High24h:     market.High24h,
		Low24h:      market.Low24h,
		IsActive:    market.IsActive,
		MinQuantity: market.MinQuantity,
		MaxQuantity: market.MaxQuantity,
		MinPrice:    market.MinPrice,
		MaxPrice:    market.MaxPrice,
		PriceTick:   market.PriceTick,
		QtyTick:     market.QtyTick,
		CreatedAt:   market.CreatedAt,
		UpdatedAt:   market.UpdatedAt,
	}
}

// ToMarketResponseSlice converts slice of entity.Market to slice of MarketResponse
func ToMarketResponseSlice(markets []*entity.Market) []MarketResponse {
	responses := make([]MarketResponse, len(markets))
	for i, market := range markets {
		responses[i] = ToMarketResponse(market)
	}
	return responses
}
