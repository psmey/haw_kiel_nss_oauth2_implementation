package tasks

import "database/sql"

type RepositoryInterface interface {
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}
