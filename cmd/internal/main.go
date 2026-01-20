package main

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"lobsterBot/markov" // Import local package
)

const (
	N_GRAM      = 5
	SoftLimit   = 5
	HardLimit   = 55
	exitSymbol  = "<exit>"
	debugSymbol = "<debug>"
)

func main() {
	// Open Bot
	bot, err := markov.NewChatbot("./db", N_GRAM)
	if err != nil {
		log.Fatal(err)
	}
	defer bot.Close()

	fmt.Printf("Markov Bot loaded. Type %s to exit.\n", exitSymbol)

	reader := bufio.NewReader(os.Stdin)
	rand.Seed(time.Now().UnixNano())

	for {
		fmt.Printf("> ")
		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}
		input = strings.TrimSpace(input)

		if input == exitSymbol {
			fmt.Println("Bye~")
			break
		} else if input == "" {
			continue
		} else if strings.HasPrefix(input, debugSymbol) {
			// Debug mode: print probabilities for the phrase after <debug>
			debugText := strings.TrimSpace(strings.TrimPrefix(input, debugSymbol))
			probs, err := bot.DebugContext(debugText)
			if err != nil {
				fmt.Println("Debug Error/Empty:", err)
			} else {
				fmt.Printf("Probabilities for [%s]: %v\n", debugText, probs)
			}
			continue
		}

		// Train on input for immediate feedback loop
		bot.Train(input)

		reply, err := bot.GenerateResponse(input, SoftLimit, HardLimit)
		if err != nil {
			fmt.Println("\nError generating response:", err)
			continue
		}
		fmt.Println(reply)
	}
}
