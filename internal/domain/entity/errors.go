package entity

import "errors"

var (
	// Order errors
	ErrOrderNotFound        = errors.New("order not found")
	ErrInvalidQuantity      = errors.New("invalid quantity")
	ErrInsufficientQuantity = errors.New("insufficient quantity")
	ErrCannotCancelOrder    = errors.New("cannot cancel order")
	ErrInvalidOrderType     = errors.New("invalid order type")
	ErrInvalidPrice         = errors.New("invalid price")

	// Market errors
	ErrMarketNotFound = errors.New("market not found")
	ErrMarketClosed   = errors.New("market is closed")

	// User errors
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidUserID     = errors.New("invalid user ID")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrInsufficientFunds = errors.New("insufficient funds")
)
