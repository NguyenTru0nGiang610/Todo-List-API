package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"todo-api-go/internal/models"
	"todo-api-go/internal/repositories"
)

var (
	ErrTodoNotFound  = errors.New("todo not found")
	ErrForbidden     = errors.New("forbidden")
	ErrInvalidStatus = errors.New("status must be pending or done")
	ErrInvalidSort   = errors.New("sort must be one of created_at_desc, created_at_asc, updated_at_desc, updated_at_asc, title_asc, title_desc")
	ErrTitleRequired = errors.New("title is required")
)

type TodoListResult struct {
	Todos []models.Todo `json:"todos"`
	Meta  TodoListMeta  `json:"meta"`
}

type TodoListMeta struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Total      int    `json:"total"`
	TotalPages int    `json:"total_pages"`
	Status     string `json:"status,omitempty"`
	Sort       string `json:"sort"`
}

type TodoService struct {
	todoRepository *repositories.TodoRepository
}

func NewTodoService(todoRepository *repositories.TodoRepository) *TodoService {
	return &TodoService{todoRepository: todoRepository}
}

func (s *TodoService) CreateTodo(ctx context.Context, userID int64, title, description, status string) (*models.Todo, error) {
	title = strings.TrimSpace(title)
	status = strings.TrimSpace(status)

	if title == "" {
		return nil, ErrTitleRequired
	}
	if status == "" {
		status = models.TodoStatusPending
	}
	if !isValidStatus(status) {
		return nil, ErrInvalidStatus
	}

	todo := &models.Todo{
		UserID:      userID,
		Title:       title,
		Description: strings.TrimSpace(description),
		Status:      status,
	}

	if err := s.todoRepository.Create(ctx, todo); err != nil {
		return nil, err
	}

	now := time.Now()
	todo.CreatedAt = now
	todo.UpdatedAt = now

	return todo, nil
}

func (s *TodoService) ListTodos(ctx context.Context, userID int64, opts repositories.TodoListOptions) (*TodoListResult, error) {
	opts = normalizeListOptions(opts)

	if opts.Status != "" && !isValidStatus(opts.Status) {
		return nil, ErrInvalidStatus
	}
	if !isValidSort(opts.Sort) {
		return nil, ErrInvalidSort
	}

	todos, total, err := s.todoRepository.List(ctx, userID, opts)
	if err != nil {
		return nil, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = (total + opts.Limit - 1) / opts.Limit
	}

	return &TodoListResult{
		Todos: todos,
		Meta: TodoListMeta{
			Page:       opts.Page,
			Limit:      opts.Limit,
			Total:      total,
			TotalPages: totalPages,
			Status:     opts.Status,
			Sort:       opts.Sort,
		},
	}, nil
}

func (s *TodoService) GetTodo(ctx context.Context, userID, todoID int64) (*models.Todo, error) {
	todo, err := s.todoRepository.FindByID(ctx, todoID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTodoNotFound
		}
		return nil, err
	}

	if todo.UserID != userID {
		return nil, ErrForbidden
	}

	return todo, nil
}

func (s *TodoService) UpdateTodo(ctx context.Context, userID, todoID int64, title, description, status string) (*models.Todo, error) {
	title = strings.TrimSpace(title)
	status = strings.TrimSpace(status)

	if title == "" {
		return nil, ErrTitleRequired
	}
	if !isValidStatus(status) {
		return nil, ErrInvalidStatus
	}

	todo, err := s.GetTodo(ctx, userID, todoID)
	if err != nil {
		return nil, err
	}

	todo.Title = title
	todo.Description = strings.TrimSpace(description)
	todo.Status = status

	if err := s.todoRepository.Update(ctx, todo); err != nil {
		return nil, err
	}

	todo.UpdatedAt = time.Now()
	return todo, nil
}

func (s *TodoService) DeleteTodo(ctx context.Context, userID, todoID int64) error {
	todo, err := s.GetTodo(ctx, userID, todoID)
	if err != nil {
		return err
	}

	return s.todoRepository.Delete(ctx, todo.ID)
}

func normalizeListOptions(opts repositories.TodoListOptions) repositories.TodoListOptions {
	if opts.Page <= 0 {
		opts.Page = 1
	}
	if opts.Limit <= 0 {
		opts.Limit = 10
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}
	if opts.Sort == "" {
		opts.Sort = "created_at_desc"
	}
	opts.Status = strings.TrimSpace(opts.Status)
	opts.Sort = strings.TrimSpace(opts.Sort)
	return opts
}

func isValidStatus(status string) bool {
	return status == models.TodoStatusPending || status == models.TodoStatusDone
}

func isValidSort(sort string) bool {
	switch sort {
	case "created_at_desc", "created_at_asc", "updated_at_desc", "updated_at_asc", "title_asc", "title_desc":
		return true
	default:
		return false
	}
}
