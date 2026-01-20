package random

import (
	"encoding/json"
	"log/slog"
    _ "log"
	"math/rand"
	"net/http"
)

const (
	YES_NO_WTF_API             string = "https://yesno.wtf/api"
	YES_NO_WTF_API_UNAVAILABLE string = "Oops, something went wrong when getting Yes/No gif"
)

type yesNoWtfApiReply struct {
	Answer string `json:"answer"`
	URL  string `json:"image"`
}

func RandomYesOrNo() string {
	if rand.Intn(2) == 1 {
		return "Yes"
	}
	return "No"
}

func RandomYesOrNoGif() (yesNoWtfApiReply, string) {
	res, err := http.Get(YES_NO_WTF_API)
	defer res.Body.Close()
	if err != nil {
		slog.Warn("failed to get from " + YES_NO_WTF_API,
			"error", err,
		)
		return yesNoWtfApiReply{}, YES_NO_WTF_API_UNAVAILABLE
	}

	var yesNoWtfApiReplyObj yesNoWtfApiReply

	err = json.NewDecoder(res.Body).Decode(&yesNoWtfApiReplyObj)
	if err != nil {
		slog.Warn("failed to decode response from yesno.wtf API",
			"error", err,
		)
		return yesNoWtfApiReply{}, "ERR: decoding data failed"
	}

	return yesNoWtfApiReplyObj, ""
}
