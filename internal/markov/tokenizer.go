package markov

import (
	"unicode"
)

const (
	IM_START = "__IM_START__"
	IM_END   = "__IM_END__"
)

// Tokenize processes text into tokens, including sentence start/end markers.
func Tokenize(text string) []string {
	rawTokens := rawTokenize(text)

	// Insert markers based on punctuation
	var tokens []string
	tokens = append(tokens, IM_START)

	for i, t := range rawTokens {
		if t == "\n" {
			if len(tokens) > 0 && tokens[len(tokens)-1] != IM_END && tokens[len(tokens)-1] != IM_START {
				tokens = append(tokens, IM_END)
				if i+1 < len(rawTokens) {
					tokens = append(tokens, IM_START)
				}
			}
			continue
		}
		tokens = append(tokens, t)

		// Check for sentence terminators
		if (t == "." || t == "?" || t == "!" || t == "~") ||
			(t == "。" || t == "？" || t == "！" || t == "～") {
			tokens = append(tokens, IM_END)
			// If there are more tokens following, start a new sentence
			if i+1 < len(rawTokens) {
				tokens = append(tokens, IM_START)
			}
		}
	}
	// Ensure the entire sequence ends with IM_END
	if len(tokens) > 0 && tokens[len(tokens)-1] != IM_END {
		tokens = append(tokens, IM_END)
	}

	return tokens
}

// rawTokenize splits text into basic word/character tokens without adding markers.
func rawTokenize(text string) []string {
	var tokens []string
	var currentWord string
	runes := []rune(text)

	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if unicode.Is(unicode.Han, r) {
			if currentWord != "" {
				tokens = append(tokens, currentWord)
				currentWord = ""
			}
			tokens = append(tokens, string(r))
		} else if r == '-' || r == '\'' {
			isInsideWord := currentWord != ""
			hasNextAlphanum := false
			if i+1 < len(runes) {
				nextR := runes[i+1]
				hasNextAlphanum = unicode.IsLetter(nextR) || unicode.IsDigit(nextR)
			}

			if isInsideWord && hasNextAlphanum {
				currentWord += string(r)
			} else {
				if currentWord != "" {
					tokens = append(tokens, currentWord)
					currentWord = ""
				}
				tokens = append(tokens, string(r))
			}
		} else if unicode.IsSpace(r) {
			if currentWord != "" {
				tokens = append(tokens, currentWord)
				currentWord = ""
			}
			if r == '\n' || r == '\r' {
				if r == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
					i++
				}
				tokens = append(tokens, "\n")
			}
		} else if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			if currentWord != "" {
				tokens = append(tokens, currentWord)
				currentWord = ""
			}
			tokens = append(tokens, string(r))
		} else {
			currentWord += string(r)
		}
	}

	if currentWord != "" {
		tokens = append(tokens, currentWord)
	}

	return tokens
}

func isEnglish(s string) bool {
	if len(s) == 0 {
		return false
	}
	r := []rune(s)[0]
	return unicode.Is(unicode.Latin, r) || unicode.IsDigit(r)
}
