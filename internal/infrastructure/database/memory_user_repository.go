package database

import (
	"context"
	"sync"

	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/google/uuid"
)

// memoryUserRepository implements UserRepository using in-memory storage
type memoryUserRepository struct {
	users           map[uuid.UUID]*entity.User
	usersByUsername map[string]*entity.User
	usersByEmail    map[string]*entity.User
	mu              sync.RWMutex
}

// NewMemoryUserRepository creates a new in-memory user repository
func NewMemoryUserRepository() repository.UserRepository {
	return &memoryUserRepository{
		users:           make(map[uuid.UUID]*entity.User),
		usersByUsername: make(map[string]*entity.User),
		usersByEmail:    make(map[string]*entity.User),
	}
}

// Create creates a new user
func (r *memoryUserRepository) Create(ctx context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users[user.ID] = user
	r.usersByUsername[user.Username] = user
	r.usersByEmail[user.Email] = user
	return nil
}

// GetByID retrieves a user by ID
func (r *memoryUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, entity.ErrUserNotFound
	}

	// Return a copy to prevent external modifications
	userCopy := *user
	// Deep copy the balances map
	userCopy.Balances = make(map[string]float64)
	for k, v := range user.Balances {
		userCopy.Balances[k] = v
	}
	return &userCopy, nil
}

// GetByUsername retrieves a user by username
func (r *memoryUserRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.usersByUsername[username]
	if !exists {
		return nil, entity.ErrUserNotFound
	}

	// Return a copy to prevent external modifications
	userCopy := *user
	// Deep copy the balances map
	userCopy.Balances = make(map[string]float64)
	for k, v := range user.Balances {
		userCopy.Balances[k] = v
	}
	return &userCopy, nil
}

// GetByEmail retrieves a user by email
func (r *memoryUserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.usersByEmail[email]
	if !exists {
		return nil, entity.ErrUserNotFound
	}

	// Return a copy to prevent external modifications
	userCopy := *user
	// Deep copy the balances map
	userCopy.Balances = make(map[string]float64)
	for k, v := range user.Balances {
		userCopy.Balances[k] = v
	}
	return &userCopy, nil
}

// Update updates an existing user
func (r *memoryUserRepository) Update(ctx context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existingUser, exists := r.users[user.ID]
	if !exists {
		return entity.ErrUserNotFound
	}

	// Update indexes if username or email changed
	if existingUser.Username != user.Username {
		delete(r.usersByUsername, existingUser.Username)
		r.usersByUsername[user.Username] = user
	}
	if existingUser.Email != user.Email {
		delete(r.usersByEmail, existingUser.Email)
		r.usersByEmail[user.Email] = user
	}

	r.users[user.ID] = user
	return nil
}

// Delete deletes a user
func (r *memoryUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return entity.ErrUserNotFound
	}

	delete(r.users, id)
	delete(r.usersByUsername, user.Username)
	delete(r.usersByEmail, user.Email)
	return nil
}

// UpdateBalance updates user balance for a specific asset
func (r *memoryUserRepository) UpdateBalance(ctx context.Context, userID uuid.UUID, asset string, amount float64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[userID]
	if !exists {
		return entity.ErrUserNotFound
	}

	user.UpdateBalance(asset, amount)
	return nil
}

// GetBalance retrieves user balance for a specific asset
func (r *memoryUserRepository) GetBalance(ctx context.Context, userID uuid.UUID, asset string) (float64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[userID]
	if !exists {
		return 0, entity.ErrUserNotFound
	}

	return user.GetBalance(asset), nil
}
