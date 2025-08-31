package binance

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/application/usecase"
	"github.com/Shining-Code/order-simulate/internal/domain/service"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"go.uber.org/zap"
)

// PriceService manages real-time price updates from Binance
type PriceService struct {
	wsClient      *BinanceWebSocketClient
	marketUseCase usecase.MarketUseCase
	pnlService    service.PnLService
	wsHub         *websocket.Hub
	logger        *zap.Logger
	ctx           context.Context
	cancel        context.CancelFunc
	mu            sync.RWMutex
	symbolMapping map[string]string // Maps Binance symbols to local symbols
}

// NewPriceService creates a new price service
func NewPriceService(
	marketUseCase usecase.MarketUseCase,
	pnlService service.PnLService,
	wsHub *websocket.Hub,
	logger *zap.Logger,
) *PriceService {
	ctx, cancel := context.WithCancel(context.Background())

	ps := &PriceService{
		marketUseCase: marketUseCase,
		pnlService:    pnlService,
		wsHub:         wsHub,
		logger:        logger,
		ctx:           ctx,
		cancel:        cancel,
		symbolMapping: make(map[string]string),
	}

	// Initialize default symbol mappings
	ps.initializeSymbolMappings()

	return ps
}

// Start starts the price service
func (ps *PriceService) Start() error {
	ps.logger.Info("Starting Binance price service")

	// Get symbols from symbol mapping
	symbols := ps.getSymbolsToSubscribe()

	if len(symbols) == 0 {
		ps.logger.Warn("No symbols configured for Binance WebSocket")
		return nil
	}

	// Create WebSocket client with price update handler
	ps.wsClient = NewBinanceWebSocketClient(symbols, ps.handlePriceUpdate, ps.logger)

	// Start the WebSocket client
	return ps.wsClient.Start()
}

// Stop stops the price service
func (ps *PriceService) Stop() error {
	ps.logger.Info("Stopping Binance price service")

	ps.cancel()

	if ps.wsClient != nil {
		return ps.wsClient.Stop()
	}

	return nil
}

// AddSymbol adds a new symbol to track
func (ps *PriceService) AddSymbol(localSymbol, binanceSymbol string) {
	ps.mu.Lock()
	ps.symbolMapping[binanceSymbol] = localSymbol
	ps.mu.Unlock()

	if ps.wsClient != nil {
		ps.wsClient.AddSymbol(binanceSymbol)
	}

	ps.logger.Info("Added symbol mapping",
		zap.String("local_symbol", localSymbol),
		zap.String("binance_symbol", binanceSymbol),
	)
}

// RemoveSymbol removes a symbol from tracking
func (ps *PriceService) RemoveSymbol(binanceSymbol string) {
	ps.mu.Lock()
	delete(ps.symbolMapping, binanceSymbol)
	ps.mu.Unlock()

	if ps.wsClient != nil {
		ps.wsClient.RemoveSymbol(binanceSymbol)
	}

	ps.logger.Info("Removed symbol mapping", zap.String("binance_symbol", binanceSymbol))
}

// IsConnected returns the connection status
func (ps *PriceService) IsConnected() bool {
	if ps.wsClient != nil {
		return ps.wsClient.IsConnected()
	}
	return false
}

// GetSymbolMappings returns the current symbol mappings
func (ps *PriceService) GetSymbolMappings() map[string]string {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	// Return a copy to prevent external modification
	mappings := make(map[string]string)
	for k, v := range ps.symbolMapping {
		mappings[k] = v
	}
	return mappings
}

// initializeSymbolMappings sets up default symbol mappings
func (ps *PriceService) initializeSymbolMappings() {
	// Map common Binance symbols to local symbols
	defaultMappings := map[string]string{
		"BTCUSDT": "BTCUSDT",
		// "ETHUSDT":   "ETHUSDT",
		// "ADAUSDT":   "ADAUSDT",
		// "BNBUSDT":   "BNBUSDT",
		// "XRPUSDT":   "XRPUSDT",
		// "SOLUSDT":   "SOLUSDT",
		// "DOTUSDT":   "DOTUSDT",
		// "DOGEUSDT":  "DOGEUSDT",
		// "AVAXUSDT":  "AVAXUSDT",
		// "MATICUSDT": "MATICUSDT",
	}

	ps.mu.Lock()
	for binanceSymbol, localSymbol := range defaultMappings {
		ps.symbolMapping[binanceSymbol] = localSymbol
	}
	ps.mu.Unlock()

	ps.logger.Info("Initialized symbol mappings", zap.Int("count", len(defaultMappings)))
}

