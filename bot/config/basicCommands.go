package gadgetConfig

import (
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
}

var BasicCommandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"say-crazy-style": func(s *discordgo.Session, i *discordgo.InteractionCreate){
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "CRAZY STYLE!!!",
			},
		})
	},
	"six-seven-me": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: `https://media1.tenor.com/m/AQvr5K7V9YIAAAAd/cat-67.gif`,
			},
		})
	},
}
