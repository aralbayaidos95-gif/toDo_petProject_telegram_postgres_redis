package service

import "to_do_pet/internal/models"

type Storage interface {
	CreateTask(ChatID int, Title string) error
	GetTasks() ([]models.User, error)
	DeleteTask(ID int) error
	CompleteTask(ID int) error
}

type Service struct {
	service Storage
}

func NewService(s Storage) *Service {
	return &Service{service: s}
}

func (s *Service) CreateTask(ChatID int, Title string) error {
	return s.service.CreateTask(ChatID, Title)
}

func (s *Service) GetTasks() ([]models.User, error) {
	return s.service.GetTasks()
}

func (s *Service) DeleteTask(ID int) error {
	return s.service.DeleteTask(ID)
}

func (s *Service) CompleteTask(ID int) error {
	return s.service.CompleteTask(ID)
}
