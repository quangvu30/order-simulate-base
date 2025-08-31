package usecase

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"go.uber.org/zap"
)

// MarketUseCase defines the interface for market use cases
type MarketUseCase interface {
	CreateMarket(ctx context.Context, req dto.CreateMarketRequest) (*dto.MarketResponse, error)
	GetMarketBySymbol(ctx context.Context, symbol string) (*dto.MarketResponse, error)
	GetAllMarkets(ctx context.Context) (*dto.MarketListResponse, error)
	GetActiveMarkets(ctx context.Context) (*dto.MarketListResponse, error)
	UpdateMarketPrice(ctx context.Context, req dto.UpdateMarketPriceRequest) error
}

// marketUseCase implements MarketUseCase
type marketUseCase struct {
	marketRepo repository.MarketRepository
	wsHub      *websocket.Hub
	logger     *zap.Logger
}

// NewMarketUseCase creates a new market use case
func NewMarketUseCase(
	marketRepo repository.MarketRepository,
	wsHub *websocket.Hub,
	logger *zap.Logger,
) MarketUseCase {
	return &marketUseCase{
		marketRepo: marketRepo,
		wsHub:      wsHub,
		logger:     logger,
	}
}

// CreateMarket creates a new market
func (uc *marketUseCase) CreateMarket(ctx context.Context, req dto.CreateMarketRequest) (*dto.MarketResponse, error) {
	// Create market entity
	market := entity.NewMarket(req.Symbol, req.BaseAsset, req.QuoteAsset)

	// Set optional fields
	market.MinQuantity = req.MinQuantity
	market.MaxQuantity = req.MaxQuantity
	market.MinPrice = req.MinPrice
	market.MaxPrice = req.MaxPrice
	market.PriceTick = req.PriceTick
	market.QtyTick = req.QtyTick

	// Save market
	if err := uc.marketRepo.Create(ctx, market); err != nil {
		uc.logger.Error("Failed to create market",
			zap.Error(err),
			zap.String("symbol", req.Symbol),
		)
		return nil, err
	}

	uc.logger.Info("Market created successfully",
		zap.String("market_id", market.ID.String()),
		zap.String("symbol", req.Symbol),
		zap.String("base_asset", req.BaseAsset),
		zap.String("quote_asset", req.QuoteAsset),
	)

	// Convert to response
	response := dto.ToMarketResponse(market)

	// Broadcast new market via WebSocket
	uc.wsHub.BroadcastToChannel("markets", response)

	return &response, nil
}

// GetMarketBySymbol retrieves a market by symbol
func (uc *marketUseCase) GetMarketBySymbol(ctx context.Context, symbol string) (*dto.MarketResponse, error) {
	market, err := uc.marketRepo.GetBySymbol(ctx, symbol)
	if err != nil {
		uc.logger.Error("Failed to get market by symbol",
			zap.Error(err),
			zap.String("symbol", symbol),
		)
		return nil, err
	}

	response := dto.ToMarketResponse(market)
	return &response, nil
}

// GetAllMarkets retrieves all markets
func (uc *marketUseCase) GetAllMarkets(ctx context.Context) (*dto.MarketListResponse, error) {
	markets, err := uc.marketRepo.GetAll(ctx)
	if err != nil {
		uc.logger.Error("Failed to get all markets", zap.Error(err))
		return nil, err
	}

	response := &dto.MarketListResponse{
		Markets: dto.ToMarketResponseSlice(markets),
		Total:   len(markets),
	}

	return response, nil
}

// GetActiveMarkets retrieves all active markets
func (uc *marketUseCase) GetActiveMarkets(ctx context.Context) (*dto.MarketListResponse, error) {
	markets, err := uc.marketRepo.GetActive(ctx)
	if err != nil {
		uc.logger.Error("Failed to get active markets", zap.Error(err))
		return nil, err
	}

	response := &dto.MarketListResponse{
		Markets: dto.ToMarketResponseSlice(markets),
		Total:   len(markets),
	}

	return response, nil
}

// UpdateMarketPrice updates market price and broadcasts the update
func (uc *marketUseCase) UpdateMarketPrice(ctx context.Context, req dto.UpdateMarketPriceRequest) error {
	// Update price in repository
	if err := uc.marketRepo.UpdatePrice(ctx, req.Symbol, req.Price, req.Volume); err != nil {
		uc.logger.Error("Failed to update market price",
			zap.Error(err),
			zap.String("symbol", req.Symbol),
			zap.Float64("price", req.Price),
		)
		return err
	}

	uc.logger.Info("Market price updated",
		zap.String("symbol", req.Symbol),
		zap.Float64("price", req.Price),
		zap.Float64("volume", req.Volume),
	)

	// Broadcast price update via WebSocket
	priceUpdate := map[string]interface{}{
		"symbol": req.Symbol,
		"price":  req.Price,
		"volume": req.Volume,
	}
	uc.wsHub.BroadcastToChannel("market_"+req.Symbol, priceUpdate)
	uc.wsHub.BroadcastToChannel("tickers", priceUpdate)

	return nil
}
