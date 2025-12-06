package server

import (
	"github.com/psmey/todoapp/internal/http/api"
	"github.com/psmey/todoapp/internal/tasks"
)

type Server struct {
	tasks.ControllerInterface
}

var _ api.ServerInterface = &Server{}

func New(tasksController tasks.ControllerInterface) *Server {
	return &Server{tasksController}
}
