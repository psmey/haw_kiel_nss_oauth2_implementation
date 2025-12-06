package tasks

import "github.com/google/uuid"

type ServiceInterface interface {
	GetTasks()
	PostTask()
	DeleteTask()
	PutTask(id uuid.UUID)
}

type Service struct {
	repository RepositoryInterface
}

func NewService(repository RepositoryInterface) *Service {
	return &Service{repository: repository}
}

func (service *Service) GetTasks() {

}

func (service *Service) PostTask() {

}

func (service *Service) DeleteTask() {

}

func (service *Service) PutTask(id uuid.UUID) {

}
