package utils

import (
	"golang.org/x/crypto/bcrypt"
)

func SetPassword(password string) (string, error) {
	cost := 5

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(hashedPassword), err
}

func CheckPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}
