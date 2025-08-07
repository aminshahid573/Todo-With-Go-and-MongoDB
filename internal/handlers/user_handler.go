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
	userService    *services.UserService
	responseWriter *utils.ResponseWriter
}

func NewUserHandler(userService *services.UserService, responseWriter *utils.ResponseWriter) *UserHandler {
	return &UserHandler{
		userService:    userService,
		responseWriter: responseWriter,
	}
}

func (uh *UserHandler) GetCurrentUserHandler(w http.ResponseWriter, r *http.Request) {

	user, err := uh.userService.GetCurrentUser(r.Context())
	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, user, "User fetched successfully")

}

func (uh *UserHandler) ChangeNameHandler(w http.ResponseWriter, r *http.Request) {
	var req types.ChangeNameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Invalid json", "error", err.Error())
		uh.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, nil, "Name updated successfully")

}

func (uh *UserHandler) ChangePasswordHandler(w http.ResponseWriter, r *http.Request) {
	var req types.ChangePasswordRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("Invalid json", "error", err.Error())
		uh.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	if err := uh.userService.ChangePassword(r.Context(), &req); err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, nil, "Password updated successfully")

}

func (uh *UserHandler) GetUserByIdHandler(w http.ResponseWriter, r *http.Request) {
	userId := r.PathValue("id")

	user, err := uh.userService.GetUserById(r.Context(), userId)

	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, user, "user fetched successfully")

}

func (uh *UserHandler) ActivateUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.ActivateUser(r.Context(), id)

	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, nil, "user activated successfully")

}

func (uh *UserHandler) DeactivateUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.DeactivateUser(r.Context(), id)

	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, nil, "user deactivated successfully")

}

func (uh *UserHandler) DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := uh.userService.DeactivateUser(r.Context(), id)

	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, nil, "user deleted successfully")

}

func (uh *UserHandler) GetAllSessions(w http.ResponseWriter, r *http.Request) {

	sessions, err := uh.userService.GetUserSessions(r.Context())
	if err != nil {
		uh.responseWriter.HandleError(w, err)
		return
	}

	uh.responseWriter.Success(w, http.StatusOK, sessions, "successfully fetched sessions")
}
