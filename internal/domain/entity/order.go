package entity

import (
	"time"

	"github.com/google/uuid"
)

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeMarket OrderType = "market"
	OrderTypeLimit  OrderType = "limit"
	OrderTypeStop   OrderType = "stop"
)

// OrderSide represents the side of the order
type OrderSide string

const (
	OrderSideBuy  OrderSide = "buy"
	OrderSideSell OrderSide = "sell"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPartial   OrderStatus = "partial"
	OrderStatusFilled    OrderStatus = "filled"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusRejected  OrderStatus = "rejected"
)

// Order represents a trading order entity
type Order struct {
	ID            uuid.UUID   `json:"id"`
	Symbol        string      `json:"symbol"`
	Side          OrderSide   `json:"side"`
	Type          OrderType   `json:"type"`
	Quantity      float64     `json:"quantity"`
	Price         float64     `json:"price"`
	StopPrice     float64     `json:"stop_price,omitempty"`
	TakeProfit    float64     `json:"take_profit,omitempty"` // Take Profit price
	StopLoss      float64     `json:"stop_loss,omitempty"`   // Stop Loss price
	Leverage      float64     `json:"leverage,omitempty"`    // Leverage multiplier (1x = no leverage)
	Status        OrderStatus `json:"status"`
	FilledQty     float64     `json:"filled_qty"`
	RemainingQty  float64     `json:"remaining_qty"`
	AvgFillPrice  float64     `json:"avg_fill_price"`
	UnrealizedPnL float64     `json:"unrealized_pnl"` // Unrealized P&L
	RealizedPnL   float64     `json:"realized_pnl"`   // Realized P&L
	UserID        string      `json:"user_id"`
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	ExecutedAt    *time.Time  `json:"executed_at,omitempty"`
}

// NewOrder creates a new order
func NewOrder(symbol string, side OrderSide, orderType OrderType, quantity, price float64, userID string) *Order {
	now := time.Now()
	return &Order{
		ID:            uuid.New(),
		Symbol:        symbol,
		Side:          side,
		Type:          orderType,
		Quantity:      quantity,
		Price:         price,
		Leverage:      1.0, // Default to 1x leverage (no leverage)
		Status:        OrderStatusPending,
		FilledQty:     0,
		RemainingQty:  quantity,
		UnrealizedPnL: 0,
		RealizedPnL:   0,
		UserID:        userID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// NewOrderWithTPSL creates a new order with Take Profit and Stop Loss
func NewOrderWithTPSL(symbol string, side OrderSide, orderType OrderType, quantity, price, takeProfit, stopLoss float64, userID string) *Order {
	order := NewOrder(symbol, side, orderType, quantity, price, userID)
	order.TakeProfit = takeProfit
	order.StopLoss = stopLoss
	return order
}

// NewOrderWithLeverage creates a new order with leverage
func NewOrderWithLeverage(symbol string, side OrderSide, orderType OrderType, quantity, price, leverage float64, userID string) *Order {
	order := NewOrder(symbol, side, orderType, quantity, price, userID)
	if leverage > 0 {
		order.Leverage = leverage
	}
	return order
}

// NewOrderWithTPSLAndLeverage creates a new order with Take Profit, Stop Loss, and Leverage
func NewOrderWithTPSLAndLeverage(symbol string, side OrderSide, orderType OrderType, quantity, price, takeProfit, stopLoss, leverage float64, userID string) *Order {
	order := NewOrder(symbol, side, orderType, quantity, price, userID)
	order.TakeProfit = takeProfit
	order.StopLoss = stopLoss
	if leverage > 0 {
		order.Leverage = leverage
	}
	return order
}

// IsActive returns true if the order is still active
func (o *Order) IsActive() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusPartial
}

// CanCancel returns true if the order can be cancelled
func (o *Order) CanCancel() bool {
	return o.IsActive()
}

// Fill partially or fully fills the order
func (o *Order) Fill(quantity, price float64) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	if o.RemainingQty < quantity {
		return ErrInsufficientQuantity
	}

	o.FilledQty += quantity
	o.RemainingQty -= quantity
	o.AvgFillPrice = ((o.AvgFillPrice * (o.FilledQty - quantity)) + (price * quantity)) / o.FilledQty
	o.UpdatedAt = time.Now()

	if o.RemainingQty == 0 {
		o.Status = OrderStatusFilled
		now := time.Now()
		o.ExecutedAt = &now
	} else {
		o.Status = OrderStatusPartial
	}

	return nil
}

