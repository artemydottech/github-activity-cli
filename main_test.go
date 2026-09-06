package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, status int, body string) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Errorf("request went out without a User-Agent")
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))

	previous := apiRoot
	apiRoot = server.URL
	t.Cleanup(func() {
		apiRoot = previous
		server.Close()
	})
}

func event(kind, repo string, tweak func(*Event)) Event {
	result := Event{Type: kind}
	result.Repo.Name = repo
	if tweak != nil {
		tweak(&result)
	}
	return result
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		name  string
		event Event
		want  string
	}{
		{
			name:  "push with a commit count",
			event: event("PushEvent", "octo/repo", func(e *Event) { e.Payload.Size = 3 }),
			want:  "Pushed 3 commits to octo/repo",
		},
		{
			name:  "push without a count",
			event: event("PushEvent", "octo/repo", nil),
			want:  "Pushed to octo/repo",
		},
		{
			name:  "star",
			event: event("WatchEvent", "octo/repo", nil),
			want:  "Starred octo/repo",
		},
		{
			name:  "issue opened",
			event: event("IssuesEvent", "octo/repo", func(e *Event) { e.Payload.Action = "opened" }),
			want:  "Opened an issue in octo/repo",
		},
		{
			name:  "issue closed",
			event: event("IssuesEvent", "octo/repo", func(e *Event) { e.Payload.Action = "closed" }),
			want:  "Closed an issue in octo/repo",
		},
		{
			name:  "issue action we do not know",
			event: event("IssuesEvent", "octo/repo", func(e *Event) { e.Payload.Action = "pinned" }),
			want:  "Touched an issue in octo/repo",
		},
		{
			name:  "anything else",
			event: event("ForkEvent", "octo/repo", nil),
			want:  "Some event in octo/repo",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := describe(testCase.event); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWriteEvents(t *testing.T) {
	var out bytes.Buffer
	writeEvents(&out, []Event{
		event("PushEvent", "octo/one", func(e *Event) { e.Payload.Size = 2 }),
		event("IssuesEvent", "octo/two", func(e *Event) { e.Payload.Action = "closed" }),
	})

	want := "Pushed 2 commits to octo/one\nClosed an issue in octo/two\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestWriteEventsOnAnEmptyFeed(t *testing.T) {
	var out bytes.Buffer
	writeEvents(&out, nil)

	if out.String() != "No public activity\n" {
		t.Errorf("got %q", out.String())
	}
}

func TestFetchEventsDecodesTheFeed(t *testing.T) {
	serve(t, http.StatusOK, `[{"type":"WatchEvent","repo":{"name":"octo/repo"}}]`)

	events, err := fetchEvents("octo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 || events[0].Repo.Name != "octo/repo" {
		t.Fatalf("got %+v", events)
	}
}

func TestFetchEventsMapsStatusCodes(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, errUserNotFound},
		{http.StatusForbidden, errRateLimited},
		{http.StatusTooManyRequests, errRateLimited},
		{http.StatusInternalServerError, errBadStatus},
	}

	for _, testCase := range cases {
		serve(t, testCase.status, "")

		_, err := fetchEvents("octo")
		if !errors.Is(err, testCase.want) {
			t.Errorf("status %d: got %v, want %v", testCase.status, err, testCase.want)
		}
	}
}

func TestFetchEventsRejectsBrokenJSON(t *testing.T) {
	serve(t, http.StatusOK, `{"not":"an array"}`)

	_, err := fetchEvents("octo")
	if err == nil || !strings.Contains(err.Error(), "decoding events") {
		t.Fatalf("got %v, want a decode error", err)
	}
}
