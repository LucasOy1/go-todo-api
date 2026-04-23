package repository

import (
    "database/sql"
    _ "github.com/lib/pq"
	"github.com/LucasOy1/go-todo-api/internal/model"
)

func NewPostgresDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	_, err:= db.Exec(
		`CREATE TABLE IF NOT EXISTS tasks (
    id          SERIAL PRIMARY KEY,
    title       VARCHAR(200) NOT NULL,
    description TEXT,
    completed   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMP NOT NULL DEFAULT NOW());
	`)
	return err
}

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
    return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(req model.CreateTaskRequest) (*model.Task, error) {
	var t model.Task
	err := r.db.QueryRow(
		`INSERT INTO tasks (title, description)
		VALUES ($1, $2)
		RETURNING id, title, description, completed, created_at`, 
	req.Title, req.Description).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt,)
	
	return &t, err
}

func (r *TaskRepository) GetAll() ([]model.Task, error) {
	rows, err := r.db.Query(`SELECT id, title, description, completed, created_at FROM tasks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt);
		err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *TaskRepository) GetByID(id int) (*model.Task, error) {
	var t model.Task
	err := r.db.QueryRow(
	`SELECT id, title, description, completed, created_at FROM tasks WHERE id = $1`, id).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)
	if err == sql.ErrNoRows	{
		return nil, model.ErrTaskNotFound
	}
	return &t, err
}

func (r *TaskRepository) Update(id int, req model.UpdateTaskRequest) (*model.Task, error) {
	var t model.Task
	err := r.db.QueryRow(
		`UPDATE tasks SET title = $1, description = $2, completed = $3 WHERE id = $4 RETURNING id, title, description, completed, created_at`,
		req.Title, req.Description, req.Completed, id).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, model.ErrTaskNotFound
	}
	return &t, err
}

func (r *TaskRepository) Delete(id int) error {
	result, err := r.db.Exec(`DELETE FROM tasks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return model.ErrTaskNotFound
	}
	return nil
}