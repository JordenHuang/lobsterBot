package markov

import (
	"bufio"
	"errors"
	"github.com/dgraph-io/badger/v4"
	"log"
	"math/rand"
	"os"
	"strings"
)

type Chatbot struct {
	Storage *Storage
	MaxN    int
}

func NewChatbot(dbPath string, maxN int) (*Chatbot, error) {
	storage, err := NewStorage(dbPath)
	if err != nil {
		return nil, err
	}
	return &Chatbot{
		Storage: storage,
		MaxN:    maxN,
	}, nil
}

func (bot *Chatbot) Close() error {
	return bot.Storage.Close()
}

// Train updates the database with N-gram observations
func (bot *Chatbot) Train(text string) {
	// Tokenize now handles marker insertion (IM_START, IM_END)
	tokens := Tokenize(text)

	// Iterate through tokens starting from the second one (index 1)
	for i := 1; i < len(tokens); i++ {
		target := tokens[i]
		// For each target, look back at contexts of size 0 up to maxN-1
		for n := 0; n < bot.MaxN; n++ {
			start := i - n
			if start < 0 {
				break
			}
			context := tokens[start:i]

			err := bot.Storage.AddObservation(context, target)
			if err != nil {
				log.Println("Error updating DB:", err)
			}
		}
	}
}

func (bot *Chatbot) TrainFromFile(filename string) error {
	fi, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer fi.Close()

	scanner := bufio.NewScanner(fi)
	for scanner.Scan() {
		line := scanner.Text()
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}
		bot.Train(line)
	}
	return scanner.Err()
}

// GenerateResponse generates a reply based on the prompt.
// It uses an N-gram Markov chain with "back-off" logic to handle unknown contexts.
// The response length is controlled by softLimit (increasing probability of ending)
// and hardLimit (forced truncation).
func (bot *Chatbot) GenerateResponse(prompt string, softLimit, hardLimit int) (string, error) {
	// startTokens := getStartTokens(prompt)
    startTokens := []string{}
	output := append([]string{IM_START}, startTokens...)

	// Initial context window
	tokens := append([]string{IM_START}, startTokens...)
	tokens = bot.trimContext(tokens)

	var err error

	// Main generation loop
	for len(output) < hardLimit {
		var nextOptions map[string]int

		// 1. Fetch Options (with possible back-off)
		// We only fetch if context changed significantly or we need a fresh look
		nextOptions, tokens, err = bot.getNextOptionsWithBackoff(tokens)
		if err != nil {
			// If back-off fails completely (e.g. empty context and still no match), we abort.
			if len(nextOptions) == 0 {
				return FormatOutput(output), err
			}
		}

		// 2. Apply Soft Limit
		// If we exceed the soft limit, artificially boost the chance of ending the sentence.
		if len(output) > softLimit {
			bot.applySoftLimit(nextOptions, len(output), softLimit)
		}

		// 3. Select Next Token
		// We use weighted random selection based on the counts in nextOptions.
		selectedToken, found := bot.selectNextToken(nextOptions, output)
		if !found {
			// If no valid token could be selected (e.g. only option was IM_END but we can't end yet),
			// force an end if possible to avoid getting stuck, or break.
			if _, ok := nextOptions[IM_END]; ok {
				selectedToken = IM_END
			} else {
				break
			}
		}

		// 4. Append to Output
		output = append(output, selectedToken)
		tokens = append(tokens, selectedToken)

		// 5. Handle Sentence Boundaries
		// If we picked IM_END, we immediately start a new sentence with IM_START
		// to maintain flow and prevent empty transitions.
		if selectedToken == IM_END {
			output = append(output, IM_START)
			tokens = append(tokens, IM_START)
            // Stop here if 
            if len(output) > softLimit {
                break
            }
		}

		// 6. Maintain Context Window
		// Ensure our look-back buffer doesn't exceed MaxN
		if len(tokens) >= bot.MaxN {
			tokens = bot.trimContext(tokens)
		}
	}

	// Ensure the final output ends gracefully
	if len(output) > 0 && output[len(output)-1] != IM_END {
		output = append(output, IM_END)
	}

	return FormatOutput(output), nil
}

// trimContext ensures the context slice size is within MaxN.
func (bot *Chatbot) trimContext(tokens []string) []string {
	if len(tokens) >= bot.MaxN {
		return tokens[len(tokens)-(bot.MaxN-1):]
	}
	return tokens
}

