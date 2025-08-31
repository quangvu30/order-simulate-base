package repository

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	// Create creates a new order
	Create(ctx context.Context, order *entity.Order) error

	// GetByID retrieves an order by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Order, error)

	// GetByUserID retrieves all orders for a specific user
	GetByUserID(ctx context.Context, userID string) ([]*entity.Order, error)

	// GetActiveOrders retrieves all active orders
	GetActiveOrders(ctx context.Context) ([]*entity.Order, error)

	// GetActiveOrdersBySymbol retrieves active orders for a specific symbol
	GetActiveOrdersBySymbol(ctx context.Context, symbol string) ([]*entity.Order, error)

	// GetFilledOrdersBySymbol retrieves filled orders for a specific symbol
	GetFilledOrdersBySymbol(ctx context.Context, symbol string) ([]*entity.Order, error)

	// Update updates an existing order
	Update(ctx context.Context, order *entity.Order) error

	// Delete deletes an order
	Delete(ctx context.Context, id uuid.UUID) error

	// GetOrderHistory retrieves order history with pagination
	GetOrderHistory(ctx context.Context, userID string, limit, offset int) ([]*entity.Order, error)
}
