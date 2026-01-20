package markov

import (
	"fmt"
	"strings"
)

func FormatOutput(tokens []string) string {
	var result strings.Builder
	for i, token := range tokens {
		// Skip markers
		if token == IM_START {
			continue
		} else if token == IM_END {
			result.WriteString(" ")
			continue
		}

		result.WriteString(token)

		// Check if we need a space after this token
		if i+1 < len(tokens) {
			nextToken := tokens[i+1]
			// fmt.Printf("\ntoken is [%s] en: %t", token, isEnglish(token))
			// fmt.Printf("\nnext token [%s] is en: %t", nextToken, isEnglish(nextToken))
			// fmt.Print("\n")
			if isEnglish(token) && isEnglish(nextToken) {
				result.WriteString(" ")
            }
		}
	}
	return strings.TrimSpace(result.String())
}

func PrintTokens(tokens []string) {
	for _, v := range tokens {
		fmt.Printf("%v|", v)
	}
	fmt.Println()
}
