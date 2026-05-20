package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"todo-api-go/internal/middleware"
	"todo-api-go/internal/repositories"
	"todo-api-go/internal/services"
)

type TodoHandler struct {
	todoService *services.TodoService
}

type todoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

func NewTodoHandler(todoService *services.TodoService) *TodoHandler {
	return &TodoHandler{todoService: todoService}
}

func (h *TodoHandler) ListTodos(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	opts := repositories.TodoListOptions{
		Page:   parseQueryInt(c.Query("page"), 1),
		Limit:  parseQueryInt(c.Query("limit"), 10),
		Status: c.Query("status"),
		Sort:   c.Query("sort"),
	}

	result, err := h.todoService.ListTodos(c.Request.Context(), userID, opts)
	if err != nil {
		respondWithTodoError(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req todoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	todo, err := h.todoService.CreateTodo(c.Request.Context(), userID, req.Title, req.Description, req.Status)
	if err != nil {
		respondWithTodoError(c, err)
		return
	}

	c.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) GetTodo(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	todoID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	todo, err := h.todoService.GetTodo(c.Request.Context(), userID, todoID)
	if err != nil {
		respondWithTodoError(c, err)
		return
	}

	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	todoID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	var req todoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithError(c, http.StatusBadRequest, "invalid request body")
		return
	}

	todo, err := h.todoService.UpdateTodo(c.Request.Context(), userID, todoID, req.Title, req.Description, req.Status)
	if err != nil {
		respondWithTodoError(c, err)
		return
	}

	c.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respondWithError(c, http.StatusUnauthorized, "unauthorized")
		return
	}

	todoID, ok := parseIDParam(c, "id")
	if !ok {
		return
	}

	if err := h.todoService.DeleteTodo(c.Request.Context(), userID, todoID); err != nil {
		respondWithTodoError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "todo deleted successfully"})
}

func parseIDParam(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		respondWithError(c, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func parseQueryInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func respondWithTodoError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrTitleRequired):
		respondWithError(c, http.StatusBadRequest, "title is required")
	case errors.Is(err, services.ErrInvalidStatus):
		respondWithError(c, http.StatusBadRequest, "status must be pending or done")
	case errors.Is(err, services.ErrInvalidSort):
		respondWithError(c, http.StatusBadRequest, "invalid sort value")
	case errors.Is(err, services.ErrTodoNotFound):
		respondWithError(c, http.StatusNotFound, "todo not found")
	case errors.Is(err, services.ErrForbidden):
		respondWithError(c, http.StatusForbidden, "forbidden")
	default:
		respondWithError(c, http.StatusInternalServerError, "internal server error")
	}
}
