package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Claims структура claims для JWT токена (совместимая с middleware.CustomClaims)
type Claims struct {
	Authorized bool   `json:"authorized"`
	User       string `json:"user"`
	jwt.RegisteredClaims
}

// GenerateToken создает JWT токен
func GenerateToken(secret []byte, userID string, expiresIn time.Duration) (string, error) {
	claims := &Claims{
		Authorized: true,
		User:       userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "DeNetTaskForHH",
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}
