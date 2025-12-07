package tasks

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/psmey/todoapp/internal/logger"
)

type RepositoryInterface interface {
	SelectTasks(userId *uuid.UUID) ([]Task, error)
	InsertTask(task *Task) (int64, error)
	DeleteTask(id, userId *uuid.UUID) (int64, error)
	UpdateTask(task *Task) (int64, error)
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func EnsureDBTable(db *sql.DB) error {
	query := `
    CREATE TABLE IF NOT EXISTS tasks (
        id UUID PRIMARY KEY,
        user_id UUID NOT NULL,
        title TEXT NOT NULL,
        done BOOLEAN NOT NULL DEFAULT false
    );`

	_, err := db.Exec(query)

	return err
}

func (repository *Repository) SelectTasks(userId *uuid.UUID) ([]Task, error) {
	query := `
        SELECT id, user_id, title, done
        FROM tasks
        WHERE user_id = $1
    `

	rows, err := repository.db.Query(query, userId)
	if err != nil {
		logger.LogError("failed to fetch tasks", err)
		return nil, err
	}
	defer rows.Close()

	tasks := []Task{}

	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.Id, &task.UserId, &task.Title, &task.Done); err != nil {
			logger.LogError("failed to scan row", err)
			return nil, err
		}
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (repository *Repository) InsertTask(task *Task) (int64, error) {
	query := `
	INSERT INTO tasks (id, user_id, title, done)
	VALUES ($1, $2, $3, $4)
	`

	result, err := repository.db.Exec(
		query,
		task.Id,
		task.UserId,
		task.Title,
		task.Done,
	)
	if err != nil {
		logger.LogError("failed to create task on db", err)
		return -1, err
	}

	rowsAffected, err := result.RowsAffected()
	logger.LogDebug("extract rows affected", "rowsAffected", rowsAffected)
	if err != nil {
		logger.LogError("failed to get rows affected", err)
		return -1, err
	}

	return rowsAffected, nil
}

func (repository *Repository) DeleteTask(id, userId *uuid.UUID) (int64, error) {
	query := `
        DELETE FROM tasks
        WHERE id = $1 AND user_id = $2
    `

	result, err := repository.db.Exec(query, id, userId)
	if err != nil {
		logger.LogError("failed to delete task", err)
		return -1, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.LogError("failed to get rows affected", err)
		return -1, err
	}

	return rowsAffected, nil
}

func (repository *Repository) UpdateTask(task *Task) (int64, error) {
	query := `
        UPDATE tasks
        SET title = $1, done = $2
        WHERE id = $3 AND user_id = $4
    `

	result, err := repository.db.Exec(
		query,
		task.Title,
		task.Done,
		task.Id,
		task.UserId,
	)
	if err != nil {
		logger.LogError("failed to update task", err)
		return -1, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logger.LogError("failed to get rows affected", err)
		return -1, err
	}

	return rowsAffected, nil
}
