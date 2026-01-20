package random

import (
	"log/slog"
)

const (
	RANDOM_FOX_API = "https://randomfox.ca/floof/"
    NO_FOX_MSG     = "The fox is hiding"
)

type randomFoxApiReply struct {
	URL string `json:"image"`
}

func RandomFox() string {
    url := RANDOM_FOX_API
    reply, err := FetchAPI[randomFoxApiReply](url)
	if err != nil {
		slog.Warn("failed to get fox", "error", err)
		return NO_FOX_MSG
	}
	
	return reply.URL
}
