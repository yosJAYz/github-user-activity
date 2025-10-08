package github

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type GitHubEvent struct {
	Type      string
	Repo      Repo
	Payload   interface{}
	CreatedAt string
}

type Repo struct {
	Name string
}

func GetEvents(username string) ([]GitHubEvent, error) {
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)
	print(url)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github API error: status code %d", resp.StatusCode)
	}

	var events []GitHubEvent
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return nil, fmt.Errorf("json decoding failed: %w", err)
	}
	return events, nil
}
