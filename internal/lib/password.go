package lib

import (
	"log"

	"golang.org/x/crypto/bcrypt"
)

func HashAndSalt(password string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		log.Println(err)
	}

	return string(hash)
}

func ComparePassword(hashed string, current string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(current))
	if err != nil {
		log.Println(err)
		return false
	}

	return true
}
