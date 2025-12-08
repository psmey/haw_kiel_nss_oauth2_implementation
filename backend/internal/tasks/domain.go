package tasks

import "github.com/google/uuid"

type Task struct {
	Id     uuid.UUID `json:"id"`
	UserId uuid.UUID `json:"userId"`
	Title  string    `json:"title"`
	Done   bool      `json:"done"`
}
