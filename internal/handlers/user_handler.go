package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/aminshahid573/todo-with-mongo/internal/services"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"github.com/go-playground/validator"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserService(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (uh *UserHandler) GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {

	user, err := uh.userService.GetCurrentUser(r.Context())
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to get current user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, user, "User fetched successfully")

}

func (uh *UserHandler) ChangeNameHandler(w http.ResponseWriter, r *http.Request) {
	var req types.ChangeNameRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.Error("Invalid json", "error", err.Error())
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	validate := validator.New()
	err = validate.Struct(req)

	if err != nil {
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			utils.WriteValidationError(w, validationErrors)
			slog.Error("validation error", "error", validationErrors)
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Invalid request", "")
		return
	}

	err = uh.userService.ChangeName(r.Context(), &req)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to update name", err.Error())
		slog.Error("Failed to update name", "error", err)
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "Name updated successfully")

}
