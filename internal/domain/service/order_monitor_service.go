package service

import (
	"context"
	"time"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"go.uber.org/zap"
)

// OrderMonitorService defines the interface for order monitoring
type OrderMonitorService interface {
	// GetUserOrderMonitor gets user's order monitor with real-time data
	GetUserOrderMonitor(ctx context.Context, userID string, status string) (*dto.UserOrderMonitorResponse, error)

	// BroadcastOrderUpdate broadcasts order updates to monitoring clients
	BroadcastOrderUpdate(ctx context.Context, order *entity.Order, updateType string, currentPrice float64) error

	// SubscribeToUserOrderUpdates subscribes a user to their order updates
	SubscribeToUserOrderUpdates(userID string) string

	// GetCurrentPrices gets current market prices for symbols
	GetCurrentPrices(ctx context.Context, symbols []string) (map[string]float64, error)
}

// orderMonitorService implements OrderMonitorService
type orderMonitorService struct {
	orderRepo  repository.OrderRepository
	marketRepo repository.MarketRepository
	wsHub      *websocket.Hub
	logger     *zap.Logger
}

// NewOrderMonitorService creates a new order monitor service
func NewOrderMonitorService(
	orderRepo repository.OrderRepository,
	marketRepo repository.MarketRepository,
	wsHub *websocket.Hub,
	logger *zap.Logger,
) OrderMonitorService {
	return &orderMonitorService{
		orderRepo:  orderRepo,
		marketRepo: marketRepo,
		wsHub:      wsHub,
		logger:     logger,
	}
}

