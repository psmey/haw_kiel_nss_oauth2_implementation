package tasks

import (
	"database/sql"

	"github.com/google/uuid"
)

type RepositoryInterface interface {
	GetTasks(userId uuid.UUID)
	PostTask(task Task, userId uuid.UUID)
	DeleteTask(id uuid.UUID, userId uuid.UUID)
	PutTask(id uuid.UUID, userId uuid.UUID)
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

func (repository *Repository) GetTasks() {

}

func (repository *Repository) PostTask() {

}

func (repository *Repository) DeleteTask() {

}

func (repository *Repository) PutTask(id uuid.UUID) {

}
