package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"DeNetTaskForHH/internal/models"
)

// Ошибки сервиса задач
var (
	ErrTaskAlreadyCompleted = errors.New("task already completed")
)

// TaskService предоставляет методы для работы с задачами
type TaskService struct {
	userRepo UserRepository
}

// NewTaskService создает новый экземпляр TaskService
func NewTaskService(userRepo UserRepository) *TaskService {
	return &TaskService{
		userRepo: userRepo,
	}
}

// CompleteTask обрабатывает выполнение задания пользователем
func (s *TaskService) CompleteTask(ctx context.Context, userID string) (*models.TaskCompletionResult, error) {
	// Получаем пользователя
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Вычисляем награду за задание
	reward := s.calculateTaskReward(user.Level)
	experienceGain := s.calculateExperienceGain(user.Level)

	// Обновляем данные пользователя
	user.Balance += reward
	user.Experience += experienceGain
	user.TasksCompleted++

	previousLevel := user.Level
	levelUp := false

	// Проверяем повышение уровня
	newLevel := s.calculateLevel(user.Experience)
	if newLevel > user.Level {
		user.Level = newLevel
		levelUp = true
	}

	user.UpdatedAt = time.Now()

	// Сохраняем изменения
	if err := s.userRepo.UpdateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return &models.TaskCompletionResult{
		User:          user,
		Reward:        reward,
		LevelUp:       levelUp,
		PreviousLevel: previousLevel,
	}, nil
}

// calculateTaskReward вычисляет награду за задание в зависимости от уровня
func (s *TaskService) calculateTaskReward(level int) int {
	baseReward := 50
	levelMultiplier := level
	return baseReward * levelMultiplier
}

// calculateExperienceGain вычисляет получаемый опыт за задание
func (s *TaskService) calculateExperienceGain(level int) int {
	baseExperience := 100
	levelBonus := level * 10
	return baseExperience + levelBonus
}

// calculateLevel вычисляет уровень на основе опыта
func (s *TaskService) calculateLevel(experience int) int {
	// Простая формула: каждый уровень требует 1000 опыта * уровень
	level := 1
	requiredExp := 1000

	for experience >= requiredExp {
		level++
		experience -= requiredExp
		requiredExp = level * 1000
	}

	return level
}

// CanUserCompleteTask проверяет, может ли пользователь выполнить задание
func (s *TaskService) CanUserCompleteTask(ctx context.Context, userID string, requiredLevel int) (bool, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return false, ErrUserNotFound
	}

	return user.Level >= requiredLevel, nil
}
