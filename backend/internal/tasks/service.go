package tasks

import (
	"errors"

	"github.com/google/uuid"
)

type ServiceInterface interface {
	GetTasks(userId *uuid.UUID) ([]Task, error)
	CreateTask(task *Task) error
	DeleteTask(id, userId *uuid.UUID) error
	UpdateTask(task *Task) error
}

type Service struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{repository: repository}
}

func (service *Service) GetTasks(userId *uuid.UUID) ([]Task, error) {
	tasks, err := service.repository.SelectTasks(userId)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (service *Service) CreateTask(task *Task) error {
	rowsAffected, err := service.repository.InsertTask(task)
	if err != nil {
		return err
	}

	if rowsAffected != 1 {
		return errors.New("could not insert task")
	}

	return nil
}

func (service *Service) DeleteTask(id, userId *uuid.UUID) error {
	_, err := service.repository.DeleteTask(id, userId)
	if err != nil {
		return err
	}

	return nil
}

func (service *Service) UpdateTask(task *Task) error {
	_, err := service.repository.UpdateTask(task)
	if err != nil {
		return err
	}

	return nil
}
