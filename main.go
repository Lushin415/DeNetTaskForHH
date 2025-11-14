package main

import (
	"log"
	"net/http"
	"time"

	"DeNetTaskForHH/internal/config"
	"DeNetTaskForHH/internal/database"
	"DeNetTaskForHH/internal/handlers"
	"DeNetTaskForHH/internal/middleware"
	"DeNetTaskForHH/internal/repository/postgres"
	"DeNetTaskForHH/internal/services"
	"DeNetTaskForHH/pkg/auth"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Подключение к БД
	dbPool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer dbPool.Close()

	// Инициализация репозитория
	userRepo := postgres.NewUserRepository(dbPool)

	// Инициализация сервисов
	userService := services.NewUserService(userRepo)
	taskService := services.NewTaskService(userRepo)

	// Инициализация хендлеров
	userHandler := handlers.NewUserHandler(userService, taskService)
	authHandler := handlers.NewAuthHandler(userService, []byte(cfg.JWTSecret))

	// Создание JWT middleware
	jwtMiddleware, err := middleware.CreateJWTMiddleware([]byte(cfg.JWTSecret))
	if err != nil {
		log.Fatal("Failed to create JWT middleware:", err)
	}

	// Генерация тестового токена
	testToken, err := auth.GenerateToken([]byte(cfg.JWTSecret), "test-user", 24*time.Hour)
	if err != nil {
		log.Fatal("Failed to generate test token:", err)
	}

	log.Printf("🔐 Тестовый JWT токен: %s\n", testToken)
	log.Printf("📘 Пример запроса:\n  curl -H \"Authorization: Bearer %s\" http://localhost:%s/api/users/test-user/status\n\n", testToken, cfg.ServerPort)

	// Создание роутера
	r := chi.NewRouter()

	// Middleware
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(60 * time.Second))

	// Публичные маршруты
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("OK"))
		if err != nil {
			log.Printf("Failed to write response: %v", err)
		}
	})
	r.Post("/auth/register", authHandler.Register)

	// Защищенные API маршруты
	r.Route("/api", func(r chi.Router) {
		// Используем CheckJWT напрямую из jwtMiddleware
		r.Use(jwtMiddleware.CheckJWT)

		r.Get("/users/{id}/status", userHandler.GetUserStatus)
		r.Get("/users/leaderboard", userHandler.GetLeaderboard)
		r.Post("/users/{id}/task/complete", userHandler.CompleteTask)
		r.Post("/users/{id}/referrer", userHandler.AddReferrer)
	})

	log.Println("🚀 Server starting on :" + cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, r))
}
