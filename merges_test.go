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
