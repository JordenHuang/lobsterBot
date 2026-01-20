package random

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// One client to rule them all (with a safe timeout)
var sharedClient = &http.Client{Timeout: 10 * time.Second}

// FetchAPI is our generic "Worker"
// T represents the response struct (like cataasApiReply)
func FetchAPI[T any](url string) (T, error) {
	var result T

	res, err := sharedClient.Get(url)
	if err != nil {
		return result, fmt.Errorf("GET request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("API returned status: %s", res.Status)
	}

	// Decode directly into the generic result
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("JSON decode failed: %w", err)
	}

	return result, nil
}
