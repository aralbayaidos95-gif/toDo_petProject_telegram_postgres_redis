package storage

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
	"to_do_pet/internal/models"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	redis *redis.Client
}

func NewRedis(ConnRed string) *Redis {
	rdb := redis.NewClient(&redis.Options{
		Addr: ConnRed,
	})

	return &Redis{redis: rdb}
}

func (r *Redis) GetTasks(ChatID int) ([]models.User, error) {
	data, err := r.redis.Get(context.Background(), strconv.Itoa(ChatID)).Result()
	if err == redis.Nil {
		return nil, redis.Nil
	}

	if err != nil {
		return nil, err
	}

	var tasks []models.User

	err = json.Unmarshal([]byte(data), &tasks)

	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Redis) SetTasks(ChatID int, tasks []models.User) error {
	data, err := json.Marshal(tasks)

	if err != nil {
		return err
	}

	return r.redis.Set(context.Background(), strconv.Itoa(ChatID), data, 10*time.Minute).Err()
}

func (r *Redis) DeleteTasks(ChatID int) error {
	return r.redis.Del(context.Background(), strconv.Itoa(ChatID)).Err()
}
