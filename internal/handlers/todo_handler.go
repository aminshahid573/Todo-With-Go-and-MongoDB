package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/aminshahid573/todo-with-mongo/internal/services"
	"github.com/aminshahid573/todo-with-mongo/internal/types"
	"github.com/aminshahid573/todo-with-mongo/internal/utils"
	"github.com/go-playground/validator"
)

type TodoHandler struct {
	todoService    *services.TodoService
	responseWriter *utils.ResponseWriter
}

func NewTodoHandler(todoService *services.TodoService, responseWriter *utils.ResponseWriter) *TodoHandler {
	return &TodoHandler{
		todoService:    todoService,
		responseWriter: responseWriter,
	}
}

func (th *TodoHandler) CreateTodoHandler(w http.ResponseWriter, r *http.Request) {
	var req types.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		th.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}

	validate := validator.New()
	if err := validate.Struct(req); err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}

	createdTodoResponse, err := th.todoService.CreateTodo(r.Context(), &req)
	if err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}

	th.responseWriter.Success(w, http.StatusOK, createdTodoResponse, "Todo Created successfully")
}

func (th *TodoHandler) GetTodosHandler(w http.ResponseWriter, r *http.Request) {

	var filters types.TodoFilter
	page := th.parseIntOrDefault(r.URL.Query().Get("page"), 1)
	limit := th.parseIntOrDefault(r.URL.Query().Get("limit"), 10)

	if page < 1 {
		th.responseWriter.Error(w, http.StatusBadRequest, "BAD_REQUEST", "Page must be greater than 0")
		return
	}
	if limit < 1 || limit > 100 {
		th.responseWriter.Error(w, http.StatusBadRequest, "BAD_REQUEST", "Limit must be between 1 and 100")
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
		th.responseWriter.HandleError(w, err)
		return
	}
	th.responseWriter.Success(w, http.StatusOK, todos, "successfully fetched todos")

}

func (th *TodoHandler) GetTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	todo, err := th.todoService.GetTodoByID(r.Context(), id)

	if err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}
	th.responseWriter.Success(w, http.StatusOK, todo, "successfully fetched todo")
}

func (th *TodoHandler) DeleteTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := th.todoService.DeleteTodoByID(r.Context(), id); err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}
	th.responseWriter.Success(w, http.StatusOK, nil, "successfully deleted todo")
}

func (th *TodoHandler) UpdateTodoByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req types.CreateTodoRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		th.responseWriter.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request format")
		return
	}

	if err := th.todoService.UpdateTodoByID(r.Context(), id, &req); err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}

	th.responseWriter.Success(w, http.StatusOK, nil, "Todo updated successfully")

}

func (th *TodoHandler) MarkTodoAsCompletedHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := th.todoService.MarkTodoAsCompleted(r.Context(), id)
	if err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}

	th.responseWriter.Success(w, http.StatusOK, nil, "successfully marked todo as completed")
}

func (th *TodoHandler) MarkTodoAsInCompletedHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	err := th.todoService.MarkTodoAsInCompleted(r.Context(), id)
	if err != nil {
		th.responseWriter.HandleError(w, err)
		return
	}

	th.responseWriter.Success(w, http.StatusOK, nil, "successfully marked todo as incompleted")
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
