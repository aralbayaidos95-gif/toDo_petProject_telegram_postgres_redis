package telegram

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"to_do_pet/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Service interface {
	CreateTask(ChatID int, Title string) error
	GetTasks(ChatID int) ([]models.User, error)
	DeleteTask(ID int, ChatID int) error
	CompleteTask(ID int, ChatID int) error
}

type Telegram struct {
	telegram Service
}

func NewTelegram(s Service) *Telegram {
	return &Telegram{telegram: s}
}

func (t *Telegram) Run() {
	bot, err := tgbotapi.NewBotAPI(os.Getenv("TELEGRAM_APITOKEN"))
	if err != nil {
		log.Panic(err)
	}

	// bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil { // ignore any non-Message updates
			continue
		}

		if update.Message.Text == "/start" {
			text := `
			Добро пожаловать!

			Выберите команду:

			/add <задача>    - добавить задачу
			/list            - показать список задачи
			/done <id>       - завершить задачу
			/delete <id>     - удалить задачу
			`
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
			bot.Send(msg)
			continue
		}

		text := update.Message.Text

		cmdAndTitle := strings.SplitN(text, " ", 2)

		cmd := cmdAndTitle[0]

		switch cmd {
		case "/add":
			if len(cmdAndTitle) != 2 {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверная команда")
				bot.Send(msg)
				continue
			}
			title := cmdAndTitle[1]
			err := t.telegram.CreateTask(int(update.Message.Chat.ID), title)
			if err != nil {
				fmt.Println(err)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка, повторите попытку")
				bot.Send(msg)
				continue
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Задача добавлена в список")
			bot.Send(msg)

		case "/list":
			tasks, err := t.telegram.GetTasks(int(update.Message.Chat.ID))
			if err != nil {
				fmt.Println(err)
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Произошла ошибка, повторите попытку")
				bot.Send(msg)
				continue
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "id| задачи")
			bot.Send(msg)
			for _, task := range tasks {
				text := strconv.Itoa(task.ID) + ".   " + task.Title
				if task.Done {
					text = text + " ✅"
				} else {
					text = text + " ❌"
				}

				msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
				bot.Send(msg)
			}

		case "/done":
			if len(cmdAndTitle) != 2 {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверная команда")
				bot.Send(msg)
				continue
			}
			title := cmdAndTitle[1]
			id, err := strconv.Atoi(title)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "ID должен быть числом")
				bot.Send(msg)
				continue
			}
			err = t.telegram.CompleteTask(id, int(update.Message.Chat.ID))
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный ID")
				bot.Send(msg)
				continue
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Задача выполнена")
			bot.Send(msg)
			continue

		case "/delete":
			if len(cmdAndTitle) != 2 {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверная команда")
				bot.Send(msg)
				continue
			}
			title := cmdAndTitle[1]
			id, err := strconv.Atoi(title)
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "ID должен быть числом")
				bot.Send(msg)
				continue
			}

			err = t.telegram.DeleteTask(id, int(update.Message.Chat.ID))
			if err != nil {
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверный ID")
				bot.Send(msg)
				continue
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Задача удалена")
			bot.Send(msg)

		default:
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Неверная команда")
			bot.Send(msg)
		}

	}
}
