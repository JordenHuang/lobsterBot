package random

import (
	"log/slog"
)

const (
	RANDOM_DUCK_BASE_URL = "https://random-d.uk/api"
	RANDOM_API_PATH      = "/random"
    NO_DUCK_MSG          = "The duck is not here"
)

type randomDuckApiReply struct {
	URL string `json:"url"`
}

func RandomDuck() string {
    url := RANDOM_DUCK_BASE_URL + RANDOM_API_PATH
    reply, err := FetchAPI[randomDuckApiReply](url)
	if err != nil {
		slog.Warn("failed to get duck", "error", err)
		return NO_DUCK_MSG
	}
	
	return reply.URL
}
