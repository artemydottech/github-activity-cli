package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Event struct {
	Id   string `json:"id"`
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload struct {
		Size   int    `json:"size"`
		Action string `json:"action"`
	} `json:"payload"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Please, enter your username with this pattern: github-activity <username>")
		os.Exit(1)
	}

	username := os.Args[1]

	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	resp, err := http.Get(url)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Request failed:", err)
		os.Exit(1)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Fprintf(os.Stderr, "Failed to fetch activity (status %d). Check the username.\n", resp.StatusCode)
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to read response body:", err)
		os.Exit(1)
	}

	var events []Event

	err = json.Unmarshal(body, &events)

	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to parse response:", err)
		os.Exit(1)
	}

	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			if event.Payload.Size > 0 {
				fmt.Printf("Pushed %d commits to %s\n", event.Payload.Size, event.Repo.Name)
			} else {
				fmt.Printf("Pushed to %s\n", event.Repo.Name)
			}
		case "WatchEvent":
			fmt.Printf("Starred %s\n", event.Repo.Name)
		case "IssuesEvent":
			fmt.Printf("Opened a new issue in %s\n", event.Repo.Name)
		default:
			fmt.Printf("Some event in %s\n", event.Repo.Name)
		}
	}
}
