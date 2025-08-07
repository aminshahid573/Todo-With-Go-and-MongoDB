package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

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

func (th *TodoHandler) GetTodosHandler(w http.ResponseWriter, r *http.Request) {

	var filters types.TodoFilter
	page := th.parseIntOrDefault(r.URL.Query().Get("page"), 1)
	limit := th.parseIntOrDefault(r.URL.Query().Get("limit"), 10)

	if page < 1 {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Page must be greater than 0", "")
		return
	}
	if limit < 1 || limit > 100 {
		utils.WriteErrorResponse(w, http.StatusBadRequest, "Limit must be between 1 and 100", "")
		return
	}

	filters = types.TodoFilter{
		Completed: th.parseBooleanFilter(r.URL.Query().Get("completed")),
		Priority:  r.URL.Query().Get("priority"),
		Tag:       r.URL.Query().Get("tag"),
		Search:    r.URL.Query().Get("q"),
		SortBy:    r.URL.Query().Get("sort_by"),
		SortOrder: r.URL.Query().Get("sort_order"),
		Page:      page,
		Limit:     limit,
	}

	todos, err := th.todoService.GetTodos(r.Context(), filters)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to get todos", err.Error())
		return
	}
	utils.WriteSuccessResponse(w, http.StatusOK, todos, "successfully fetched todos")

}

func (th *TodoHandler) GetTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	todo, err := th.todoService.GetTodoByID(r.Context(), id)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to get todo", err.Error())
		return
	}
	utils.WriteSuccessResponse(w, http.StatusOK, todo, "successfully fetched todo")
}

func (th *TodoHandler) DeleteTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	err := th.todoService.DeleteTodoByID(r.Context(), id)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to delete todo", err.Error())
		return
	}
	utils.WriteSuccessResponse(w, http.StatusOK, nil, "successfully deleted todo")
}

func (th *TodoHandler) UpdateTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req types.CreateTodoRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		slog.Error("Invalid json", "error", err.Error())
		utils.WriteErrorResponse(w, http.StatusBadRequest, "invalid json", err.Error())
		return
	}

	err = th.todoService.UpdateTodoByID(r.Context(), id, &req)
}

func (th *TodoHandler) MarkTodoAsCompletedHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := th.todoService.MarkTodoAsCompleted(r.Context(), id)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to mark todo as completed", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "successfully marked todo as completed")
}

func (th *TodoHandler) MarkTodoAsInCompletedHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := th.todoService.MarkTodoAsInCompleted(r.Context(), id)
	if err != nil {
		utils.WriteErrorResponse(w, http.StatusInternalServerError, "failed to mark todo as incompleted", err.Error())
		return
	}

	utils.WriteSuccessResponse(w, http.StatusOK, nil, "successfully marked todo as incompleted")
}

// helper functions
func (th *TodoHandler) parseIntOrDefault(valueStr string, fallback int) int {
	if valueStr == "" {
		return fallback
	}

	valueInt, err := strconv.Atoi(valueStr)

	if err != nil {
		return fallback
	}
	return valueInt
}

func (th *TodoHandler) parseBooleanFilter(valueStr string) *bool {
	if valueStr == "" {
		return nil // No filter
	}

	switch strings.ToLower(valueStr) {
	case "true", "1":
		val := true
		return &val
	case "false", "0":
		val := false
		return &val
	default:
		return nil
	}
}
