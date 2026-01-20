package bot

import (
	"fmt"
	"log"
    "log/slog"
	"os"
	"os/signal"
	"slices"
	"math/rand"
    "time"

	"github.com/bwmarrin/discordgo"
    "github.com/JordenHuang/lobsterBot/internal/slash-commands/random"
	// "github.com/JordenHuang/lobsterBot/internal/markov"
)

var (
	s      *discordgo.Session
	config Configuration
)

var (
	commands = []*discordgo.ApplicationCommand{
		{
			Name:        "echo",
			Description: "Say something through a bot",
            DescriptionLocalizations: &map[discordgo.Locale]string{
                discordgo.ChineseTW: "回聲",
            },
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "message",
					Description: "Contents of the message",
					DescriptionLocalizations: map[discordgo.Locale]string{
						discordgo.ChineseTW: "訊息的內容",
					},
					Type:     discordgo.ApplicationCommandOptionString,
					Required: true,
				},
				{
					Name:        "author",
					Description: "Whether to prepend message's author",
					DescriptionLocalizations: map[discordgo.Locale]string{
						discordgo.ChineseTW: "是否在訊息前面加上使用者名字",
					},
					Type:     discordgo.ApplicationCommandOptionBoolean,
					Required: false,
				},
			},
		},
		{
			Name:        "random",
			Description: "Random functions",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "yes-or-no",
					Description: "Randomly picked Yes or No",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
				{
					Name:        "yes-or-no-gif",
					Description: "Random Yes/No gif",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
				{
					Name:        "dice",
					Description: "Dice roller",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
                {
                    Name: "cat",
                    Type: discordgo.ApplicationCommandOptionSubCommandGroup,
                    Description: "Random cats",
                    Options: []*discordgo.ApplicationCommandOption {
                        {
                            Name: "image",
                            Type: discordgo.ApplicationCommandOptionSubCommand,
                            Description: "Random cat image",
                        },
                        {
                            Name: "with-text",
                            Type: discordgo.ApplicationCommandOptionSubCommand,
                            Description: "Random cat with text",
                            Options: []*discordgo.ApplicationCommandOption{
                                {
                                    Name:        "text",
                                    Description: "Contents of the text",
                                    Type:     discordgo.ApplicationCommandOptionString,
                                    Required: true,
                                },
                            },
                        },
                    },
                },
				{
					Name:        "dog",
					Description: "Random dog image or gif",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
				{
					Name:        "duck",
					Description: "Random duck image or gif",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
				{
					Name:        "fox",
					Description: "Random fox image or gif",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
				{
					Name:        "animal",
					Description: "Random cat/dog/duck/fox image",
					Type:        discordgo.ApplicationCommandOptionSubCommand,
				},
			},
        },
	}

	commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
		"echo": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			// Access options in the order provided by the user.
			options := i.ApplicationCommandData().Options

			// Or convert the slice into a map
			optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(options))
			for _, opt := range options {
				optionMap[opt.Name] = opt
			}

            msg := optionMap["message"].StringValue()
			responses := map[discordgo.Locale]string{
				discordgo.ChineseTW: msg,
			}
			response := msg

			if v, ok := optionMap["author"]; ok && v.BoolValue() {
				author := func(i *discordgo.Interaction) *discordgo.User {
                    if i.Member != nil {
                        return i.Member.User
                    }
                    return i.User
                }(i.Interaction)
                // TODO: Tag user `@username`
				responses[discordgo.ChineseTW] = "**" + author.String() + "** 說： " + msg
				response = "**" + author.String() + "** says: " + msg
			}

			if r, ok := responses[i.Locale]; ok {
				response = r
			}

			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: response,
				},
			})
			if err != nil {
				panic(err)
			}
		},
		"random": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			options := i.ApplicationCommandData().Options
            var content string
            // var embeds []*discordgo.MessageEmbed

            slog.Info("Slash command:", "command-name", options[0].Name)

            switch options[0].Name {
            case "yes-or-no":
                content = "**" + random.RandomYesOrNo() + "**"
            case "yes-or-no-gif":
                reply, errStr := random.RandomYesOrNoGif()
                if errStr != "" {
                    content = errStr
                } else {
                    content = reply.URL
                }
            case "dice":
                content = "**" + random.RandomDice() + "**"
            case "cat":
                data := options[0]
                switch data.Options[0].Name {
                case "image":
                    content = random.RandomCat()
                case "with-text":
                    optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(data.Options[0].Options))
                    for _, opt := range data.Options[0].Options {
                        optionMap[opt.Name] = opt
                    }

                    text := optionMap["text"].StringValue()

                    content = random.RandomCatWithText(text)
                }
            case "dog":
                content = random.RandomDog()
            case "duck":
                content = random.RandomDuck()
            case "fox":
                content = random.RandomFox()
            case "animal":
                switch rand.Intn(4) {
                case 0:
                    content = random.RandomCat()
                    slog.Info("Random animal:", "animal", "cat")
                case 1:
                    content = random.RandomDog()
                    slog.Info("Random animal:", "animal", "dog")
                case 2:
                    content = random.RandomDuck()
                    slog.Info("Random animal:", "animal", "duck")
                case 3:
                    content = random.RandomFox()
                    slog.Info("Random animal:", "animal", "fox")
                }
            }

            s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
                Type: discordgo.InteractionResponseChannelMessageWithSource,
                Data: &discordgo.InteractionResponseData{
                    Content: content,
                    // Embeds: embeds,
                },
            })
        },
	}
)

