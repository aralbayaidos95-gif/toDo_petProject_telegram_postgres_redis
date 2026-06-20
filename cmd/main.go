package main

import (
	"os"
	"to_do_pet/internal/service"
	"to_do_pet/internal/storage"
	"to_do_pet/internal/telegram"
)

func main() {

	store := storage.NewStorage(os.Getenv("CONN_POSTGRES"))

	srv := service.NewService(store)

	bot := telegram.NewTelegram(srv)

	bot.Run()

	// res := strings.SplitAfterN("/add milk soup task", " ", 2)
	// fmt.Println(res[0])
	// fmt.Println(len(res))

}
