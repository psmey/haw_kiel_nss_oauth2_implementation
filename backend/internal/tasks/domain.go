package tasks

import "github.com/google/uuid"

type Task struct {
	Id     uuid.UUID
	UserId uuid.UUID
	Title  string
	Done   bool
}