// Cancel cancels the order
func (o *Order) Cancel() error {
	if !o.CanCancel() {
		return ErrCannotCancelOrder
	}

	o.Status = OrderStatusCancelled
	o.UpdatedAt = time.Now()
	return nil
}

// CalculateUnrealizedPnL calculates unrealized P&L based on current market price with leverage
func (o *Order) CalculateUnrealizedPnL(currentPrice float64) float64 {
	if o.Status != OrderStatusFilled && o.Status != OrderStatusPartial {
		return 0
	}

	if o.FilledQty == 0 {
		return 0
	}

	// Ensure leverage is at least 1x
	leverage := o.Leverage
	if leverage <= 0 {
		leverage = 1.0
	}

	var pnl float64
	if o.Side == OrderSideBuy {
		// Long position: PnL = (current_price - avg_fill_price) * quantity * leverage
		pnl = (currentPrice - o.AvgFillPrice) * o.FilledQty * leverage
	} else {
		// Short position: PnL = (avg_fill_price - current_price) * quantity * leverage
		pnl = (o.AvgFillPrice - currentPrice) * o.FilledQty * leverage
	}

	o.UnrealizedPnL = pnl
	return pnl
}

// UpdateRealizedPnL updates realized P&L when position is closed with leverage
func (o *Order) UpdateRealizedPnL(closePrice float64, closedQuantity float64) {
	// Ensure leverage is at least 1x
	leverage := o.Leverage
	if leverage <= 0 {
		leverage = 1.0
	}

	var pnl float64
	if o.Side == OrderSideBuy {
		// Long position closed: PnL = (close_price - avg_fill_price) * quantity * leverage
		pnl = (closePrice - o.AvgFillPrice) * closedQuantity * leverage
	} else {
		// Short position closed: PnL = (avg_fill_price - close_price) * quantity * leverage
		pnl = (o.AvgFillPrice - closePrice) * closedQuantity * leverage
	}

	o.RealizedPnL += pnl
	o.UpdatedAt = time.Now()
}

// ShouldTriggerTakeProfit checks if take profit should be triggered
func (o *Order) ShouldTriggerTakeProfit(currentPrice float64) bool {
	if o.TakeProfit == 0 || o.Status != OrderStatusFilled {
		return false
	}

	if o.Side == OrderSideBuy {
		// Long position: trigger when current price >= take profit
		return currentPrice >= o.TakeProfit
	} else {
		// Short position: trigger when current price <= take profit
		return currentPrice <= o.TakeProfit
	}
}

// ShouldTriggerStopLoss checks if stop loss should be triggered
func (o *Order) ShouldTriggerStopLoss(currentPrice float64) bool {
	if o.StopLoss == 0 || o.Status != OrderStatusFilled {
		return false
	}

	if o.Side == OrderSideBuy {
		// Long position: trigger when current price <= stop loss
		return currentPrice <= o.StopLoss
	} else {
		// Short position: trigger when current price >= stop loss
		return currentPrice >= o.StopLoss
	}
}

// CalculateLiquidationPrice calculates liquidation price based on leverage and entry price
func (o *Order) CalculateLiquidationPrice() float64 {
	if o.Status != OrderStatusFilled || o.Leverage <= 1.0 {
		return 0 // No liquidation for spot trading or 1x leverage
	}

	// Liquidation occurs when loss reaches 100% of margin (initial investment / leverage)
	// For simplicity, we assume 100% liquidation threshold
	liquidationThreshold := 1.0 / o.Leverage

	if o.Side == OrderSideBuy {
		// Long position: liquidation_price = entry_price * (1 - liquidation_threshold)
		return o.AvgFillPrice * (1.0 - liquidationThreshold)
	} else {
		// Short position: liquidation_price = entry_price * (1 + liquidation_threshold)
		return o.AvgFillPrice * (1.0 + liquidationThreshold)
	}
}

// ShouldLiquidate checks if position should be liquidated based on leverage and current price
func (o *Order) ShouldLiquidate(currentPrice float64) bool {
	if o.Status != OrderStatusFilled || o.Leverage <= 1.0 {
		return false // No liquidation for spot trading
	}

	liquidationPrice := o.CalculateLiquidationPrice()
	if liquidationPrice == 0 {
		return false
	}

	if o.Side == OrderSideBuy {
		// Long position: liquidate when current price <= liquidation price
		return currentPrice <= liquidationPrice
	} else {
		// Short position: liquidate when current price >= liquidation price
		return currentPrice >= liquidationPrice
	}
}
