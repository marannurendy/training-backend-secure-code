package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	Sub   string `json:"sub"`   // subject (user id atau email)
	Email string `json:"email"` // optional
	jwt.RegisteredClaims
}

func GenerateJWT(secret string, subject string, email string, ttlMinutes int) (tokenString string, expUnix int64, err error) {
	now := time.Now()
	exp := now.Add(time.Duration(ttlMinutes) * time.Minute)

	claims := Claims{
		Sub:   subject,
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", 0, err
	}
	return s, exp.Unix(), nil
}
