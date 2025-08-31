package entity

import (
	"time"

	"github.com/google/uuid"
)

// User represents a trading user
type User struct {
	ID        uuid.UUID          `json:"id"`
	Username  string             `json:"username"`
	Email     string             `json:"email"`
	IsActive  bool               `json:"is_active"`
	Balances  map[string]float64 `json:"balances"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// NewUser creates a new user
func NewUser(username, email string) *User {
	now := time.Now()
	return &User{
		ID:        uuid.New(),
		Username:  username,
		Email:     email,
		IsActive:  true,
		Balances:  make(map[string]float64),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// GetBalance returns the balance for a specific asset
func (u *User) GetBalance(asset string) float64 {
	return u.Balances[asset]
}

// UpdateBalance updates the balance for a specific asset
func (u *User) UpdateBalance(asset string, amount float64) {
	if u.Balances == nil {
		u.Balances = make(map[string]float64)
	}
	u.Balances[asset] += amount
	u.UpdatedAt = time.Now()
}

// HasSufficientBalance checks if user has sufficient balance for an order
func (u *User) HasSufficientBalance(asset string, requiredAmount float64) bool {
	return u.GetBalance(asset) >= requiredAmount
}

// CanPlaceOrder checks if user can place the given order
func (u *User) CanPlaceOrder(order *Order, market *Market) error {
	if !u.IsActive {
		return ErrUnauthorized
	}

	var requiredAsset string
	var requiredAmount float64

	if order.Side == OrderSideBuy {
		// For buy orders, need quote asset
		requiredAsset = market.QuoteAsset
		if order.Type == OrderTypeMarket {
			// For market orders, estimate using last price
			requiredAmount = order.Quantity * market.LastPrice
		} else {
			requiredAmount = order.Quantity * order.Price
		}
	} else {
		// For sell orders, need base asset
		requiredAsset = market.BaseAsset
		requiredAmount = order.Quantity
	}

	if !u.HasSufficientBalance(requiredAsset, requiredAmount) {
		return ErrInsufficientFunds
	}

	return nil
}
