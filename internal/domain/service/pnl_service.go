package service

import (
	"context"
	"time"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// PnLService defines the interface for P&L calculations and monitoring
type PnLService interface {
	// CalculateUnrealizedPnL calculates unrealized P&L for all active positions
	CalculateUnrealizedPnL(ctx context.Context, symbol string, currentPrice float64) error

	// ProcessTPSLExecution processes Take Profit and Stop Loss executions
	ProcessTPSLExecution(ctx context.Context, symbol string, currentPrice float64) error

	// CheckLiquidation checks for liquidation conditions
	CheckLiquidation(ctx context.Context, symbol string, currentPrice float64) error

	// BroadcastPnLUpdate broadcasts P&L updates to clients
	BroadcastPnLUpdate(ctx context.Context, orderID uuid.UUID, currentPrice float64) error

	// SetOrderMonitorService sets the order monitor service (to avoid circular dependency)
	SetOrderMonitorService(orderMonitorService OrderMonitorService)
}

// pnlService implements PnLService
type pnlService struct {
	orderRepo           repository.OrderRepository
	marketRepo          repository.MarketRepository
	userRepo            repository.UserRepository
	orderMonitorService OrderMonitorService
	wsHub               *websocket.Hub
	logger              *zap.Logger
}

// NewPnLService creates a new P&L service
func NewPnLService(
	orderRepo repository.OrderRepository,
	marketRepo repository.MarketRepository,
	userRepo repository.UserRepository,
	wsHub *websocket.Hub,
	logger *zap.Logger,
) PnLService {
	return &pnlService{
		orderRepo:  orderRepo,
		marketRepo: marketRepo,
		userRepo:   userRepo,
		wsHub:      wsHub,
		logger:     logger,
	}
}

// SetOrderMonitorService sets the order monitor service to avoid circular dependency
func (s *pnlService) SetOrderMonitorService(orderMonitorService OrderMonitorService) {
	s.orderMonitorService = orderMonitorService
}

// CalculateUnrealizedPnL calculates unrealized P&L for all active positions
func (s *pnlService) CalculateUnrealizedPnL(ctx context.Context, symbol string, currentPrice float64) error {
	// Get all filled orders for the symbol
	orders, err := s.orderRepo.GetFilledOrdersBySymbol(ctx, symbol)
	if err != nil {
		s.logger.Error("Failed to get filled orders", zap.Error(err), zap.String("symbol", symbol))
		return err
	}

	s.logger.Debug("Processing PnL calculation",
		zap.String("symbol", symbol),
		zap.Float64("current_price", currentPrice),
		zap.Int("orders_count", len(orders)),
	)

	for _, order := range orders {
		// Calculate unrealized P&L
		oldPnL := order.UnrealizedPnL
		newPnL := order.CalculateUnrealizedPnL(currentPrice)

		s.logger.Debug("Order PnL calculation",
			zap.String("order_id", order.ID.String()),
			zap.String("symbol", order.Symbol),
			zap.Float64("old_pnl", oldPnL),
			zap.Float64("new_pnl", newPnL),
			zap.Float64("avg_fill_price", order.AvgFillPrice),
			zap.Float64("filled_qty", order.FilledQty),
		)

		// Update if P&L changed (reduced threshold for more frequent updates)
		if abs(newPnL-oldPnL) > 0.001 || oldPnL == 0 {
			// Update order in repository
			if err := s.orderRepo.Update(ctx, order); err != nil {
				s.logger.Error("Failed to update order P&L",
					zap.Error(err),
					zap.String("order_id", order.ID.String()),
				)
				continue
			}

			// Broadcast P&L update
			if err := s.BroadcastPnLUpdate(ctx, order.ID, currentPrice); err != nil {
				s.logger.Error("Failed to broadcast P&L update",
					zap.Error(err),
					zap.String("order_id", order.ID.String()),
				)
			}

			// Broadcast order monitor update
			if s.orderMonitorService != nil {
				s.logger.Info("Broadcasting order monitor update",
					zap.String("order_id", order.ID.String()),
					zap.String("user_id", order.UserID),
					zap.Float64("new_pnl", newPnL),
					zap.Float64("current_price", currentPrice),
				)
				if err := s.orderMonitorService.BroadcastOrderUpdate(ctx, order, "pnl", currentPrice); err != nil {
					s.logger.Error("Failed to broadcast order monitor update",
						zap.Error(err),
						zap.String("order_id", order.ID.String()),
					)
				}
			} else {
				s.logger.Warn("Order monitor service is nil, cannot broadcast update")
			}
		}
	}

	return nil
}

// ProcessTPSLExecution processes Take Profit and Stop Loss executions
func (s *pnlService) ProcessTPSLExecution(ctx context.Context, symbol string, currentPrice float64) error {
	// Get all filled orders for the symbol
	orders, err := s.orderRepo.GetFilledOrdersBySymbol(ctx, symbol)
	if err != nil {
		s.logger.Error("Failed to get filled orders", zap.Error(err), zap.String("symbol", symbol))
		return err
	}

	for _, order := range orders {
		var shouldExecute bool
		var executionType string
		var triggerPrice float64

		// Check Take Profit
		if order.ShouldTriggerTakeProfit(currentPrice) {
			shouldExecute = true
			executionType = "take_profit"
			triggerPrice = order.TakeProfit
		}

		// Check Stop Loss (only if TP not triggered)
		if !shouldExecute && order.ShouldTriggerStopLoss(currentPrice) {
			shouldExecute = true
			executionType = "stop_loss"
			triggerPrice = order.StopLoss
		}

		if shouldExecute {
			if err := s.executeTPSL(ctx, order, currentPrice, executionType, triggerPrice); err != nil {
				s.logger.Error("Failed to execute TP/SL",
					zap.Error(err),
					zap.String("order_id", order.ID.String()),
					zap.String("execution_type", executionType),
				)
			}
		}
	}

	return nil
}

// CheckLiquidation checks for liquidation conditions
func (s *pnlService) CheckLiquidation(ctx context.Context, symbol string, currentPrice float64) error {
	// Get all filled orders for the symbol
	orders, err := s.orderRepo.GetFilledOrdersBySymbol(ctx, symbol)
	if err != nil {
		s.logger.Error("Failed to get filled orders", zap.Error(err), zap.String("symbol", symbol))
		return err
	}

	for _, order := range orders {
		// Use the new leverage-based liquidation logic
		if order.ShouldLiquidate(currentPrice) {
			liquidationPrice := order.CalculateLiquidationPrice()
			if err := s.executeLiquidation(ctx, order, currentPrice, liquidationPrice); err != nil {
				s.logger.Error("Failed to execute liquidation",
					zap.Error(err),
					zap.String("order_id", order.ID.String()),
					zap.Float64("leverage", order.Leverage),
					zap.Float64("liquidation_price", liquidationPrice),
				)
			}
		}
	}

	return nil
}

// BroadcastPnLUpdate broadcasts P&L updates to clients
func (s *pnlService) BroadcastPnLUpdate(ctx context.Context, orderID uuid.UUID, currentPrice float64) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}

	pnlUpdate := dto.PnLUpdateRequest{
		OrderID:       order.ID,
		Symbol:        order.Symbol,
		UserID:        order.UserID,
		UnrealizedPnL: order.UnrealizedPnL,
		RealizedPnL:   order.RealizedPnL,
		CurrentPrice:  currentPrice,
		Timestamp:     time.Now().Unix(),
	}

	// Broadcast to user-specific channel
	s.wsHub.BroadcastToChannel("pnl_"+order.UserID, pnlUpdate)

	// Broadcast to symbol-specific channel
	s.wsHub.BroadcastToChannel("pnl_"+order.Symbol, pnlUpdate)

	return nil
}

