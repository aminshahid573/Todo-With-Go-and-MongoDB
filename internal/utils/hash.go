package utils

import (
	"crypto/sha256"
	"encoding/hex"
	stderrors "errors"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", errors.InternalError("failed to hash password", err).
			WithDetails(map[string]interface{}{
				"password_length": len(password),
			})
	}
	return string(bytes), nil
}

func CheckHashedPassword(hashedPassword, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

	if err != nil {
		if stderrors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return errors.BadRequest("invalid password", err)
		}
		return errors.InternalError("failed to compare password", err)
	}

	return nil
}

func HashStringWithSha256(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}
