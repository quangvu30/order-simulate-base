package dto

import (
	"time"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// CreateOrderRequest represents a request to create a new order
type CreateOrderRequest struct {
	Symbol     string           `json:"symbol" binding:"required"`
	Side       entity.OrderSide `json:"side" binding:"required"`
	Type       entity.OrderType `json:"type" binding:"required"`
	Quantity   float64          `json:"quantity" binding:"required,gt=0"`
	Price      float64          `json:"price,omitempty"`
	StopPrice  float64          `json:"stop_price,omitempty"`
	TakeProfit float64          `json:"take_profit,omitempty"`
	StopLoss   float64          `json:"stop_loss,omitempty"`
	Leverage   float64          `json:"leverage,omitempty"`
	UserID     string           `json:"user_id" binding:"required"`
}

// OrderResponse represents an order response
type OrderResponse struct {
	ID            uuid.UUID          `json:"id"`
	Symbol        string             `json:"symbol"`
	Side          entity.OrderSide   `json:"side"`
	Type          entity.OrderType   `json:"type"`
	Quantity      float64            `json:"quantity"`
	Price         float64            `json:"price"`
	StopPrice     float64            `json:"stop_price,omitempty"`
	TakeProfit    float64            `json:"take_profit,omitempty"`
	StopLoss      float64            `json:"stop_loss,omitempty"`
	Leverage      float64            `json:"leverage,omitempty"`
	Status        entity.OrderStatus `json:"status"`
	FilledQty     float64            `json:"filled_qty"`
	RemainingQty  float64            `json:"remaining_qty"`
	AvgFillPrice  float64            `json:"avg_fill_price"`
	UnrealizedPnL float64            `json:"unrealized_pnl"`
	RealizedPnL   float64            `json:"realized_pnl"`
	UserID        string             `json:"user_id"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	ExecutedAt    *time.Time         `json:"executed_at,omitempty"`
}

// CancelOrderRequest represents a request to cancel an order
type CancelOrderRequest struct {
	OrderID uuid.UUID `json:"order_id" binding:"required"`
	UserID  string    `json:"user_id" binding:"required"`
}

// OrderHistoryRequest represents a request for order history
type OrderHistoryRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
}

// OrderHistoryResponse represents order history response
type OrderHistoryResponse struct {
	Orders []OrderResponse `json:"orders"`
	Total  int             `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

// OrderBookResponse represents order book response
type OrderBookResponse struct {
	Symbol string          `json:"symbol"`
	Bids   []OrderBookItem `json:"bids"`
	Asks   []OrderBookItem `json:"asks"`
}

// OrderBookItem represents an item in the order book
type OrderBookItem struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
	Count    int     `json:"count"`
}

// ToOrderResponse converts entity.Order to OrderResponse
func ToOrderResponse(order *entity.Order) OrderResponse {
	return OrderResponse{
		ID:            order.ID,
		Symbol:        order.Symbol,
		Side:          order.Side,
		Type:          order.Type,
		Quantity:      order.Quantity,
		Price:         order.Price,
		StopPrice:     order.StopPrice,
		TakeProfit:    order.TakeProfit,
		StopLoss:      order.StopLoss,
		Leverage:      order.Leverage,
		Status:        order.Status,
		FilledQty:     order.FilledQty,
		RemainingQty:  order.RemainingQty,
		AvgFillPrice:  order.AvgFillPrice,
		UnrealizedPnL: order.UnrealizedPnL,
		RealizedPnL:   order.RealizedPnL,
		UserID:        order.UserID,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
		ExecutedAt:    order.ExecutedAt,
	}
}

// ToOrderResponseSlice converts slice of entity.Order to slice of OrderResponse
func ToOrderResponseSlice(orders []*entity.Order) []OrderResponse {
	responses := make([]OrderResponse, len(orders))
	for i, order := range orders {
		responses[i] = ToOrderResponse(order)
	}
	return responses
}

// PnLUpdateRequest represents a P&L update broadcast
type PnLUpdateRequest struct {
	OrderID       uuid.UUID `json:"order_id"`
	Symbol        string    `json:"symbol"`
	UserID        string    `json:"user_id"`
	UnrealizedPnL float64   `json:"unrealized_pnl"`
	RealizedPnL   float64   `json:"realized_pnl"`
	CurrentPrice  float64   `json:"current_price"`
	Timestamp     int64     `json:"timestamp"`
}

// LiquidationAlert represents a liquidation alert
type LiquidationAlert struct {
	OrderID          uuid.UUID `json:"order_id"`
	Symbol           string    `json:"symbol"`
	UserID           string    `json:"user_id"`
	CurrentPrice     float64   `json:"current_price"`
	LiquidationPrice float64   `json:"liquidation_price"`
	Timestamp        int64     `json:"timestamp"`
}

// TPSLExecutionEvent represents a TP/SL execution event
type TPSLExecutionEvent struct {
	OrderID       uuid.UUID `json:"order_id"`
	Symbol        string    `json:"symbol"`
	UserID        string    `json:"user_id"`
	ExecutionType string    `json:"execution_type"` // "take_profit" or "stop_loss"
	TriggerPrice  float64   `json:"trigger_price"`
	ExecutedPrice float64   `json:"executed_price"`
	Quantity      float64   `json:"quantity"`
	RealizedPnL   float64   `json:"realized_pnl"`
	Timestamp     int64     `json:"timestamp"`
}

// UserOrderMonitorRequest represents a request to get user's order monitor
type UserOrderMonitorRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Status string `json:"status,omitempty"` // "active", "filled", "all"
}

