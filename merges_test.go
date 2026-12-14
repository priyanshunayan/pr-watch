package main

import (
	"context"
	"errors"
	"testing"
)

func TestMergeBetweenPolls(t *testing.T) {
	const url = "https://github.com/example/project/pull/42"
	for _, tc := range []struct {
		state               string
		draft, retry, alert bool
	}{
		{"MERGED", false, false, true},
		{"CLOSED", false, false, false},
		{"OPEN", true, false, false},
		{"OPEN", false, true, false},
		{"unavailable", false, true, false},
	} {
		t.Run(tc.state, func(t *testing.T) {
			prev := map[string]snapshot{url: {QA: "PENDING"}}
			next := map[string]snapshot{}
			view := func(_ context.Context, u string) (disposition, error) {
				if u != url {
					t.Fatal(u)
				}
				if tc.state == "unavailable" {
					return disposition{}, errors.New("offline")
				}
				return disposition{State: tc.state, IsDraft: tc.draft, BaseRefName: "main", Title: "Fix"}, nil
			}
			calls := 0
			send := func(title, msg, body string) error {
				calls++
				if title != "example/project#42" || msg != "Merged into main" || body != "Fix" {
					t.Fatal(title, msg, body)
				}
				return nil
			}
			reconcile(prev, next, view, send)
			if _, ok := next[url]; ok != tc.retry {
				t.Fatal(next)
			}
			if tc.alert {
				reconcile(next, map[string]snapshot{}, view, send)
			}
			if (tc.alert && calls != 1) || (!tc.alert && calls != 0) {
				t.Fatal(calls)
			}
		})
	}
}

func TestRetryFailedMergeNotification(t *testing.T) {
	const url = "https://github.com/example/project/pull/42"
	tracked := map[string]snapshot{url: {SHA: "abc"}}
	view := func(context.Context, string) (disposition, error) {
		return disposition{State: "MERGED", BaseRefName: "main"}, nil
	}
	attempts := 0
	send := func(string, string, string) error {
		attempts++
		if attempts == 1 {
			return errors.New("permission denied")
		}
		return nil
	}
	for _, want := range []int{1, 2, 2} {
		next := map[string]snapshot{}
		reconcile(tracked, next, view, send)
		if attempts != want {
			t.Fatalf("got %d attempts, want %d", attempts, want)
		}
		tracked = next
	}
}
