package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"time"
)

type disposition struct {
	State, Title, BaseRefName string
	IsDraft                   bool
}

func lookup(ctx context.Context, url string) (disposition, error) {
	var result disposition
	cmd := exec.CommandContext(ctx, "gh", "pr", "view", url, "--json", "state,title,baseRefName,isDraft")
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return result, err
	}
	err = json.Unmarshal(raw, &result)
	return result, err
}

// Search can omit a PR when it merges, closes, becomes a draft or is temporarily missing.
func reconcile(prev, next map[string]snapshot, view func(context.Context, string) (disposition, error), send func(string, string, string) error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for url, old := range prev {
		if _, ok := next[url]; ok {
			continue
		}
		pr, err := view(ctx, url)
		if err == nil {
			switch {
			case pr.State == "MERGED":
				err = send(label(url), "Merged into "+pr.BaseRefName, pr.Title)
				if err == nil {
					continue
				}
			case pr.State == "CLOSED" || pr.IsDraft:
				continue
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		next[url] = old
	}
}
