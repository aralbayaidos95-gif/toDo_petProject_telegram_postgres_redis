package service

import (
	"fmt"
	"to_do_pet/internal/models"

	"github.com/redis/go-redis/v9"
)

type Storage interface {
	CreateTask(ChatID int, Title string) error
	GetTasks(ChatID int) ([]models.User, error)
	DeleteTask(ID int, ChatID int) error
	CompleteTask(ID int, ChatID int) error
}

type Redis interface {
	GetTasks(ChatID int) ([]models.User, error)
	SetTasks(ChatID int, tasks []models.User) error
	DeleteTasks(ChatID int) error
}

type Service struct {
	service Storage
	redis   Redis
}

func NewService(s Storage, r Redis) *Service {
	return &Service{service: s, redis: r}
}

func (s *Service) CreateTask(ChatID int, Title string) error {
	if err := s.service.CreateTask(ChatID, Title); err != nil {
		return err
	}

	tasks, err := s.service.GetTasks(ChatID)

	if err != nil {
		return err
	}

	return s.redis.SetTasks(ChatID, tasks)
}

func (s *Service) GetTasks(ChatID int) ([]models.User, error) {
	tasks, err := s.redis.GetTasks(ChatID)

	if err == redis.Nil {
		tasks, err := s.service.GetTasks(ChatID)
		if err != nil {
			return nil, err
		}

		if err := s.redis.SetTasks(ChatID, tasks); err != nil {
			return nil, err
		}
		fmt.Println("данные из Postgresql")
		return tasks, nil
	}

	if err != nil {
		return nil, err
	}
	fmt.Println("Данные из Redis")

	return tasks, nil
}

func (s *Service) DeleteTask(ID int, ChatID int) error {

	if err := s.service.DeleteTask(ID, ChatID); err != nil {
		return err
	}

	return s.redis.DeleteTasks(ChatID)
}

func (s *Service) CompleteTask(ID int, ChatID int) error {

	if err := s.service.CompleteTask(ID, ChatID); err != nil {
		return err
	}

	return s.redis.DeleteTasks(ChatID)
}