// getSymbolsToSubscribe returns the list of Binance symbols to subscribe to
func (ps *PriceService) getSymbolsToSubscribe() []string {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	symbols := make([]string, 0, len(ps.symbolMapping))
	for binanceSymbol := range ps.symbolMapping {
		symbols = append(symbols, binanceSymbol)
	}

	return symbols
}

// handlePriceUpdate handles price updates from Binance WebSocket
func (ps *PriceService) handlePriceUpdate(binanceSymbol, price, volume string) {
	// Get local symbol mapping
	ps.mu.RLock()
	localSymbol, exists := ps.symbolMapping[binanceSymbol]
	ps.mu.RUnlock()

	if !exists {
		ps.logger.Debug("No mapping found for Binance symbol", zap.String("binance_symbol", binanceSymbol))
		return
	}

	// Parse price and volume
	priceFloat, err := strconv.ParseFloat(price, 64)
	if err != nil {
		ps.logger.Error("Failed to parse price",
			zap.String("symbol", binanceSymbol),
			zap.String("price", price),
			zap.Error(err),
		)
		return
	}

	volumeFloat, err := strconv.ParseFloat(volume, 64)
	if err != nil {
		ps.logger.Error("Failed to parse volume",
			zap.String("symbol", binanceSymbol),
			zap.String("volume", volume),
			zap.Error(err),
		)
		return
	}

	ps.logger.Debug("Processing price update",
		zap.String("binance_symbol", binanceSymbol),
		zap.String("local_symbol", localSymbol),
		zap.Float64("price", priceFloat),
		zap.Float64("volume", volumeFloat),
	)

	// Update market price in the system
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		updateReq := dto.UpdateMarketPriceRequest{
			Symbol: localSymbol,
			Price:  priceFloat,
			Volume: volumeFloat,
		}

		if err := ps.marketUseCase.UpdateMarketPrice(ctx, updateReq); err != nil {
			ps.logger.Error("Failed to update market price",
				zap.String("symbol", localSymbol),
				zap.Float64("price", priceFloat),
				zap.Error(err),
			)
			return
		}

		// Broadcast price update via WebSocket to connected clients
		// ps.broadcastPriceUpdate(localSymbol, priceFloat, volumeFloat)

		// Process P&L monitoring for all positions
		ps.processPnLMonitoring(ctx, localSymbol, priceFloat)
	}()
}

// broadcastPriceUpdate broadcasts price updates to WebSocket clients
func (ps *PriceService) broadcastPriceUpdate(symbol string, price, volume float64) {
	priceUpdate := map[string]interface{}{
		"symbol":    symbol,
		"price":     price,
		"volume":    volume,
		"timestamp": time.Now().Unix(),
		"source":    "binance",
	}

	// Broadcast to symbol-specific channel
	ps.wsHub.BroadcastToChannel("market_"+symbol, priceUpdate)

	// Broadcast to general tickers channel
	ps.wsHub.BroadcastToChannel("tickers", priceUpdate)

	// Broadcast to price updates channel
	ps.wsHub.BroadcastToChannel("price_updates", priceUpdate)
}

// processPnLMonitoring handles P&L monitoring when price changes
func (ps *PriceService) processPnLMonitoring(ctx context.Context, symbol string, currentPrice float64) {
	if ps.pnlService == nil {
		return
	}

	// Calculate unrealized P&L for all positions
	if err := ps.pnlService.CalculateUnrealizedPnL(ctx, symbol, currentPrice); err != nil {
		ps.logger.Error("Failed to calculate unrealized P&L",
			zap.Error(err),
			zap.String("symbol", symbol),
			zap.Float64("price", currentPrice),
		)
	}

	// Process TP/SL execution checks
	if err := ps.pnlService.ProcessTPSLExecution(ctx, symbol, currentPrice); err != nil {
		ps.logger.Error("Failed to process TP/SL execution",
			zap.Error(err),
			zap.String("symbol", symbol),
			zap.Float64("price", currentPrice),
		)
	}

	// Check for liquidation conditions
	if err := ps.pnlService.CheckLiquidation(ctx, symbol, currentPrice); err != nil {
		ps.logger.Error("Failed to check liquidation",
			zap.Error(err),
			zap.String("symbol", symbol),
			zap.Float64("price", currentPrice),
		)
	}
}
