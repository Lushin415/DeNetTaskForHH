package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"DeNetTaskForHH/internal/models"
	"DeNetTaskForHH/internal/services"
	"DeNetTaskForHH/pkg/auth"

	"github.com/google/uuid"
)

type AuthHandler struct {
	userService *services.UserService
	jwtSecret   []byte
}

func NewAuthHandler(userService *services.UserService, jwtSecret []byte) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		jwtSecret:   jwtSecret,
	}
}

// RegisterRequest запрос на регистрацию
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
}

// RegisterResponse ответ на регистрацию
type RegisterResponse struct {
	UserID string       `json:"user_id"`
	Token  string       `json:"token"`
	User   *models.User `json:"user,omitempty"`
}

// Register создает нового пользователя и возвращает JWT токен
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Username == "" {
		WriteError(w, http.StatusBadRequest, "Username is required")
		return
	}

	// Генерируем ID пользователя
	userID := uuid.New().String()

	// Создаем пользователя
	user := &models.User{
		ID:             userID,
		Username:       req.Username,
		Email:          req.Email,
		Balance:        100, // Стартовый бонус
		Level:          1,
		Experience:     0,
		TasksCompleted: 0,
		CreatedAt:      time.Now(),
	}

	if err := h.userService.CreateUser(r.Context(), user); err != nil {
		if errors.Is(err, services.ErrUserAlreadyExists) {
			WriteError(w, http.StatusConflict, "Username already exists")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	// Генерируем JWT токен
	token, err := auth.GenerateToken(h.jwtSecret, user.ID, 24*time.Hour)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	WriteJSON(w, http.StatusCreated, RegisterResponse{
		UserID: user.ID,
		Token:  token,
		User:   user,
	})
}

// LoginRequest запрос на логин
type LoginRequest struct {
	UserID string `json:"user_id"`
}

// LoginResponse ответ на логин
type LoginResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

// Login выдает новый токен для существующего пользователя
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.UserID == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Проверяем существование пользователя
	user, err := h.userService.GetUserStatus(r.Context(), req.UserID)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	// Генерируем JWT токен
	token, err := auth.GenerateToken(h.jwtSecret, user.ID, 24*time.Hour)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Failed to generate token")
		return
	}

	WriteJSON(w, http.StatusOK, LoginResponse{
		Token: token,
		User:  user,
	})
}
