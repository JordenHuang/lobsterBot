package random

import (
	"fmt"
	"log/slog"
)

const (
	CATAAS_BASE_URL = "https://cataas.com"
	CATAAS_API_PATH = "/cat"
    NO_CAT_MSG      = "Oops, no cat today"
)


type cataasApiReply struct {
	URL string `json:"url"`
}

func RandomCat() string {
	url := fmt.Sprintf("%s%s?json=true", CATAAS_BASE_URL, CATAAS_API_PATH)
    reply, err := FetchAPI[cataasApiReply](url)
	if err != nil {
		slog.Warn("failed to get cat", "error", err)
		return NO_CAT_MSG
	}
	return reply.URL
}

func RandomCatWithText(text string) string {
	url := fmt.Sprintf("%s%s/says/%s?json=true", CATAAS_BASE_URL, CATAAS_API_PATH, text)
    reply, err := FetchAPI[cataasApiReply](url)
	if err != nil {
		slog.Warn("failed to get cat", "error", err)
		return NO_CAT_MSG
	}
	return reply.URL
}
