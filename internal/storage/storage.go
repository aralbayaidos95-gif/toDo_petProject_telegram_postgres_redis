package storage

import (
	"context"
	"errors"
	"fmt"
	"to_do_pet/internal/models"

	"github.com/jackc/pgx/v5"
)

type Storage struct {
	pos *pgx.Conn
}

func NewStorage(ConnPos string) *Storage {
	conn, err := pgx.Connect(context.Background(), ConnPos)

	if err != nil {
		panic(err)
	}

	return &Storage{pos: conn}
}

func (s *Storage) Ping() {
	err := s.pos.Ping(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println("succes!")
}

func (s *Storage) CreateTask(ChatID int, Title string) error {
	_, err := s.pos.Exec(context.Background(),
		`INSERT INTO tasks (chat_id, title) 
		VALUES($1,$2);`,
		ChatID,
		Title,
	)

	return err
}

func (s *Storage) GetTasks(ChatID int) ([]models.User, error) {
	rows, err := s.pos.Query(context.Background(),
		`SELECT id,chat_id,title,done
		FROM tasks WHERE chat_id=$1;`,
		ChatID)

	if err != nil {
		return nil, err
	}
	var tasks []models.User

	for rows.Next() {
		var task models.User
		err := rows.Scan(&task.ID, &task.ChatID, &task.Title, &task.Done)

		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (s *Storage) DeleteTask(ID int, ChatID int) error {
	res, err := s.pos.Exec(context.Background(),
		`DELETE FROM tasks WHERE id=$1 AND chat_id=$2;`,
		ID,
		ChatID)

	count := res.RowsAffected()

	if count == 0 {
		return errors.New("неверный ID")
	}

	return err
}

func (s *Storage) CompleteTask(ID int, ChatID int) error {
	res, err := s.pos.Exec(context.Background(),
		`UPDATE tasks SET done=TRUE WHERE id=$1 AND chat_id=$2;`,
		ID,
		ChatID)

	count := res.RowsAffected()

	if count == 0 {
		return errors.New("неверный ID")
	}

	return err
}
