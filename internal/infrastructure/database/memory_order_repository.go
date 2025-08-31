package database

import (
	"context"
	"sort"
	"sync"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/google/uuid"
)

// memoryOrderRepository implements OrderRepository using in-memory storage
type memoryOrderRepository struct {
	orders map[uuid.UUID]*entity.Order
	mu     sync.RWMutex
}

// NewMemoryOrderRepository creates a new in-memory order repository
func NewMemoryOrderRepository() repository.OrderRepository {
	return &memoryOrderRepository{
		orders: make(map[uuid.UUID]*entity.Order),
	}
}

// Create creates a new order
func (r *memoryOrderRepository) Create(ctx context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orders[order.ID] = order
	return nil
}

// GetByID retrieves an order by ID
func (r *memoryOrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, exists := r.orders[id]
	if !exists {
		return nil, entity.ErrOrderNotFound
	}

	// Return a copy to prevent external modifications
	orderCopy := *order
	return &orderCopy, nil
}

// GetByUserID retrieves all orders for a specific user
func (r *memoryOrderRepository) GetByUserID(ctx context.Context, userID string) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var userOrders []*entity.Order
	for _, order := range r.orders {
		if order.UserID == userID {
			orderCopy := *order
			userOrders = append(userOrders, &orderCopy)
		}
	}

	// Sort by creation time (newest first)
	sort.Slice(userOrders, func(i, j int) bool {
		return userOrders[i].CreatedAt.After(userOrders[j].CreatedAt)
	})

	return userOrders, nil
}

// GetActiveOrders retrieves all active orders
func (r *memoryOrderRepository) GetActiveOrders(ctx context.Context) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var activeOrders []*entity.Order
	for _, order := range r.orders {
		if order.IsActive() {
			orderCopy := *order
			activeOrders = append(activeOrders, &orderCopy)
		}
	}

	return activeOrders, nil
}

// GetActiveOrdersBySymbol retrieves active orders for a specific symbol
func (r *memoryOrderRepository) GetActiveOrdersBySymbol(ctx context.Context, symbol string) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var activeOrders []*entity.Order
	for _, order := range r.orders {
		if order.Symbol == symbol && order.IsActive() {
			orderCopy := *order
			activeOrders = append(activeOrders, &orderCopy)
		}
	}

	return activeOrders, nil
}

// GetFilledOrdersBySymbol retrieves filled orders for a specific symbol
func (r *memoryOrderRepository) GetFilledOrdersBySymbol(ctx context.Context, symbol string) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var filledOrders []*entity.Order
	for _, order := range r.orders {
		if order.Symbol == symbol && (order.Status == entity.OrderStatusFilled || order.Status == entity.OrderStatusPartial) {
			orderCopy := *order
			filledOrders = append(filledOrders, &orderCopy)
		}
	}

	return filledOrders, nil
}

// Update updates an existing order
func (r *memoryOrderRepository) Update(ctx context.Context, order *entity.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.orders[order.ID]; !exists {
		return entity.ErrOrderNotFound
	}

	r.orders[order.ID] = order
	return nil
}

// Delete deletes an order
func (r *memoryOrderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.orders[id]; !exists {
		return entity.ErrOrderNotFound
	}

	delete(r.orders, id)
	return nil
}

// GetOrderHistory retrieves order history with pagination
func (r *memoryOrderRepository) GetOrderHistory(ctx context.Context, userID string, limit, offset int) ([]*entity.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var userOrders []*entity.Order
	for _, order := range r.orders {
		if order.UserID == userID {
			orderCopy := *order
			userOrders = append(userOrders, &orderCopy)
		}
	}

	// Sort by creation time (newest first)
	sort.Slice(userOrders, func(i, j int) bool {
		return userOrders[i].CreatedAt.After(userOrders[j].CreatedAt)
	})

	// Apply pagination
	start := offset
	if start > len(userOrders) {
		return []*entity.Order{}, nil
	}

	end := start + limit
	if end > len(userOrders) {
		end = len(userOrders)
	}

	return userOrders[start:end], nil
}
