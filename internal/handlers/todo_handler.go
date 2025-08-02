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

type TodoHandler struct {
	todoService *services.TodoService
}

func NewTodoHandler(todoService *services.TodoService) *TodoHandler {
	return &TodoHandler{
		todoService: todoService,
	}
}

func (th *TodoHandler) CreateTodoHandler(w http.ResponseWriter, r *http.Request) {
	var req types.CreateTodoRequest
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

	createdTodoResponse, err := th.todoService.CreateTodo(r.Context(), &req)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to create todo", err.Error())
		slog.Error("Failed to create todo", "error", err)
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, createdTodoResponse, "Todo Created successfully")
}
