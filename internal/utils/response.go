package utils

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/errors"
	"github.com/go-playground/validator"
)

type Response struct {
	Success bool                   `json:"success"`
	Data    interface{}            `json:"data,omitempty"`
	Error   string                 `json:"error,omitempty"`
	Message string                 `json:"message,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type ResponseWriter struct {
	logger *slog.Logger
}

func NewResponseWriter(logger *slog.Logger) *ResponseWriter {
	if logger == nil {
		logger = slog.Default()
	}
	return &ResponseWriter{
		logger: logger,
	}
}

func (rw *ResponseWriter) writeJson(w http.ResponseWriter, statusCode int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		rw.logger.Error("Error encoding JSON response", "error", err, "status_code", statusCode)
	}

	//fallback
	http.Error(w, `{"success": false,"error":"ENCODING_ERROR","message":"Failed to encode response"}`, http.StatusInternalServerError)
}

func (rw *ResponseWriter) Success(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	response := Response{
		Success: true,
		Data:    data,
		Message: message,
	}
	rw.writeJson(w, statusCode, response)
}

func (rw *ResponseWriter) Error(w http.ResponseWriter, statusCode int, errorCode, message string) {
	response := Response{
		Success: false,
		Error:   errorCode,
		Message: message,
	}
	rw.writeJson(w, statusCode, response)
}

func (rw *ResponseWriter) HandleError(w http.ResponseWriter, err error) {
	if err == nil {
		rw.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
		return
	}

	//handle AppError types
	var appErr *errors.AppError
	if stderrors.As(err, &appErr) {
		response := Response{
			Success: false,
			Error:   appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		}
		rw.writeJson(w, appErr.StatusCode, response)

		rw.logger.Error("Application error",
			"code", appErr.Code,
			"message", appErr.Message,
			"status_code", appErr.StatusCode,
			"underlying_error", appErr.Unwrap(),
		)
		return
	}

	//handle validation errors
	var validationErrs validator.ValidationErrors
	if stderrors.As(err, &validationErrs) {
		rw.ValidationError(w, validationErrs)
		rw.logger.Error("Validation error", "error", err)
		return
	}

	// Log unexpected errors
	rw.logger.Error("Unexpected error", "error", err)

	// Fallback for unknown error types
	rw.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred")
}

func (rw *ResponseWriter) ValidationError(w http.ResponseWriter, validationErrs validator.ValidationErrors) {
	details := make(map[string]interface{})

	for _, fieldErr := range validationErrs {
		fieldName := fieldErr.Field()
		details[fieldName] = rw.formatValidationError(fieldErr)
	}

	response := Response{
		Success: false,
		Error:   "VALIDATION_ERROR",
		Message: "One or more fields failed validation",
		Details: details,
	}

	rw.writeJson(w, http.StatusBadRequest, response)
}

func (rw *ResponseWriter) formatValidationError(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "min":
		return fmt.Sprintf("Must be at least %s characters long", fieldErr.Param())
	case "max":
		return fmt.Sprintf("Must be no more than %s characters long", fieldErr.Param())
	case "len":
		return fmt.Sprintf("Must be exactly %s characters long", fieldErr.Param())
	case "numeric":
		return "Must be a number"
	case "alpha":
		return "Must contain only letters"
	case "alphanum":
		return "Must contain only letters and numbers"
	default:
		return fmt.Sprintf("Failed validation: %s", fieldErr.Tag())
	}
}
