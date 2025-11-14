package services

import (
	"context"
	"errors"
	"fmt"

	"DeNetTaskForHH/internal/models"
)

// Ошибки сервиса пользователей
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrReferrerNotFound   = errors.New("referrer not found")
	ErrAlreadyHasReferrer = errors.New("user already has a referrer")
	ErrCircularReference  = errors.New("circular reference detected")
	ErrInvalidUserID      = errors.New("invalid user ID")
)

// UserRepository интерфейс для работы с хранилищем пользователей
type UserRepository interface {
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUsersByBalance(ctx context.Context, limit int) ([]models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	CreateUser(ctx context.Context, user *models.User) error
	UserExists(ctx context.Context, id string) (bool, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
}

// UserService предоставляет методы для работы с пользователями
type UserService struct {
	repo UserRepository
}

// NewUserService создает новый экземпляр UserService
func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

// GetUserStatus возвращает информацию о пользователе
func (s *UserService) GetUserStatus(ctx context.Context, userID string) (*models.User, error) {
	if userID == "" {
		return nil, ErrInvalidUserID
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user %s: %w", userID, ErrUserNotFound)
	}

	return user, nil
}

// GetLeaderboard возвращает топ пользователей по балансу
func (s *UserService) GetLeaderboard(ctx context.Context, limit int) ([]models.User, error) {
	if limit < 1 || limit > 100 {
		limit = 10 // default value
	}

	users, err := s.repo.GetUsersByBalance(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get leaderboard: %w", err)
	}

	return users, nil
}

// AddReferrer добавляет реферера для пользователя
func (s *UserService) AddReferrer(ctx context.Context, userID, referrerID string) (*models.ReferralResult, error) {
	// Проверяем существование пользователя
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Проверяем, что у пользователя еще нет реферера
	if user.ReferrerID != "" {
		return nil, ErrAlreadyHasReferrer
	}

	// Проверяем существование реферера
	referrerExists, err := s.repo.UserExists(ctx, referrerID)
	if err != nil || !referrerExists {
		return nil, ErrReferrerNotFound
	}

	// Проверяем циклическую ссылку
	if userID == referrerID {
		return nil, ErrCircularReference
	}

	// Обновляем пользователя
	user.ReferrerID = referrerID
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Начисляем бонус за реферала
	bonus := 100
	user.Balance += bonus

	// Сохраняем обновленный баланс
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user balance: %w", err)
	}

	return &models.ReferralResult{
		User:       user,
		ReferrerID: referrerID,
		Bonus:      bonus,
	}, nil
}

// CreateUser создает нового пользователя
func (s *UserService) CreateUser(ctx context.Context, user *models.User) error {
	if user.ID == "" {
		return ErrInvalidUserID
	}

	if user.Username == "" {
		return errors.New("username is required")
	}

	// Проверяем, существует ли пользователь с таким username
	exists, err := s.repo.UsernameExists(ctx, user.Username)
	if err != nil {
		return fmt.Errorf("failed to check username existence: %w", err)
	}
	if exists {
		return ErrUserAlreadyExists
	}

	return s.repo.CreateUser(ctx, user)
}
