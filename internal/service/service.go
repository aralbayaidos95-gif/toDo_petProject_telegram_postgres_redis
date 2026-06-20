package service

import "to_do_pet/internal/models"

type Storage interface {
	CreateTask(ChatID int, Title string)
	GetTasks() []models.User
	DeleteTask(ID int)
	CompleteTask(ID int)
}

type Service struct {
	service Storage
}

func NewService(s Storage) *Service {
	return &Service{service: s}
}

func (s *Service) CreateTask(ChatID int, Title string) {
	s.service.CreateTask(ChatID, Title)
}

func (s *Service) GetTasks() []models.User {
	return s.service.GetTasks()
}

func (s *Service) DeleteTask(ID int) {
	s.service.DeleteTask(ID)
}

func (s *Service) CompleteTask(ID int) {
	s.service.CompleteTask(ID)
}
