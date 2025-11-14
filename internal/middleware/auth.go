package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/auth0/go-jwt-middleware/v2"
	"github.com/golang-jwt/jwt/v4"
)

// CustomClaims содержит кастомные claims для нашего приложения
type CustomClaims struct {
	Authorized bool   `json:"authorized"`
	User       string `json:"user"`
	jwt.RegisteredClaims
}

// CreateJWTMiddleware создает JWT middleware с использованием auth0/go-jwt-middleware
func CreateJWTMiddleware(secret []byte) (*jwtmiddleware.JWTMiddleware, error) {
	// Функция для валидации токена
	validateToken := func(ctx context.Context, tokenString string) (interface{}, error) {
		token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
			// Проверяем алгоритм подписи
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return secret, nil
		})

		if err != nil {
			return nil, err
		}

		if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
			// Валидируем кастомные claims
			if !claims.Authorized {
				return nil, fmt.Errorf("user is not authorized")
			}
			return token, nil
		}

		return nil, fmt.Errorf("invalid token")
	}

	// Создаем JWT middleware
	jwtMiddleware := jwtmiddleware.New(
		validateToken,
		jwtmiddleware.WithCredentialsOptional(false),
		jwtmiddleware.WithErrorHandler(func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("JWT error: %v", err)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		}),
	)

	return jwtMiddleware, nil
}

// GetUserFromContext извлекает пользователя из контекста JWT middleware
func GetUserFromContext(ctx context.Context) (string, error) {
	token := ctx.Value(jwtmiddleware.ContextKey{})
	if token == nil {
		return "", fmt.Errorf("no token found in context")
	}

	validatedToken, ok := token.(*jwt.Token)
	if !ok {
		return "", fmt.Errorf("invalid token type in context")
	}

	claims, ok := validatedToken.Claims.(*CustomClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims type")
	}

	return claims.User, nil
}
