package services

import (
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
)


type CustomClaims struct {
	UserID int `json:"user_id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// generate jwt token using custom claims
func GenerateJWT(userID int, role string, secretKey []byte) (string, error) {
	claims:= CustomClaims{
		UserID: userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			Issuer: "my-app",

		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	secretKey = []byte(os.Getenv("JWT_SECRET"))
	return token.SignedString(secretKey)
}