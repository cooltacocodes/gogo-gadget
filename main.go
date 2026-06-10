package main

import (
	bot "joe/gogo_gadget/bot"
	gadgetConfig "joe/gogo_gadget/bot/config"
	"log"
)

func main() {
	log.Println("Starting bot...")
	bot.BotToken = gadgetConfig.BotToken
	bot.Run() // call the run function of bot/bot.go
}
