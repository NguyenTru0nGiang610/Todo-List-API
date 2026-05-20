package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"todo-api-go/internal/models"
)

type TodoListOptions struct {
	Page   int
	Limit  int
	Status string
	Sort   string
}

type TodoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Create(ctx context.Context, todo *models.Todo) error {
	query := `
		INSERT INTO todos (user_id, title, description, status)
		VALUES (?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, query, todo.UserID, todo.Title, todo.Description, todo.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	todo.ID = id

	return nil
}

func (r *TodoRepository) List(ctx context.Context, userID int64, opts TodoListOptions) ([]models.Todo, int, error) {
	where := []string{"user_id = ?"}
	args := []interface{}{userID}

	if opts.Status != "" {
		where = append(where, "status = ?")
		args = append(args, opts.Status)
	}

	whereSQL := strings.Join(where, " AND ")

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM todos WHERE %s", whereSQL)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (opts.Page - 1) * opts.Limit
	queryArgs := append(args, opts.Limit, offset)
	query := fmt.Sprintf(`
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM todos
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, whereSQL, orderBy(opts.Sort))

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	todos := make([]models.Todo, 0)
	for rows.Next() {
		var todo models.Todo
		if err := rows.Scan(
			&todo.ID,
			&todo.UserID,
			&todo.Title,
			&todo.Description,
			&todo.Status,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return todos, total, nil
}

func (r *TodoRepository) FindByID(ctx context.Context, id int64) (*models.Todo, error) {
	query := `
		SELECT id, user_id, title, description, status, created_at, updated_at
		FROM todos
		WHERE id = ?
		LIMIT 1
	`

	var todo models.Todo
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&todo.ID,
		&todo.UserID,
		&todo.Title,
		&todo.Description,
		&todo.Status,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func (r *TodoRepository) Update(ctx context.Context, todo *models.Todo) error {
	query := `
		UPDATE todos
		SET title = ?, description = ?, status = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, todo.Title, todo.Description, todo.Status, todo.ID)
	return err
}

func (r *TodoRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM todos WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func orderBy(sort string) string {
	switch sort {
	case "created_at_asc":
		return "created_at ASC"
	case "updated_at_desc":
		return "updated_at DESC"
	case "updated_at_asc":
		return "updated_at ASC"
	case "title_asc":
		return "title ASC"
	case "title_desc":
		return "title DESC"
	default:
		return "created_at DESC"
	}
}