// getNextOptionsWithBackoff attempts to find the next possible tokens.
// If the current context yields no results, it "backs off" by shortening the context
// until a match is found or the context is empty.
func (bot *Chatbot) getNextOptionsWithBackoff(tokens []string) (map[string]int, []string, error) {
	var nextOptions map[string]int
	var err error

	// Try current context first
	nextOptions, err = bot.Storage.GetNextOptions(tokens)
	if err == nil && len(nextOptions) > 0 {
		return nextOptions, tokens, nil
	}

	// Back-off loop
	for len(nextOptions) == 0 {
		if len(tokens) > 0 {
			tokens = tokens[1:] // Drop the oldest token
			nextOptions, err = bot.Storage.GetNextOptions(tokens)
			// Ignore KeyNotFound during back-off, keep trying
			if err != nil && err != badger.ErrKeyNotFound {
				return nil, tokens, err
			}
		} else {
			// Total dead end: even empty context (unigrams) returned nothing
			return nil, tokens, errors.New("total dead end")
		}
	}
	return nextOptions, tokens, nil
}

// applySoftLimit modifies nextOptions in-place to increase the probability of IM_END
// as the output length grows beyond the soft limit.
func (bot *Chatbot) applySoftLimit(nextOptions map[string]int, currentLen, softLimit int) {
	if val, ok := nextOptions[IM_END]; ok {
		multiplier := 1 + (currentLen - softLimit)
		nextOptions[IM_END] = val * multiplier
	}
}

// selectNextToken performs a weighted random selection from the options.
// It respects constraints like not ending immediately if the previous token was already an end.
func (bot *Chatbot) selectNextToken(options map[string]int, currentOutput []string) (string, bool) {
	sum := 0
	canEnd := true
	if len(currentOutput) > 0 {
		// Avoid double IM_END or immediate end if illogical (though here we mainly check repetition)
		canEnd = currentOutput[len(currentOutput)-1] != IM_END
	}

	// First pass: Calculate sum of valid options
	for k, v := range options {
		if !canEnd && k == IM_END {
			continue
		}
		sum += v
	}

	if sum == 0 {
		return "", false
	}

	randNum := rand.Intn(sum)
	acc := 0
	for k, v := range options {
		if !canEnd && k == IM_END {
			continue
		}
		acc += v
		if acc > randNum {
			return k, true
		}
	}
	return "", false
}

// DebugContext prints the next token probabilities for a given text phrase.
func (bot *Chatbot) DebugContext(text string) (map[string]int, error) {
	// We use rawTokenize here because we probably just want to inspect exact phrase
	// without forcing IM_START/IM_END injection which might skew the lookup
	// if the user just wants to check "hello world".
	tokens := rawTokenize(text)
	if len(tokens) >= bot.MaxN {
		tokens = tokens[len(tokens)-(bot.MaxN-1):]
	}
	return bot.Storage.GetNextOptions(tokens)
}

// func getStartTokens(prompt string) []string {
// 	// Use rawTokenize to check the input words directly
// 	tokens := rawTokenize(prompt)
// 	if len(tokens) == 0 {
// 		return []string{}
// 	}
//
// 	first := strings.ToLower(tokens[0])
//
// 	if len(tokens) >= 2 {
// 		second := strings.ToLower(tokens[1])
// 		if first == "are" && second == "you" {
// 			if rand.Intn(2) == 0 {
// 				return []string{"I'm"}
// 			}
// 			return []string{"I", "am"}
// 		}
// 		if first == "do" && second == "you" {
// 			if rand.Intn(2) == 0 {
// 				return []string{"Yes"}
// 			}
// 			return []string{"No"}
// 		}
// 	}
//
// 	if tokens[0] == "我" {
// 		res := []string{"你"}
// 		if len(tokens) > 1 {
// 			res = append(res, tokens[1])
// 		}
// 		if len(tokens) > 2 {
// 			res = append(res, tokens[2])
// 		}
// 		return res
// 	}
// 	if tokens[0] == "你" {
// 		res := []string{"我"}
// 		if len(tokens) > 1 {
// 			res = append(res, tokens[1])
// 		}
// 		if len(tokens) > 2 {
// 			res = append(res, tokens[2])
// 		}
// 		return res
// 	}
//
// 	return []string{}
// }

// func getRandomDefaultStart() []string {
//     options := [][]string{
//         {"爲什麼", "你"},
//         {"爲什麼", "要"},
//         {"爲什麼", "不"},
//         {"又"},
//         {"又是"},
//         {"真的"},
//         {"對"},
//     }
//     return options[rand.Intn(len(options))]
// }
