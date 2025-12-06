package tasks

import (
	"net/http"

	"github.com/psmey/todoapp/internal/http/api"
)

type ControllerInterface interface {
	GetTasks(writer http.ResponseWriter, response *http.Request)
	PostTask(writer http.ResponseWriter, response *http.Request)
	DeleteTask(writer http.ResponseWriter, response *http.Request, id api.TaskId)
	PutTask(writer http.ResponseWriter, response *http.Request, id api.TaskId)
}

var _ ControllerInterface = &Controller{}

type Controller struct {
	service ServiceInterface
}

func NewController(service ServiceInterface) *Controller {
	return &Controller{service: service}
}

func (controller *Controller) GetTasks(writer http.ResponseWriter, response *http.Request) {
	writer.WriteHeader(http.StatusNotImplemented)
}

func (controller *Controller) PostTask(writer http.ResponseWriter, response *http.Request) {
	writer.WriteHeader(http.StatusNotImplemented)
}

func (controller *Controller) DeleteTask(writer http.ResponseWriter, response *http.Request, id api.TaskId) {
	writer.WriteHeader(http.StatusNotImplemented)
}

func (controller *Controller) PutTask(writer http.ResponseWriter, response *http.Request, id api.TaskId) {
	writer.WriteHeader(http.StatusNotImplemented)
}