// executeTPSL executes Take Profit or Stop Loss
func (s *pnlService) executeTPSL(ctx context.Context, order *entity.Order, currentPrice float64, executionType string, triggerPrice float64) error {
	// Calculate realized P&L
	order.UpdateRealizedPnL(currentPrice, order.FilledQty)

	// Mark order as cancelled (position closed)
	order.Status = entity.OrderStatusCancelled
	order.UpdatedAt = time.Now()

	// Update order in repository
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return err
	}

	// Create execution event
	executionEvent := dto.TPSLExecutionEvent{
		OrderID:       order.ID,
		Symbol:        order.Symbol,
		UserID:        order.UserID,
		ExecutionType: executionType,
		TriggerPrice:  triggerPrice,
		ExecutedPrice: currentPrice,
		Quantity:      order.FilledQty,
		RealizedPnL:   order.RealizedPnL,
		Timestamp:     time.Now().Unix(),
	}

	// Broadcast execution event
	s.wsHub.BroadcastToChannel("tpsl_"+order.UserID, executionEvent)
	s.wsHub.BroadcastToChannel("tpsl_"+order.Symbol, executionEvent)

	s.logger.Info("TP/SL executed",
		zap.String("order_id", order.ID.String()),
		zap.String("execution_type", executionType),
		zap.Float64("trigger_price", triggerPrice),
		zap.Float64("executed_price", currentPrice),
		zap.Float64("realized_pnl", order.RealizedPnL),
	)

	return nil
}

// executeLiquidation executes liquidation
func (s *pnlService) executeLiquidation(ctx context.Context, order *entity.Order, currentPrice, liquidationPrice float64) error {
	// Calculate realized P&L
	order.UpdateRealizedPnL(currentPrice, order.FilledQty)

	// Mark order as cancelled (position liquidated)
	order.Status = entity.OrderStatusCancelled
	order.UpdatedAt = time.Now()

	// Update order in repository
	if err := s.orderRepo.Update(ctx, order); err != nil {
		return err
	}

	// Create liquidation alert
	liquidationAlert := dto.LiquidationAlert{
		OrderID:          order.ID,
		Symbol:           order.Symbol,
		UserID:           order.UserID,
		CurrentPrice:     currentPrice,
		LiquidationPrice: liquidationPrice,
		Timestamp:        time.Now().Unix(),
	}

	// Broadcast liquidation alert
	s.wsHub.BroadcastToChannel("liquidation_"+order.UserID, liquidationAlert)
	s.wsHub.BroadcastToChannel("liquidation_"+order.Symbol, liquidationAlert)

	s.logger.Warn("Position liquidated",
		zap.String("order_id", order.ID.String()),
		zap.Float64("current_price", currentPrice),
		zap.Float64("liquidation_price", liquidationPrice),
		zap.Float64("realized_pnl", order.RealizedPnL),
	)

	return nil
}

// abs returns the absolute value of a float64
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
