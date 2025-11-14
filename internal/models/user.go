package models

import (
	"time"
)

// User представляет модель пользователя
type User struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`        // ← ДОБАВИТЬ
	Email          string    `json:"email,omitempty"` // ← ДОБАВИТЬ
	Balance        int       `json:"balance"`
	Level          int       `json:"level"`
	Experience     int       `json:"experience"`
	ReferrerID     string    `json:"referrer_id,omitempty"`
	Referrals      []string  `json:"referrals,omitempty"`
	TasksCompleted int       `json:"tasks_completed"`
	LastActive     time.Time `json:"last_active,omitempty"` // ← ДОБАВИТЬ (опционально)
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at,omitempty"`
}

// TaskCompletionResult представляет результат выполнения задания
type TaskCompletionResult struct {
	User          *User `json:"user"`
	Reward        int   `json:"reward"`
	LevelUp       bool  `json:"level_up"`
	PreviousLevel int   `json:"previous_level,omitempty"`
}

// ReferralResult представляет результат добавления реферера
type ReferralResult struct {
	User       *User  `json:"user"`
	ReferrerID string `json:"referrer_id"`
	Bonus      int    `json:"bonus"`
}

// LeaderboardEntry представляет запись в таблице лидеров
type LeaderboardEntry struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"` // ← ДОБАВИТЬ для отображения в лидерборде
	Balance  int    `json:"balance"`
	Level    int    `json:"level"`
	Rank     int    `json:"rank"`
}
