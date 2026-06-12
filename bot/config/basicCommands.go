package gadgetConfig

import (
	"fmt"
	gogoGadget "joe/gogo_gadget/bot/abilities"

	"github.com/bwmarrin/discordgo"
)

var BasicCommandsList = []*discordgo.ApplicationCommand{
	// All commands and options must have a description and a name
	// Commands/options without description will fail the registration
	// of the command.
	{
		Name:        "say-crazy-style",
		Description: `Recieve a message that says "Crazy Style"`,
	},
	{
		Name:        "six-seven-me",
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
	{
		Name:        "test-audio-playback",
		Description: "Join your voice channel and play my favorite song",
	},
	{
		Name:        "play-youtube",
		Description: "Join your voice channel and play audio from a YouTube URL",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "url",
				Description: "YouTube video or playlist URL",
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
	"test-audio-playback": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		userID := i.Member.User.ID
		if userID == "" && i.User != nil {
			userID = i.User.ID // in the case of DM
		}

		voiceChannelID, err := gogoGadget.GetUserVoiceChannelID(s, i.GuildID, userID)

		if err != nil {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Join a voice channel first, then try again!",
				},
			})
			return
		}

		err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: `Playing song in your voice channel!`,
			},
		})

		go func() {
			if err := gogoGadget.PlayTestAudio(s, i.GuildID, voiceChannelID); err != nil {
				// failure with function
				msg := fmt.Sprintf("Failed to play test audio: %v", err)
				s.ChannelMessageSend(i.ChannelID, msg)
			} else {
				// success
				fmt.Println("Audio playback in voice channel completed!")
			}
		}()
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
	"play-youtube": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		fmt.Println("Attempting to play YouTube audio in user's voice channel...")
		urlQuery := i.ApplicationCommandData().Options[0].StringValue() // query

		userID := i.Member.User.ID
		if userID == "" && i.User != nil {
			userID = i.User.ID // in the case of DM
		}

		voiceChannelID, err := gogoGadget.GetUserVoiceChannelID(s, i.GuildID, userID)

		if err != nil {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Join a voice channel first, then try again!",
				},
			})
			return
		}

		err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Joining your voice channel and playing your query!",
			},
		})
		if err != nil {
			fmt.Println("Error while attempting to play youtube audio while in channel:", err)
		}

		go func() {
			if err := gogoGadget.PlayYouTubeAudio(s, i.GuildID, voiceChannelID, urlQuery); err != nil {
				// failure with function
				msg := fmt.Sprintf("Failed to play YouTube audio: %v", err)
				s.ChannelMessageSend(i.ChannelID, msg)
			} else {
				// success
				fmt.Println("Audio playback in voice channel completed!")
			}
		}()
	},
}
