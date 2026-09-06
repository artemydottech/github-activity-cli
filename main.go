package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

var (
	errUserNotFound = errors.New("user not found")
	errRateLimited  = errors.New("github rate limit reached")
	errBadStatus    = errors.New("unexpected status code")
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

	events, err := fetchEvents(username)

	if err != nil {
		switch {
		case errors.Is(err, errUserNotFound):
			fmt.Fprintf(os.Stderr, "User %q not found. Check the username.\n", username)
		case errors.Is(err, errRateLimited):
			fmt.Fprintln(os.Stderr, "GitHub is rate limiting unauthenticated requests. Try again later.")
		default:
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	printEvents(events)
}

// Overridden in tests to point at a local server.
var apiRoot = "https://api.github.com"

var issueActions = map[string]string{
	"opened":     "Opened",
	"closed":     "Closed",
	"reopened":   "Reopened",
	"assigned":   "Assigned",
	"labeled":    "Labeled",
	"edited":     "Edited",
	"milestoned": "Milestoned",
}

func issueAction(action string) string {
	if verb, ok := issueActions[action]; ok {
		return verb
	}
	return "Touched"
}

func printEvents(events []Event) {
	writeEvents(os.Stdout, events)
}

func writeEvents(out io.Writer, events []Event) {
	if len(events) == 0 {
		fmt.Fprintln(out, "No public activity")
		return
	}

	for _, event := range events {
		fmt.Fprintln(out, describe(event))
	}
}

func describe(event Event) string {
	switch event.Type {
	case "PushEvent":
		if event.Payload.Size > 0 {
			return fmt.Sprintf("Pushed %d commits to %s", event.Payload.Size, event.Repo.Name)
		}
		return fmt.Sprintf("Pushed to %s", event.Repo.Name)
	case "WatchEvent":
		return fmt.Sprintf("Starred %s", event.Repo.Name)
	case "IssuesEvent":
		return fmt.Sprintf("%s an issue in %s", issueAction(event.Payload.Action), event.Repo.Name)
	default:
		return fmt.Sprintf("Some event in %s", event.Repo.Name)
	}
}

func fetchEvents(username string) ([]Event, error) {
	url := fmt.Sprintf("%s/users/%s/events", apiRoot, username)

	request, err := http.NewRequest(http.MethodGet, url, nil)

	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	// GitHub answers 403 to callers without a User-Agent.
	request.Header.Set("User-Agent", "github-activity-cli")
	request.Header.Set("Accept", "application/vnd.github+json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(request)

	if err != nil {
		return nil, fmt.Errorf("requesting github api: %w", err)
	}

	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("checking user %s: %w", username, errUserNotFound)
	case resp.StatusCode == http.StatusForbidden, resp.StatusCode == http.StatusTooManyRequests:
		return nil, fmt.Errorf("%w: try again later", errRateLimited)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("%w: %d", errBadStatus, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	var events []Event

	err = json.Unmarshal(body, &events)

	if err != nil {
		return nil, fmt.Errorf("decoding events: %w", err)
	}

	return events, nil
}
