package utils

import (
	"github.com/google/uuid"
)

// GenerateSessionID creates a new unique session ID
func GenerateSessionID() string {
	return uuid.New().String()
}
