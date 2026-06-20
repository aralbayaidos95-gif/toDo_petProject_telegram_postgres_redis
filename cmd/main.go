package main

import (
	"os"
	"to_do_pet/internal/service"
	"to_do_pet/internal/storage"
	"to_do_pet/internal/telegram"
)

func main() {

	pos := storage.NewStorage(os.Getenv("CONN_POSTGRES"))
	red := storage.NewRedis(os.Getenv("CONN_STR_RDB"))

	srv := service.NewService(pos, red)

	bot := telegram.NewTelegram(srv)

	bot.Run()

	// res := strings.SplitAfterN("/add milk soup task", " ", 2)
	// fmt.Println(res[0])
	// fmt.Println(len(res))

}
