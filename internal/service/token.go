package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager interface {
	CreateToken(username string, duration time.Duration) (string, error)
	VerifyToken(token string) (*TokenClaims,error)
}

type JWTManager struct {
	sign string
}

type TokenClaims struct {
	UserName string `json:"username"`
	jwt.RegisteredClaims
}

func NewTokenManager(secret_key string) TokenManager {
	return &JWTManager{sign: secret_key}
}

func (m *JWTManager) CreateToken(username string, duration time.Duration) (string, error) {
	claims := &TokenClaims{
		UserName: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.sign))
}

func (m *JWTManager) VerifyToken(token string) (*TokenClaims, error) {
	claims := &TokenClaims{}

	decodedToken, err := jwt.ParseWithClaims(token, claims, func (t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpect signin method")
		}
		return []byte(m.sign), nil
	})

	if err != nil {
		return nil, err
	}

	if !decodedToken.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}