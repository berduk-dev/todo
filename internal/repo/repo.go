package repo

import (
	"context"
	"fmt"
	"github.com/berduk-dev/TODO/internal/model"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db *pgx.Conn
}

func New(db *pgx.Conn) Repository {
	return Repository{
		db: db,
	}
}

func (r *Repository) GetUserByID(ctx context.Context, userID int) (model.User, error) {
	var user model.User

	err := r.db.QueryRow(
		ctx,
		`SELECT
				id,
				name,
				email,
				created_at,
				updated_at
		FROM users
	   	WHERE id=$1`,
		userID).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("error GetUserByID QueryRow: %w", err)
	}
	return user, nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User

	err := r.db.QueryRow(
		ctx,
		`SELECT
				id,
				name,
				email,
				created_at,
				updated_at
		FROM users
	   	WHERE email=$1`,
		email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("error GetUserByEmail QueryRow: %w", err)
	}
	return user, nil
}

func (r *Repository) GetPageByID(ctx context.Context, pageID int) (model.Page, error) {
	var page model.Page

	err := r.db.QueryRow(
		ctx,
		`SELECT 
				id, 
				name, 
				user_id, 
				created_at, 
				updated_at 
		FROM pages 
		WHERE id=$1`,
		pageID).Scan(
		&page.ID,
		&page.Name,
		&page.UserID,
		&page.CreatedAt,
		&page.UpdatedAt,
	)
	if err != nil {
		return model.Page{}, fmt.Errorf("error GetPageByID QueryRow: %w", err)
	}
	return page, nil
}

func (r *Repository) GetPagesByUserID(ctx context.Context, userID int) ([]model.Page, error) {
	rows, err := r.db.Query(
		ctx, `
		SELECT id, name, user_id, created_at, updated_at 
		FROM pages 
		WHERE user_id=$1
		ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("error GetPagesByUserID query failed: %w", err)
	}
	defer rows.Close()

	var pages []model.Page
	for rows.Next() {
		var page model.Page
		err = rows.Scan(&page.ID, &page.Name, &page.UserID, &page.CreatedAt, &page.UpdatedAt)
		pages = append(pages, page)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return pages, nil
}

func (r *Repository) GetTasksByPageID(ctx context.Context, pageID int) ([]model.Task, error) {
	var tasks []model.Task

	rows, err := r.db.Query(
		ctx, `
		SELECT id, body, page_id, is_done, created_at, updated_at
		FROM tasks
		WHERE page_id=$1`,
		pageID,
	)
	if err != nil {
		return nil, fmt.Errorf("error GetTasksByPageID query failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var task model.Task
		err = rows.Scan(&task.ID, &task.Body, &task.PageID, &task.IsDone, &task.CreatedAt, &task.UpdatedAt)
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *Repository) CreateUser(ctx context.Context, params model.CreateUserRequest) error {
	_, err := r.db.Exec(
		ctx, `
		INSERT INTO users 
    	(name, email, hashed_password) 
		VALUES ($1, $2, $3)`,
		params.Name, params.Email, params.Password,
	)
	if err != nil {
		return fmt.Errorf("error CreateUser Exec: %w", err)
	}

	return nil
}

func (r *Repository) CreatePage(ctx context.Context, params model.CreatePageRequest) error {
	_, err := r.db.Exec(
		ctx,
		`INSERT INTO pages 
    	(name, user_id) 
		VALUES ($1, $2)`,
		params.Name, params.UserID,
	)
	if err != nil {
		return fmt.Errorf("error CreatePage Exec: %w", err)
	}

	return nil
}

func (r *Repository) CreateTask(ctx context.Context, params model.CreateTaskRequest) error {
	_, err := r.db.Exec(
		ctx,
		`INSERT INTO tasks 
    	(body, page_id, is_done) 
		VALUES ($1, $2, $3)`,
		params.Body, params.PageID, params.IsDone,
	)
	if err != nil {
		return fmt.Errorf("error CreatePage Exec: %w", err)
	}

	return nil
}