func areCommandsExist() bool {
	existCommands, err := s.ApplicationCommands(config.AppId, "")
	if err != nil {
		log.Panicf("Error:", err)
	}

	log.Printf("len(existCommands): %v", len(existCommands))
	if len(existCommands) != len(commands) {
		return false
	}

	for _, v := range existCommands {
		if !slices.Contains(commands, v) {
            return false
		}
		// fmt.Printf("i: %v, v: %v\n", i, v)
	}
	return true
}

func addCommands() []*discordgo.ApplicationCommand {
	// Add slash commands
	log.Println("Adding commands...")
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))
	for i, v := range commands {
		cmd, err := s.ApplicationCommandCreate(s.State.User.ID, config.GuildId, v)
		if err != nil {
			log.Panicf("Cannot create '%v' command: %v", v.Name, err)
		}
		registeredCommands[i] = cmd
	}
	return registeredCommands
}

func removeAllExistCommands() {
	existCommands, err := s.ApplicationCommands(config.AppId, "")
	if err != nil {
		log.Panicf("Error:", err)
	}
	for _, v := range existCommands {
		err := s.ApplicationCommandDelete(s.State.User.ID, config.GuildId, v.ID)
		if err != nil {
			log.Panicf("Cannot delete '%v' command: %v", v.Name, err)
		}
	}
}

func Start() {
	fmt.Println("bot Start() enter")

	config.Load()
	fmt.Println("App id:", config.AppId)
	fmt.Println("Bot token:", config.BotToken)

    rand.Seed(time.Now().UnixNano())

	var err error

	s, err = discordgo.New("Bot " + config.BotToken)
	if err != nil {
		log.Fatalf("Invalid bot parameters: %v", err)
	}

	// Add command handler
	s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})

	// Loggin to discrod
	s.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as: %v#%v", s.State.User.Username, s.State.User.Discriminator)
	})
	err = s.Open()
	if err != nil {
		log.Fatalf("Cannot open the session: %v", err)
	}
	defer s.Close()

    initMarkovChatBot()
    defer closeMarkovChatBot()

    // Add handler
    s.AddHandler(messageCreate)
    s.AddHandler(markovChatBot)

	// Register commands
	var registeredCommands []*discordgo.ApplicationCommand
	var commandsExist bool
	if commandsExist = areCommandsExist(); !commandsExist {
		registeredCommands = addCommands()
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	fmt.Println("Press Ctrl+C to exit")
	<-stop

    // Clear slash commands
	if !commandsExist {
		log.Println("Removing commands...")
		for _, v := range registeredCommands {
			err := s.ApplicationCommandDelete(s.State.User.ID, config.GuildId, v.ID)
			if err != nil {
				log.Panicf("Cannot delete '%v' command: %v", v.Name, err)
			}
		}
	}

	log.Println("Gracefully shutting down.")
	fmt.Println("bot Start() exit")
}
