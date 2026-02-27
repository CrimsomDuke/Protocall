package services

import (
	"fmt"

	"crimsomlabs.com/protocall_server/src/models/users"
	"github.com/golang-jwt/jwt/v4"
)

var JwtServiceInstance *JwtService

func InitJwtService(secretKey string) {
	JwtServiceInstance = NewJwtService(secretKey)
}

type IJwtService interface {
	GenerateToken(userID int64) (string, error)
	ValidateToken(tokenString string) (jwt.MapClaims, error)
}

type JwtService struct {
	secretKey string
}

func NewJwtService(secretKey string) *JwtService {
	return &JwtService{
		secretKey: secretKey,
	}
}

func (s *JwtService) GenerateToken(user *users.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secretKey))
}

func (s *JwtService) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 1. Security Check: Ensure the algorithm is what you expect (HMAC)
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// 2. Convert string to []byte right here
		return []byte(s.secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
