package service

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/google/uuid"
)

// OrderService defines the interface for order business logic
type OrderService interface {
	// PlaceOrder places a new order
	PlaceOrder(ctx context.Context, order *entity.Order) error

	// CancelOrder cancels an existing order
	CancelOrder(ctx context.Context, orderID uuid.UUID, userID string) error

	// ProcessOrder processes an order (matching engine simulation)
	ProcessOrder(ctx context.Context, order *entity.Order) error

	// GetOrderBook retrieves the order book for a symbol
	GetOrderBook(ctx context.Context, symbol string) (*OrderBook, error)
}

// OrderBook represents the order book structure
type OrderBook struct {
	Symbol string       `json:"symbol"`
	Bids   []*OrderItem `json:"bids"`
	Asks   []*OrderItem `json:"asks"`
}

// OrderItem represents an item in the order book
type OrderItem struct {
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
	Count    int     `json:"count"`
}

// orderService implements OrderService
type orderService struct {
	orderRepo  repository.OrderRepository
	marketRepo repository.MarketRepository
	userRepo   repository.UserRepository
}

// NewOrderService creates a new order service
func NewOrderService(
	orderRepo repository.OrderRepository,
	marketRepo repository.MarketRepository,
	userRepo repository.UserRepository,
) OrderService {
	return &orderService{
		orderRepo:  orderRepo,
		marketRepo: marketRepo,
		userRepo:   userRepo,
	}
}

// PlaceOrder places a new order
func (s *orderService) PlaceOrder(ctx context.Context, order *entity.Order) error {
	// Get market information
	market, err := s.marketRepo.GetBySymbol(ctx, order.Symbol)
	if err != nil {
		return err
	}

	// Validate order against market rules
	if err := market.ValidateOrder(order); err != nil {
		return err
	}

	// Get user information
	userUUID, err := uuid.Parse(order.UserID)
	if err != nil {
		return entity.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, userUUID)
	if err != nil {
		return err
	}

	// Check if user can place the order
	if err := user.CanPlaceOrder(order, market); err != nil {
		return err
	}

	// Create the order
	if err := s.orderRepo.Create(ctx, order); err != nil {
		return err
	}

	// For market orders, try to process immediately
	if order.Type == entity.OrderTypeMarket {
		return s.ProcessOrder(ctx, order)
	}

	return nil
}

// CancelOrder cancels an existing order
func (s *orderService) CancelOrder(ctx context.Context, orderID uuid.UUID, userID string) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}

	// Check if user owns the order
	if order.UserID != userID {
		return entity.ErrUnauthorized
	}

	// Cancel the order
	if err := order.Cancel(); err != nil {
		return err
	}

	return s.orderRepo.Update(ctx, order)
}

// ProcessOrder processes an order (simplified matching engine)
func (s *orderService) ProcessOrder(ctx context.Context, order *entity.Order) error {
	market, err := s.marketRepo.GetBySymbol(ctx, order.Symbol)
	if err != nil {
		return err
	}

	// Simplified processing - just fill at market price
	if order.Type == entity.OrderTypeMarket {
		fillPrice := market.LastPrice
		if err := order.Fill(order.RemainingQty, fillPrice); err != nil {
			return err
		}

		// Update market statistics
		if err := s.marketRepo.UpdatePrice(ctx, order.Symbol, fillPrice, order.FilledQty); err != nil {
			return err
		}

		return s.orderRepo.Update(ctx, order)
	}

	return nil
}

// GetOrderBook retrieves the order book for a symbol
func (s *orderService) GetOrderBook(ctx context.Context, symbol string) (*OrderBook, error) {
	orders, err := s.orderRepo.GetActiveOrdersBySymbol(ctx, symbol)
	if err != nil {
		return nil, err
	}

	orderBook := &OrderBook{
		Symbol: symbol,
		Bids:   make([]*OrderItem, 0),
		Asks:   make([]*OrderItem, 0),
	}

	// Group orders by price and side
	bidPrices := make(map[float64]*OrderItem)
	askPrices := make(map[float64]*OrderItem)

	for _, order := range orders {
		if order.Side == entity.OrderSideBuy {
			if item, exists := bidPrices[order.Price]; exists {
				item.Quantity += order.RemainingQty
				item.Count++
			} else {
				bidPrices[order.Price] = &OrderItem{
					Price:    order.Price,
					Quantity: order.RemainingQty,
					Count:    1,
				}
			}
		} else {
			if item, exists := askPrices[order.Price]; exists {
				item.Quantity += order.RemainingQty
				item.Count++
			} else {
				askPrices[order.Price] = &OrderItem{
					Price:    order.Price,
					Quantity: order.RemainingQty,
					Count:    1,
				}
			}
		}
	}

	// Convert maps to slices
	for _, item := range bidPrices {
		orderBook.Bids = append(orderBook.Bids, item)
	}
	for _, item := range askPrices {
		orderBook.Asks = append(orderBook.Asks, item)
	}

	return orderBook, nil
}
