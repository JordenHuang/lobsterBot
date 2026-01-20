package bot

import (
    "log"
    "log/slog"
    "strings"

	"github.com/JordenHuang/lobsterBot/internal/markov"
	"github.com/bwmarrin/discordgo"
)

const (
	N_GRAM    = 5
	SoftLimit = 5
	HardLimit = 55
    PREFIX    = "<bot ignore>"
)

var (
    bot *markov.Chatbot
)


func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore all messages created by the bot itself
	if m.Author.ID == s.State.User.ID {
		return
	}

	// If the message is "ping" reply with "Pong!"
	if m.Content == "ping" {
		s.ChannelMessageSend(m.ChannelID, "Pong!")
	}

	// If the message is "pong" reply with "Ping!"
	if m.Content == "pong" {
		s.ChannelMessageSend(m.ChannelID, "Ping!")
	}
}

func initMarkovChatBot() {
    var err error
	bot, err = markov.NewChatbot("./ChatBotDB", N_GRAM)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Markov Chat Bot loaded")
}

func closeMarkovChatBot() {
	bot.Close()
}

func markovChatBot(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore all messages created by the bot itself
	if m.Author.ID == s.State.User.ID {
		return
	}

    if strings.HasPrefix(m.Content, PREFIX) {
        return
    }

    // Train on input for immediate feedback loop
    bot.Train(m.Content)

    reply, err := bot.GenerateResponse(m.Content, SoftLimit, HardLimit)
    if err != nil {
        log.Println("\nError generating response:", err)
    }
    s.ChannelMessageSend(m.ChannelID, reply)
}
