package usecase

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/service"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// OrderUseCase defines the interface for order use cases
type OrderUseCase interface {
	CreateOrder(ctx context.Context, req dto.CreateOrderRequest) (*dto.OrderResponse, error)
	CancelOrder(ctx context.Context, req dto.CancelOrderRequest) error
	GetOrderHistory(ctx context.Context, req dto.OrderHistoryRequest) (*dto.OrderHistoryResponse, error)
	GetOrderBook(ctx context.Context, symbol string) (*dto.OrderBookResponse, error)
	GetOrderByID(ctx context.Context, orderID uuid.UUID) (*dto.OrderResponse, error)
	GetUserOrderMonitor(ctx context.Context, req dto.UserOrderMonitorRequest) (*dto.UserOrderMonitorResponse, error)
}

// orderUseCase implements OrderUseCase
type orderUseCase struct {
	orderService        service.OrderService
	orderMonitorService service.OrderMonitorService
	wsHub               *websocket.Hub
	logger              *zap.Logger
}

// NewOrderUseCase creates a new order use case
func NewOrderUseCase(
	orderService service.OrderService,
	orderMonitorService service.OrderMonitorService,
	wsHub *websocket.Hub,
	logger *zap.Logger,
) OrderUseCase {
	return &orderUseCase{
		orderService:        orderService,
		orderMonitorService: orderMonitorService,
		wsHub:               wsHub,
		logger:              logger,
	}
}

// CreateOrder creates a new order
func (uc *orderUseCase) CreateOrder(ctx context.Context, req dto.CreateOrderRequest) (*dto.OrderResponse, error) {
	// Create order entity with TP/SL and leverage if provided
	var order *entity.Order
	if req.TakeProfit > 0 || req.StopLoss > 0 || req.Leverage > 0 {
		if req.Leverage > 0 {
			order = entity.NewOrderWithTPSLAndLeverage(
				req.Symbol,
				req.Side,
				req.Type,
				req.Quantity,
				req.Price,
				req.TakeProfit,
				req.StopLoss,
				req.Leverage,
				req.UserID,
			)
		} else {
			order = entity.NewOrderWithTPSL(
				req.Symbol,
				req.Side,
				req.Type,
				req.Quantity,
				req.Price,
				req.TakeProfit,
				req.StopLoss,
				req.UserID,
			)
		}
	} else {
		order = entity.NewOrder(
			req.Symbol,
			req.Side,
			req.Type,
			req.Quantity,
			req.Price,
			req.UserID,
		)
	}

	if req.StopPrice > 0 {
		order.StopPrice = req.StopPrice
	}

	// Place the order
	if err := uc.orderService.PlaceOrder(ctx, order); err != nil {
		uc.logger.Error("Failed to place order",
			zap.Error(err),
			zap.String("user_id", req.UserID),
			zap.String("symbol", req.Symbol),
		)
		return nil, err
	}

	uc.logger.Info("Order placed successfully",
		zap.String("order_id", order.ID.String()),
		zap.String("user_id", req.UserID),
		zap.String("symbol", req.Symbol),
		zap.String("side", string(req.Side)),
		zap.Float64("quantity", req.Quantity),
	)

	// Convert to response
	response := dto.ToOrderResponse(order)

	// Broadcast order update via WebSocket
	uc.wsHub.BroadcastToUser(req.UserID, response, websocket.MessageTypeOrderUpdate)
	uc.wsHub.BroadcastToChannel("orderbook_"+req.Symbol, response)

	// Broadcast to order monitor
	if uc.orderMonitorService != nil {
		if err := uc.orderMonitorService.BroadcastOrderUpdate(ctx, order, "created", 0); err != nil {
			uc.logger.Warn("Failed to broadcast order monitor update", zap.Error(err))
		}
	}

	return &response, nil
}

