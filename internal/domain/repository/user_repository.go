package repository

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/google/uuid"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *entity.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error)

	// GetByUsername retrieves a user by username
	GetByUsername(ctx context.Context, username string) (*entity.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*entity.User, error)

	// Update updates an existing user
	Update(ctx context.Context, user *entity.User) error

	// Delete deletes a user
	Delete(ctx context.Context, id uuid.UUID) error

	// UpdateBalance updates user balance for a specific asset
	UpdateBalance(ctx context.Context, userID uuid.UUID, asset string, amount float64) error

	// GetBalance retrieves user balance for a specific asset
	GetBalance(ctx context.Context, userID uuid.UUID, asset string) (float64, error)
}
