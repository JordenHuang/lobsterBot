package random

import (
	"math/rand"
)

func RandomDice() string {
	var reply string
	switch rand.Intn(6) {
	case 0:
		reply = "⚀"
	case 1:
		reply = "⚁"
	case 2:
		reply = "⚂"
	case 3:
		reply = "⚃"
	case 4:
		reply = "⚄"
	case 5:
		reply = "⚅"
	}
	return reply
}

