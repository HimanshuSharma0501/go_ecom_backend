package hash

import (
	"github.com/fatih/color"
	"golang.org/x/crypto/bcrypt"
)

func Hashstr(str string) (string, error) {
	resBytes, err := bcrypt.GenerateFromPassword([]byte(str), 10)
	if err != nil {
		color.New(color.FgRed).Println("[ERROR] Error hashing string:", err)
	}
	res := string(resBytes)
	return res, err
}

func CompareStrWithHash(hash string, str string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(str))
	return err == nil
}
