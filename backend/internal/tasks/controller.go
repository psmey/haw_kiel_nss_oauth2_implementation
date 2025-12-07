package tasks

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	authmiddleware "github.com/psmey/todoapp/internal/auth/middleware"
	"github.com/psmey/todoapp/internal/http/api"
)

type ControllerInterface interface {
	GetTasks(writer http.ResponseWriter, request *http.Request)
	PostTask(writer http.ResponseWriter, request *http.Request)
	DeleteTask(writer http.ResponseWriter, request *http.Request, id api.TaskId)
	PutTask(writer http.ResponseWriter, request *http.Request, id api.TaskId)
}

var _ ControllerInterface = &Controller{}

type Controller struct {
	service ServiceInterface
}

func NewController(service ServiceInterface) *Controller {
	return &Controller{service: service}
}

func (controller *Controller) GetTasks(writer http.ResponseWriter, request *http.Request) {
	userId, err := authmiddleware.GetUserId(request)
	if err != nil {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	tasks, err := controller.service.GetTasks(userId)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(tasks)
}

func (controller *Controller) PostTask(writer http.ResponseWriter, request *http.Request) {
	userId, err := authmiddleware.GetUserId(request)
	if err != nil {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	var incomingTask api.IncomingTask

	if err := json.NewDecoder(request.Body).Decode(&incomingTask); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	task := &Task{
		Id:     uuid.New(),
		UserId: *userId,
		Title:  incomingTask.Title,
		Done:   incomingTask.Done,
	}

	if err := controller.service.CreateTask(task); err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(task)
}

func (controller *Controller) DeleteTask(writer http.ResponseWriter, request *http.Request, id api.TaskId) {
	userId, err := authmiddleware.GetUserId(request)
	if err != nil {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	if err := controller.service.DeleteTask(&id, userId); err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

func (controller *Controller) PutTask(writer http.ResponseWriter, request *http.Request, id api.TaskId) {
	userId, err := authmiddleware.GetUserId(request)
	if err != nil {
		writer.WriteHeader(http.StatusUnauthorized)
		return
	}

	var incomingTask api.IncomingTask
	if err := json.NewDecoder(request.Body).Decode(&incomingTask); err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	task := &Task{
		Id:     id,
		UserId: *userId,
		Title:  incomingTask.Title,
		Done:   incomingTask.Done,
	}

	if err := controller.service.UpdateTask(task); err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	json.NewEncoder(writer).Encode(task)
}
