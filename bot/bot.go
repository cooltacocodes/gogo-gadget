package gogoGadget

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	gogoGadget "joe/gogo_gadget/bot/abilities"
	gadgetConfig "joe/gogo_gadget/bot/config"

	"github.com/bwmarrin/discordgo"
)

var BotToken string

// the start
func Run() {
	daBot, err := discordgo.New("Bot " + BotToken)
	checkNilErr(err)

	var initFuncWaitGroup sync.WaitGroup
	initFuncWaitGroup.Add(2)

	daBot.AddHandler(newMessage)

	daBot.Open()
	log.Println("Bot active")
	log.Println("App ID: " + daBot.State.User.ID)
	defer daBot.Close()

	log.Println("Preloading dependencies...")
	preloadDependencies()

	// Run preloading commands using goroutines before "chilling"
	log.Println("Adding commands...")
	go initCommandsList(daBot, &initFuncWaitGroup)
	go addCommandHandlers(daBot, &initFuncWaitGroup)
	log.Print("complete!")

	// Now the bot can safely idle and await for responses
	fmt.Println("Bot running....")

	// Awaiting for a termination signal
	sigChannel := make(chan os.Signal, 1)
	signal.Notify(sigChannel, os.Interrupt, syscall.SIGTERM)
	sig := <-sigChannel
	cleanup(sig)
}

/*
Init Commands
*/
func initCommandsList(discordBot *discordgo.Session, wg *sync.WaitGroup) {
	defer wg.Done()

	registeredCommands := make([]*discordgo.ApplicationCommand, len(gadgetConfig.BasicCommandsList))

	for i, v := range gadgetConfig.BasicCommandsList {
		cmd, err := discordBot.ApplicationCommandCreate(discordBot.State.User.ID, "", v)
		if err != nil {
			log.Panicf("Cannot create '%v' command: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}
}

func addCommandHandlers(discordBot *discordgo.Session, wg *sync.WaitGroup) {
	defer wg.Done()

	discordBot.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := gadgetConfig.BasicCommandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i) //? TODO i have little idea how this works (understand the logic)
			// https://github.com/bwmarrin/discordgo/blob/f43dd94faaacd5b163e9e783f14b5bd8be639fc9/examples/slash_commands/main.go#L548
		}
	})
}

func preloadDependencies() {
	gogoGadget.PreinstallYTDLP()
}

func cleanup(sig os.Signal) {
	fmt.Printf("Bot service terminated with signal: %v", sig)
}

/*
Interactive Functions
*/
func newMessage(discord *discordgo.Session, message *discordgo.MessageCreate) {
	if message.Author.ID == discord.State.User.ID {
		return
	}

	switch {
	case strings.Contains(message.Content, "!help"):
		discord.ChannelMessageSend(message.ChannelID, "Hello World!")
	case strings.Contains(message.Content, "!bye"):
		discord.ChannelMessageSend(message.ChannelID, "Good bye")

	}
}

/*
Error Functions
*/
func checkNilErr(e error) {
	if e != nil {
		log.Fatal("Error when starting - " + e.Error())
	}
}

func IntMin(a int, b int) int {
	if a < b {
		return a
	} else {
		return b
	}
}

/*

 */
