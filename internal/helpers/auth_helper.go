package helpers

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

func ParseToken(tokenStr string) (uint, error) {
	var jwtKey []byte = []byte(os.Getenv("JWT_SECRET"))

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtKey, nil
	})
	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// misal di claims ada "user_id"
		userIDFloat, ok := claims["userId"].(float64)
		if !ok {
			return 0, errors.New("user_id not found in token")
		}
		return uint(userIDFloat), nil
	}

	return 0, errors.New("invalid token")
}
