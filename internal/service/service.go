package service

import "to_do_pet/internal/models"

type Storage interface {
	CreateTask(ChatID int, Title string) error
	GetTasks(ChatID int) ([]models.User, error)
	DeleteTask(ID int, ChatID int) error
	CompleteTask(ID int, ChatID int) error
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

func (s *Service) GetTasks(ChatID int) ([]models.User, error) {
	return s.service.GetTasks(ChatID)
}

func (s *Service) DeleteTask(ID int, ChatID int) error {
	return s.service.DeleteTask(ID, ChatID)
}

func (s *Service) CompleteTask(ID int, ChatID int) error {
	return s.service.CompleteTask(ID, ChatID)
}
