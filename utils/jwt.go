package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/tomas-barros1/go-todo-api/config"
)

var SecretKey = []byte(config.Cfg.SecretKey)

func GenerateJWT(userID uint, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(SecretKey)
}
