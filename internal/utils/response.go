package utils

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator"
)

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorResponse struct {
	Error   string                 `json:"error"`
	Message string                 `json:"message,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

func WriteSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	}

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("Error encoding JSON response", "error", err)
	}
}

func WriteErrorResponse(w http.ResponseWriter, statusCode int, error, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Error:   error,
		Message: message,
	}

	err := json.NewEncoder(w).Encode(response)
	if err != nil {
		slog.Error("Error encoding JSON response", "error", err)
	}
}

func WriteValidationError(w http.ResponseWriter, err error) {
	details := make(map[string]interface{})

	// Convert validator error into field: message pairs
	for _, fieldErr := range err.(validator.ValidationErrors) {
		fieldName := fieldErr.Field()
		tag := fieldErr.Tag()

		// You can customize messages based on tag if you want
		details[fieldName] = "Failed validation on tag: " + tag
	}

	res := ErrorResponse{
		Error:   "ValidationError",
		Message: "One or more fields failed validation.",
		Details: details,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(res)
}