// GetUserOrderMonitor gets user's order monitor with real-time data
func (s *orderMonitorService) GetUserOrderMonitor(ctx context.Context, userID string, status string) (*dto.UserOrderMonitorResponse, error) {
	// Get user's orders
	orders, err := s.orderRepo.GetByUserID(ctx, userID)
	if err != nil {
		s.logger.Error("Failed to get user orders", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}

	// Filter orders based on status if specified
	filteredOrders := s.filterOrdersByStatus(orders, status)

	// Get current prices for all symbols
	symbols := s.extractSymbols(filteredOrders)
	priceMap, err := s.GetCurrentPrices(ctx, symbols)
	if err != nil {
		s.logger.Warn("Failed to get current prices, using last known prices", zap.Error(err))
		// Use last known prices from market repository
		priceMap = s.getLastKnownPrices(ctx, symbols)
	}

	// Update unrealized PnL for filled orders
	s.updateUnrealizedPnL(filteredOrders, priceMap)

	// Convert to monitor items
	monitorItems := dto.ToOrderMonitorItemSlice(filteredOrders, priceMap)

	// Calculate totals
	totalPnL := s.calculateTotalPnL(monitorItems)
	activeCount := s.countActiveOrders(filteredOrders)

	response := &dto.UserOrderMonitorResponse{
		UserID:       userID,
		Orders:       monitorItems,
		TotalOrders:  len(monitorItems),
		ActiveOrders: activeCount,
		TotalPnL:     totalPnL,
		Timestamp:    time.Now(),
	}

	s.logger.Info("Generated user order monitor",
		zap.String("user_id", userID),
		zap.Int("total_orders", len(monitorItems)),
		zap.Int("active_orders", activeCount),
		zap.Float64("total_pnl", totalPnL),
	)

	return response, nil
}

// BroadcastOrderUpdate broadcasts order updates to monitoring clients
func (s *orderMonitorService) BroadcastOrderUpdate(ctx context.Context, order *entity.Order, updateType string, currentPrice float64) error {
	// Create monitor item with current price
	monitorItem := dto.ToOrderMonitorItem(order, currentPrice)

	// Create update message
	update := dto.OrderMonitorUpdate{
		UserID:     order.UserID,
		OrderID:    order.ID,
		Order:      monitorItem,
		UpdateType: updateType,
		Timestamp:  time.Now().Unix(),
	}

	// Broadcast to user-specific order monitor channel
	channelName := s.SubscribeToUserOrderUpdates(order.UserID)
	s.wsHub.BroadcastToChannel(channelName, update)

	s.logger.Debug("Broadcasted order update",
		zap.String("user_id", order.UserID),
		zap.String("order_id", order.ID.String()),
		zap.String("update_type", updateType),
		zap.String("channel", channelName),
	)

	return nil
}

// SubscribeToUserOrderUpdates returns the channel name for user order updates
func (s *orderMonitorService) SubscribeToUserOrderUpdates(userID string) string {
	return "order_monitor_" + userID
}

// GetCurrentPrices gets current market prices for symbols
func (s *orderMonitorService) GetCurrentPrices(ctx context.Context, symbols []string) (map[string]float64, error) {
	priceMap := make(map[string]float64)

	for _, symbol := range symbols {
		market, err := s.marketRepo.GetBySymbol(ctx, symbol)
		if err != nil {
			s.logger.Warn("Failed to get market for symbol", zap.String("symbol", symbol), zap.Error(err))
			continue
		}
		priceMap[symbol] = market.LastPrice
	}

	return priceMap, nil
}

// filterOrdersByStatus filters orders based on status
func (s *orderMonitorService) filterOrdersByStatus(orders []*entity.Order, status string) []*entity.Order {
	if status == "" || status == "all" {
		return orders
	}

	var filtered []*entity.Order
	for _, order := range orders {
		switch status {
		case "active":
			if order.IsActive() {
				filtered = append(filtered, order)
			}
		case "filled":
			if order.Status == entity.OrderStatusFilled {
				filtered = append(filtered, order)
			}
		case "pending":
			if order.Status == entity.OrderStatusPending {
				filtered = append(filtered, order)
			}
		case "cancelled":
			if order.Status == entity.OrderStatusCancelled {
				filtered = append(filtered, order)
			}
		default:
			// If unknown status, include all orders
			filtered = append(filtered, order)
		}
	}

	return filtered
}

// extractSymbols extracts unique symbols from orders
func (s *orderMonitorService) extractSymbols(orders []*entity.Order) []string {
	symbolMap := make(map[string]bool)
	for _, order := range orders {
		symbolMap[order.Symbol] = true
	}

	symbols := make([]string, 0, len(symbolMap))
	for symbol := range symbolMap {
		symbols = append(symbols, symbol)
	}

	return symbols
}

// getLastKnownPrices gets last known prices from market repository
func (s *orderMonitorService) getLastKnownPrices(ctx context.Context, symbols []string) map[string]float64 {
	priceMap := make(map[string]float64)

	for _, symbol := range symbols {
		market, err := s.marketRepo.GetBySymbol(ctx, symbol)
		if err == nil {
			priceMap[symbol] = market.LastPrice
		} else {
			// Fallback to a default price if market not found
			priceMap[symbol] = 0
		}
	}

	return priceMap
}

// updateUnrealizedPnL updates unrealized PnL for filled orders
func (s *orderMonitorService) updateUnrealizedPnL(orders []*entity.Order, priceMap map[string]float64) {
	for _, order := range orders {
		if currentPrice, exists := priceMap[order.Symbol]; exists && currentPrice > 0 {
			order.CalculateUnrealizedPnL(currentPrice)
		}
	}
}

// calculateTotalPnL calculates total PnL from monitor items
func (s *orderMonitorService) calculateTotalPnL(items []dto.OrderMonitorItem) float64 {
	var total float64
	for _, item := range items {
		total += item.UnrealizedPnL + item.RealizedPnL
	}
	return total
}

// countActiveOrders counts active orders
func (s *orderMonitorService) countActiveOrders(orders []*entity.Order) int {
	count := 0
	for _, order := range orders {
		if order.IsActive() {
			count++
		}
	}
	return count
}
