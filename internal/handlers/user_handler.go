package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/aminshahid573/todo-with-mongo/internal/middlewares"
	"github.com/aminshahid573/todo-with-mongo/internal/services"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"github.com/go-playground/validator"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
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

func (uh *UserHandler) ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req types.ChangePasswordRequest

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

	if err = uh.userService.ChangePassword(r.Context(), &req); err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to change password", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "Password updated successfully")

}

func (uh *UserHandler) GetUserByIdHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")

	user, err := uh.userService.GetUserById(r.Context(), userId)

	if err != nil {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to get user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, user, "user fetched successfully")

}

func (uh *UserHandler) ActivateUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.ActivateUser(r.Context(), id)

	if err != nil {

		if strings.Contains(err.Error(), "Required role admin") {
			utils.WriteErrorResponse(w, http.StatusForbidden, "failed to get user", err.Error())
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to get user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "user activated successfully")

}

func (uh *UserHandler) DeactivateUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.DeactivateUser(r.Context(), id)

	if err != nil {

		if strings.Contains(err.Error(), "Required role admin") {
			utils.WriteErrorResponse(w, http.StatusForbidden, "failed to get user", err.Error())
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to get user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "user deactivated successfully")

}

func (uh *UserHandler) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.DeactivateUser(r.Context(), id)

	if err != nil {

		if strings.Contains(err.Error(), "Required role admin") {
			utils.WriteErrorResponse(w, http.StatusForbidden, "failed to get user", err.Error())
			return
		}
		utils.WriteErrorResponse(w, http.StatusBadRequest, "failed to get user", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "user deleted successfully")

}

func (uh *UserHandler) GetAllSessions(w http.ResponseWriter, r *http.Request) {
	// Get the user ID from the context (set by the auth middleware)
	userID, ok := r.Context().Value(middlewares.UserIDKey).(string)
	if !ok {
		// This should be caught by auth middleware, but check anyway
		utils.WriteErrorResponse(w, http.StatusUnauthorized, "Unauthorized", "")
		return
	}

	sessions, err := uh.userService.GetUserSessions(r.Context(), userID)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "server error", "Could not retrieve sessions")
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, sessions, "successfully fetched sessions")
}