// CancelOrder cancels an existing order
func (uc *orderUseCase) CancelOrder(ctx context.Context, req dto.CancelOrderRequest) error {
	if err := uc.orderService.CancelOrder(ctx, req.OrderID, req.UserID); err != nil {
		uc.logger.Error("Failed to cancel order",
			zap.Error(err),
			zap.String("order_id", req.OrderID.String()),
			zap.String("user_id", req.UserID),
		)
		return err
	}

	uc.logger.Info("Order cancelled successfully",
		zap.String("order_id", req.OrderID.String()),
		zap.String("user_id", req.UserID),
	)

	// Broadcast cancellation via WebSocket
	cancelMsg := map[string]interface{}{
		"order_id": req.OrderID,
		"status":   entity.OrderStatusCancelled,
	}
	uc.wsHub.BroadcastToUser(req.UserID, cancelMsg, websocket.MessageTypeOrderUpdate)

	return nil
}

// GetOrderHistory retrieves order history for a user
func (uc *orderUseCase) GetOrderHistory(ctx context.Context, req dto.OrderHistoryRequest) (*dto.OrderHistoryResponse, error) {
	limit := req.Limit
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	offset := req.Offset
	if offset < 0 {
		offset = 0
	}

	// This would typically involve calling a repository method
	// For now, we'll return an empty response as a placeholder
	response := &dto.OrderHistoryResponse{
		Orders: []dto.OrderResponse{},
		Total:  0,
		Limit:  limit,
		Offset: offset,
	}

	uc.logger.Info("Retrieved order history",
		zap.String("user_id", req.UserID),
		zap.Int("limit", limit),
		zap.Int("offset", offset),
	)

	return response, nil
}

// GetOrderBook retrieves the order book for a symbol
func (uc *orderUseCase) GetOrderBook(ctx context.Context, symbol string) (*dto.OrderBookResponse, error) {
	orderBook, err := uc.orderService.GetOrderBook(ctx, symbol)
	if err != nil {
		uc.logger.Error("Failed to get order book",
			zap.Error(err),
			zap.String("symbol", symbol),
		)
		return nil, err
	}

	// Convert to DTO
	response := &dto.OrderBookResponse{
		Symbol: orderBook.Symbol,
		Bids:   make([]dto.OrderBookItem, len(orderBook.Bids)),
		Asks:   make([]dto.OrderBookItem, len(orderBook.Asks)),
	}

	for i, bid := range orderBook.Bids {
		response.Bids[i] = dto.OrderBookItem{
			Price:    bid.Price,
			Quantity: bid.Quantity,
			Count:    bid.Count,
		}
	}

	for i, ask := range orderBook.Asks {
		response.Asks[i] = dto.OrderBookItem{
			Price:    ask.Price,
			Quantity: ask.Quantity,
			Count:    ask.Count,
		}
	}

	return response, nil
}

// GetOrderByID retrieves an order by ID
func (uc *orderUseCase) GetOrderByID(ctx context.Context, orderID uuid.UUID) (*dto.OrderResponse, error) {
	// This would typically call the order service/repository
	// For now, return a placeholder error
	uc.logger.Info("Getting order by ID",
		zap.String("order_id", orderID.String()),
	)

	return nil, entity.ErrOrderNotFound
}

// GetUserOrderMonitor retrieves user's order monitor with real-time data
func (uc *orderUseCase) GetUserOrderMonitor(ctx context.Context, req dto.UserOrderMonitorRequest) (*dto.UserOrderMonitorResponse, error) {
	if uc.orderMonitorService == nil {
		uc.logger.Error("Order monitor service not available")
		return nil, entity.ErrOrderNotFound
	}

	response, err := uc.orderMonitorService.GetUserOrderMonitor(ctx, req.UserID, req.Status)
	if err != nil {
		uc.logger.Error("Failed to get user order monitor",
			zap.Error(err),
			zap.String("user_id", req.UserID),
			zap.String("status", req.Status),
		)
		return nil, err
	}

	uc.logger.Info("Retrieved user order monitor",
		zap.String("user_id", req.UserID),
		zap.String("status", req.Status),
		zap.Int("total_orders", response.TotalOrders),
		zap.Float64("total_pnl", response.TotalPnL),
	)

	return response, nil
}