// OrderMonitorItem represents an order in the monitor with real-time data
type OrderMonitorItem struct {
	ID               uuid.UUID          `json:"id"`
	Symbol           string             `json:"symbol"`
	Side             entity.OrderSide   `json:"side"`
	Type             entity.OrderType   `json:"type"`
	Quantity         float64            `json:"quantity"`
	Price            float64            `json:"price"`
	TakeProfit       float64            `json:"take_profit,omitempty"`
	StopLoss         float64            `json:"stop_loss,omitempty"`
	Leverage         float64            `json:"leverage,omitempty"`
	LiquidationPrice float64            `json:"liquidation_price,omitempty"`
	Status           entity.OrderStatus `json:"status"`
	FilledQty        float64            `json:"filled_qty"`
	RemainingQty     float64            `json:"remaining_qty"`
	AvgFillPrice     float64            `json:"avg_fill_price"`
	UnrealizedPnL    float64            `json:"unrealized_pnl"`
	RealizedPnL      float64            `json:"realized_pnl"`
	CurrentPrice     float64            `json:"current_price,omitempty"`
	PnLPercentage    float64            `json:"pnl_percentage,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
	LastPriceUpdate  time.Time          `json:"last_price_update,omitempty"`
}

// UserOrderMonitorResponse represents the response for user order monitor
type UserOrderMonitorResponse struct {
	UserID       string             `json:"user_id"`
	Orders       []OrderMonitorItem `json:"orders"`
	TotalOrders  int                `json:"total_orders"`
	ActiveOrders int                `json:"active_orders"`
	TotalPnL     float64            `json:"total_pnl"`
	Timestamp    time.Time          `json:"timestamp"`
}

// OrderMonitorUpdate represents a real-time order update
type OrderMonitorUpdate struct {
	UserID     string           `json:"user_id"`
	OrderID    uuid.UUID        `json:"order_id"`
	Order      OrderMonitorItem `json:"order"`
	UpdateType string           `json:"update_type"` // "pnl", "status", "fill", "created", "cancelled"
	Timestamp  int64            `json:"timestamp"`
}

// ToOrderMonitorItem converts entity.Order to OrderMonitorItem with current price
func ToOrderMonitorItem(order *entity.Order, currentPrice float64) OrderMonitorItem {
	item := OrderMonitorItem{
		ID:               order.ID,
		Symbol:           order.Symbol,
		Side:             order.Side,
		Type:             order.Type,
		Quantity:         order.Quantity,
		Price:            order.Price,
		TakeProfit:       order.TakeProfit,
		StopLoss:         order.StopLoss,
		Leverage:         order.Leverage,
		LiquidationPrice: order.CalculateLiquidationPrice(),
		Status:           order.Status,
		FilledQty:        order.FilledQty,
		RemainingQty:     order.RemainingQty,
		AvgFillPrice:     order.AvgFillPrice,
		UnrealizedPnL:    order.UnrealizedPnL,
		RealizedPnL:      order.RealizedPnL,
		CurrentPrice:     currentPrice,
		CreatedAt:        order.CreatedAt,
		UpdatedAt:        order.UpdatedAt,
		LastPriceUpdate:  time.Now(),
	}

	// Calculate PnL percentage if order is filled (considering leverage)
	if order.Status == entity.OrderStatusFilled && order.AvgFillPrice > 0 {
		// For leveraged positions, PnL percentage is based on margin (not full position size)
		leverage := order.Leverage
		if leverage <= 0 {
			leverage = 1.0
		}
		marginUsed := (order.AvgFillPrice * order.FilledQty) / leverage
		if marginUsed > 0 {
			item.PnLPercentage = (order.UnrealizedPnL / marginUsed) * 100
		}
	}

	return item
}

// ToOrderMonitorItemSlice converts slice of entity.Order to slice of OrderMonitorItem
func ToOrderMonitorItemSlice(orders []*entity.Order, priceMap map[string]float64) []OrderMonitorItem {
	items := make([]OrderMonitorItem, len(orders))
	for i, order := range orders {
		currentPrice := priceMap[order.Symbol]
		items[i] = ToOrderMonitorItem(order, currentPrice)
	}
	return items
}
