package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"DeNetTaskForHH/internal/middleware"
	"DeNetTaskForHH/internal/services"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	userService *services.UserService
	taskService *services.TaskService
}

func NewUserHandler(userService *services.UserService, taskService *services.TaskService) *UserHandler {
	return &UserHandler{
		userService: userService,
		taskService: taskService,
	}
}

// GetUserStatus возвращает информацию о пользователе
func (h *UserHandler) GetUserStatus(w http.ResponseWriter, r *http.Request) {
	// Получаем аутентифицированного пользователя из контекста
	authUserID, err := middleware.GetUserFromContext(r.Context()) // ← ИСПОЛЬЗОВАТЬ middleware
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "Unable to get user from token")
		return
	}

	// Получаем ID пользователя из URL
	requestedUserID := chi.URLParam(r, "id")
	if requestedUserID == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Проверяем, что пользователь запрашивает свои данные
	if authUserID != requestedUserID {
		WriteError(w, http.StatusForbidden, "Access denied - can only view your own profile")
		return
	}

	// Получаем данные пользователя из сервиса
	user, err := h.userService.GetUserStatus(r.Context(), requestedUserID)
	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	WriteJSON(w, http.StatusOK, user)
}

// GetLeaderboard возвращает топ пользователей по балансу
func (h *UserHandler) GetLeaderboard(w http.ResponseWriter, r *http.Request) {
	// Проверяем аутентификацию
	_, err := middleware.GetUserFromContext(r.Context()) // ← ИСПОЛЬЗОВАТЬ middleware
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "Unable to get user from token")
		return
	}

	// Получаем параметр limit из query string
	limitStr := r.URL.Query().Get("limit")
	limit := 10 // default value

	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err != nil || parsedLimit < 1 || parsedLimit > 100 {
			WriteError(w, http.StatusBadRequest, "Limit must be between 1 and 100")
			return
		}
		limit = parsedLimit
	}

	// Получаем лидерборд из сервиса
	leaderboard, err := h.userService.GetLeaderboard(r.Context(), limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	WriteJSON(w, http.StatusOK, leaderboard)
}

// CompleteTask обрабатывает выполнение задания пользователем
func (h *UserHandler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	// Получаем аутентифицированного пользователя из контекста
	authUserID, err := middleware.GetUserFromContext(r.Context()) // ← ИСПОЛЬЗОВАТЬ middleware
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "Unable to get user from token")
		return
	}

	// Получаем ID пользователя из URL
	requestedUserID := chi.URLParam(r, "id")
	if requestedUserID == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Проверяем, что пользователь выполняет задание для себя
	if authUserID != requestedUserID {
		WriteError(w, http.StatusForbidden, "Access denied - can only complete tasks for yourself")
		return
	}

	// Обрабатываем выполнение задания
	result, err := h.taskService.CompleteTask(r.Context(), requestedUserID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound):
			WriteError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, services.ErrTaskAlreadyCompleted):
			WriteError(w, http.StatusBadRequest, "Task already completed")
		default:
			WriteError(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

// AddReferrer добавляет реферера для пользователя
func (h *UserHandler) AddReferrer(w http.ResponseWriter, r *http.Request) {
	// Получаем аутентифицированного пользователя из контекста
	authUserID, err := middleware.GetUserFromContext(r.Context()) // ← ИСПОЛЬЗОВАТЬ middleware
	if err != nil {
		WriteError(w, http.StatusUnauthorized, "Unable to get user from token")
		return
	}

	// Получаем ID пользователя из URL
	requestedUserID := chi.URLParam(r, "id")
	if requestedUserID == "" {
		WriteError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Проверяем, что пользователь добавляет реферера для себя
	if authUserID != requestedUserID {
		WriteError(w, http.StatusForbidden, "Access denied - can only add referrer for yourself")
		return
	}

	// Парсим тело запроса
	var req ReferrerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.ReferrerID == "" {
		WriteError(w, http.StatusBadRequest, "Referrer ID is required")
		return
	}

	// Нельзя указать себя в качестве реферера
	if req.ReferrerID == requestedUserID {
		WriteError(w, http.StatusBadRequest, "Cannot set yourself as referrer")
		return
	}

	// Добавляем реферера
	result, err := h.userService.AddReferrer(r.Context(), requestedUserID, req.ReferrerID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUserNotFound):
			WriteError(w, http.StatusNotFound, "User not found")
		case errors.Is(err, services.ErrReferrerNotFound):
			WriteError(w, http.StatusNotFound, "Referrer user not found")
		case errors.Is(err, services.ErrAlreadyHasReferrer):
			WriteError(w, http.StatusConflict, "User already has a referrer")
		case errors.Is(err, services.ErrCircularReference):
			WriteError(w, http.StatusBadRequest, "Circular reference detected")
		default:
			WriteError(w, http.StatusInternalServerError, "Internal server error")
		}
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

type ReferrerRequest struct {
	ReferrerID string `json:"referrer_id"`
}
