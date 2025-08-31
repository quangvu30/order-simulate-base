package usecase

import (
	"context"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// UserUseCase defines the interface for user use cases
type UserUseCase interface {
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error)
	GetUserByUsername(ctx context.Context, username string) (*dto.UserResponse, error)
	UpdateUser(ctx context.Context, userID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	UpdateUserBalance(ctx context.Context, req dto.UpdateBalanceRequest) error
	GetUserBalances(ctx context.Context, userID uuid.UUID) (*dto.UserBalancesResponse, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

// userUseCase implements UserUseCase
type userUseCase struct {
	userRepo repository.UserRepository
	logger   *zap.Logger
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(
	userRepo repository.UserRepository,
	logger *zap.Logger,
) UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
		logger:   logger,
	}
}

// CreateUser creates a new user
func (uc *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	// Check if username already exists
	if existingUser, err := uc.userRepo.GetByUsername(ctx, req.Username); err == nil && existingUser != nil {
		uc.logger.Warn("Username already exists", zap.String("username", req.Username))
		return nil, entity.ErrUserNotFound // You might want to create a specific "user already exists" error
	}

	// Check if email already exists
	if existingUser, err := uc.userRepo.GetByEmail(ctx, req.Email); err == nil && existingUser != nil {
		uc.logger.Warn("Email already exists", zap.String("email", req.Email))
		return nil, entity.ErrUserNotFound // You might want to create a specific "email already exists" error
	}

	// Create user entity
	user := entity.NewUser(req.Username, req.Email)

	// Save user
	if err := uc.userRepo.Create(ctx, user); err != nil {
		uc.logger.Error("Failed to create user",
			zap.Error(err),
			zap.String("username", req.Username),
			zap.String("email", req.Email),
		)
		return nil, err
	}

	uc.logger.Info("User created successfully",
		zap.String("user_id", user.ID.String()),
		zap.String("username", req.Username),
		zap.String("email", req.Email),
	)

	// Convert to response
	response := dto.ToUserResponse(user)
	return &response, nil
}

// GetUserByID retrieves a user by ID
func (uc *userUseCase) GetUserByID(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		uc.logger.Error("Failed to get user by ID",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, err
	}

	response := dto.ToUserResponse(user)
	return &response, nil
}

// GetUserByUsername retrieves a user by username
func (uc *userUseCase) GetUserByUsername(ctx context.Context, username string) (*dto.UserResponse, error) {
	user, err := uc.userRepo.GetByUsername(ctx, username)
	if err != nil {
		uc.logger.Error("Failed to get user by username",
			zap.Error(err),
			zap.String("username", username),
		)
		return nil, err
	}

	response := dto.ToUserResponse(user)
	return &response, nil
}

// UpdateUser updates user information
func (uc *userUseCase) UpdateUser(ctx context.Context, userID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	// Get existing user
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		uc.logger.Error("Failed to get user for update",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, err
	}

	// Update fields if provided
	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	// Save updated user
	if err := uc.userRepo.Update(ctx, user); err != nil {
		uc.logger.Error("Failed to update user",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, err
	}

	uc.logger.Info("User updated successfully",
		zap.String("user_id", userID.String()),
	)

	response := dto.ToUserResponse(user)
	return &response, nil
}

// UpdateUserBalance updates user balance for a specific asset
func (uc *userUseCase) UpdateUserBalance(ctx context.Context, req dto.UpdateBalanceRequest) error {
	if err := uc.userRepo.UpdateBalance(ctx, req.UserID, req.Asset, req.Amount); err != nil {
		uc.logger.Error("Failed to update user balance",
			zap.Error(err),
			zap.String("user_id", req.UserID.String()),
			zap.String("asset", req.Asset),
			zap.Float64("amount", req.Amount),
		)
		return err
	}

	uc.logger.Info("User balance updated successfully",
		zap.String("user_id", req.UserID.String()),
		zap.String("asset", req.Asset),
		zap.Float64("amount", req.Amount),
	)

	return nil
}

// GetUserBalances retrieves user balances
func (uc *userUseCase) GetUserBalances(ctx context.Context, userID uuid.UUID) (*dto.UserBalancesResponse, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		uc.logger.Error("Failed to get user for balances",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return nil, err
	}

	response := &dto.UserBalancesResponse{
		UserID:   userID,
		Balances: dto.ToBalanceResponses(user.Balances),
	}

	return response, nil
}

// DeleteUser deletes a user
func (uc *userUseCase) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if err := uc.userRepo.Delete(ctx, userID); err != nil {
		uc.logger.Error("Failed to delete user",
			zap.Error(err),
			zap.String("user_id", userID.String()),
		)
		return err
	}

	uc.logger.Info("User deleted successfully",
		zap.String("user_id", userID.String()),
	)

	return nil
}
