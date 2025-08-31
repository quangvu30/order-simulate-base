package dto

import (
	"time"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// UserResponse represents a user response
type UserResponse struct {
	ID        uuid.UUID          `json:"id"`
	Username  string             `json:"username"`
	Email     string             `json:"email"`
	IsActive  bool               `json:"is_active"`
	Balances  map[string]float64 `json:"balances"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}

// CreateUserRequest represents a request to create a new user
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
}

// UpdateUserRequest represents a request to update user information
type UpdateUserRequest struct {
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty,email"`
	IsActive *bool  `json:"is_active,omitempty"`
}

// UpdateBalanceRequest represents a request to update user balance
type UpdateBalanceRequest struct {
	UserID uuid.UUID `json:"user_id,omitempty"` // Optional in JSON, set from URL
	Asset  string    `json:"asset" binding:"required"`
	Amount float64   `json:"amount" binding:"required"`
}

// BalanceResponse represents a balance response
type BalanceResponse struct {
	Asset   string  `json:"asset"`
	Balance float64 `json:"balance"`
}

// UserBalancesResponse represents user balances response
type UserBalancesResponse struct {
	UserID   uuid.UUID         `json:"user_id"`
	Balances []BalanceResponse `json:"balances"`
}

// ToUserResponse converts entity.User to UserResponse
func ToUserResponse(user *entity.User) UserResponse {
	// Deep copy balances map
	balances := make(map[string]float64)
	for k, v := range user.Balances {
		balances[k] = v
	}

	return UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		IsActive:  user.IsActive,
		Balances:  balances,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

// ToBalanceResponses converts balances map to slice of BalanceResponse
func ToBalanceResponses(balances map[string]float64) []BalanceResponse {
	responses := make([]BalanceResponse, 0, len(balances))
	for asset, balance := range balances {
		responses = append(responses, BalanceResponse{
			Asset:   asset,
			Balance: balance,
		})
	}
	return responses
}
