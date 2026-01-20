package bot

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type Configuration struct {
    AppId string
    BotToken string
    GuildId string
}

func (config *Configuration) Load() {
    // Load environment variables
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file at project root")
    }

    config.AppId = os.Getenv("APP_ID")
    config.BotToken = os.Getenv("BOT_TOKEN")
    config.GuildId = ""
}
