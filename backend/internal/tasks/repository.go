package tasks

import (
	"database/sql"

	"github.com/google/uuid"
)

type RepositoryInterface interface {
	GetTasks()
	PostTask()
	DeleteTask()
	PutTask(id uuid.UUID)
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (repository *Repository) GetTasks() {

}

func (repository *Repository) PostTask() {

}

func (repository *Repository) DeleteTask() {

}

func (repository *Repository) PutTask(id uuid.UUID) {

}
