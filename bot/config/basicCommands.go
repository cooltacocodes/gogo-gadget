package gadgetConfig

import (
	"fmt"

	gogoGadget "joe/gogo_gadget/bot/abilities"

	"github.com/bwmarrin/discordgo"
)

var BasicCommandsList = []*discordgo.ApplicationCommand{
	{
		Name: "say-crazy-style",
		// All commands and options must have a description
		// Commands/options without description will fail the registration
		// of the command.
		Description: `Recieve a message that says "Crazy Style"`,
	},
	{
		Name: "six-seven-me",
		// All commands and options must have a description
		// Commands/options without description will fail the registration
		// of the command.
		Description: `Get six-sevened`,
	},
	{
		Name:        "quick-gif",
		Description: "Search Giphy and post the first GIF found",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "query",
				Description: "What to search for on Giphy",
				Required:    true,
			},
		},
	},
	
}

var BasicCommandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"say-crazy-style": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "CRAZY STYLE!!!",
			},
		})
	},
	"six-seven-me": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: `https://c.tenor.com/AQvr5K7V9YIAAAAd/tenor.gif`,
			},
		})
	},
	"quick-gif": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		query := i.ApplicationCommandData().Options[0].StringValue()

		fmt.Println("Quick GIF search command invoked...")
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Searching for GIF then posting...",
			},
		})

		gifURL, err := gogoGadget.SearchFirstGif(GiphyAPIKey, query)

		if err != nil {
			msg := fmt.Sprintf("Couldn't find a GIF for %q: %v", query, err)
			s.ChannelMessageSend(i.ChannelID, msg)
			fmt.Print("failed:", err)
			return
		} else {
			s.ChannelMessageSend(i.ChannelID, gifURL)
			fmt.Print("success.")
			return
		}
	},
	//TODO: Write functionality for piping a youtube audio stream to a voice channel.
}
