package random

import (
	"log/slog"
)

const (
	RANDOM_DOG_API = "https://dog.ceo/api/breeds/image/random"
    NO_DOG_MSG     = "The dog is not here"
)

type randomDogApiReply struct {
	URL string `json:"message"`
}

func RandomDog() string {
    url := RANDOM_DOG_API
    reply, err := FetchAPI[randomDogApiReply](url)
	if err != nil {
		slog.Warn("failed to get dog", "error", err)
		return NO_DOG_MSG
	}
	
	return reply.URL
}
