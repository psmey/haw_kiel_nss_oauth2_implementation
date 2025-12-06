package server

import (
	"github.com/psmey/time_tracker/internal/http/api"
)

type Server struct {
	api.Unimplemented
}

var _ api.ServerInterface = &Server{}

func New() *Server {
	return &Server{}
}
