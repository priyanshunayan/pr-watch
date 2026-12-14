package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const checksQuery = `contexts(first:100,after:$cursor) { pageInfo { hasNextPage endCursor } nodes {
     ... on CheckRun { id name status conclusion }
     ... on StatusContext { id context state }
    } }`

const query = `query($endCursor:String,$cursor:String) {
 viewer { login }
 search(query:"is:pr is:open draft:false author:@me",type:ISSUE,first:25,after:$endCursor) {
  issueCount pageInfo { hasNextPage endCursor }
  nodes { ... on PullRequest {
   url title state isDraft headRefOid mergeStateStatus reviewDecision
   commits(last:1) { nodes { commit { oid statusCheckRollup {
    id ` + checksQuery + `
   } } } }
  } }
 }
}`

type check struct{ ID, Name, Context, Status, State, Conclusion string }
type checks struct {
	PageInfo struct {
		HasNextPage bool
		EndCursor   string
	}
	Nodes []check
}
type rollup struct {
	ID       string
	Contexts checks
}
type commit struct {
	Oid               string
	StatusCheckRollup rollup
}
type commitNode struct{ Commit commit }
type pull struct {
	URL, Title, State, HeadRefOid, MergeStateStatus, ReviewDecision string
	IsDraft                                                         bool
	Commits                                                         struct{ Nodes []commitNode }
}

func (r *rollup) loadRemaining(ctx context.Context) error {
	const more = `query($id:ID!, $cursor:String){node(id:$id){... on StatusCheckRollup { ` + checksQuery + ` }}}`
	for r.Contexts.PageInfo.HasNextPage {
		cursor := r.Contexts.PageInfo.EndCursor
		cmd := exec.CommandContext(ctx, "gh", "api", "graphql", "--hostname", "github.com", "-f", "query="+more, "-f", "id="+r.ID, "-f", "cursor="+cursor)
		cmd.Stderr = os.Stderr
		raw, err := cmd.Output()
		if err != nil {
			return err
		}
		var result struct{ Data struct{ Node *rollup } }
		if err = json.Unmarshal(raw, &result); err != nil {
			return err
		}
		if result.Data.Node == nil {
			return errors.New("check rollup disappeared")
		}
		page := result.Data.Node.Contexts
		if page.PageInfo.HasNextPage && page.PageInfo.EndCursor == cursor {
			return errors.New("check pagination stalled")
		}
		r.Contexts.Nodes = append(r.Contexts.Nodes, page.Nodes...)
		r.Contexts.PageInfo = page.PageInfo
	}
	return nil
}

type page struct {
	Data struct {
		Viewer struct{ Login string }
		Search struct {
			IssueCount int
			Nodes      []pull
		}
	}
}

func fetch() (string, []pull, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gh", "api", "graphql", "--hostname", "github.com", "--paginate", "--slurp", "-f", "query="+query)
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return "", nil, err
	}
	var pages []page
	if err = json.Unmarshal(raw, &pages); err != nil {
		return "", nil, err
	}
	if len(pages) == 0 || pages[0].Data.Viewer.Login == "" {
		return "", nil, errors.New("missing GitHub viewer")
	}
	var pulls []pull
	for _, p := range pages {
		if p.Data.Search.IssueCount > 1000 {
			return "", nil, errors.New("GitHub search exceeds 1000 PRs")
		}
		for _, r := range p.Data.Search.Nodes {
			if r.State == "OPEN" && !r.IsDraft {
				if len(r.Commits.Nodes) == 1 {
					if err := r.Commits.Nodes[0].Commit.StatusCheckRollup.loadRemaining(ctx); err != nil {
						return "", nil, err
					}
				}
				pulls = append(pulls, r)
			}
		}
	}
	return pages[0].Data.Viewer.Login, pulls, nil
}

type snapshot struct {
	SHA, Run, QA string
	Done, Ready  bool
}
type report struct {
	snapshot
	pending, failed []string
	count           int
}

func summarize(r pull) report {
	s := report{snapshot: snapshot{SHA: r.HeadRefOid}}
	if len(r.Commits.Nodes) != 1 {
		return s
	}
	c := r.Commits.Nodes[0].Commit
	if c.Oid != s.SHA {
		return s
	}
	contexts := c.StatusCheckRollup.Contexts
	var ids []string
	for _, v := range contexts.Nodes {
		name, result := v.Name, v.Conclusion
		if v.Context != "" {
			name, result = v.Context, v.State
		} else if v.Status != "COMPLETED" {
			result = "PENDING"
		}
		switch result {
		case "SUCCESS", "NEUTRAL", "SKIPPED":
		case "FAILURE", "ERROR", "CANCELLED", "TIMED_OUT", "ACTION_REQUIRED", "STALE", "STARTUP_FAILURE":
			s.failed = append(s.failed, name)
		default:
			s.pending = append(s.pending, name)
		}
		if strings.EqualFold(name, "QA-Automation") && v.Context != "" {
			s.QA = result
		}
		ids = append(ids, v.ID+"="+result)
	}
	sort.Strings(ids)
	s.Run = strings.Join(ids, ",")
	s.count = len(ids)
	if contexts.PageInfo.HasNextPage {
		s.pending = append(s.pending, "more than 100 checks (incomplete data)")
	}
	s.Done = s.count > 0 && len(s.pending) == 0
	s.Ready = s.Done && (r.MergeStateStatus == "CLEAN" || r.MergeStateStatus == "UNSTABLE") && r.ReviewDecision != "REVIEW_REQUIRED" && r.ReviewDecision != "CHANGES_REQUESTED"
	return s
}

func (s report) summary(r pull) string {
	if s.count == 0 {
		return "No checks reported"
	}
	if !s.Done {
		return "Waiting for " + strings.Join(s.pending, ", ")
	}
	status := "All checks finished"
	if s.Ready {
		status = "Ready to merge"
	} else {
		status += " · " + r.MergeStateStatus
	}
	if len(s.failed) > 0 {
		status += " · Failed: " + strings.Join(s.failed, ", ")
	}
	return status
}

func event(old snapshot, s report, r pull) string {
	qa := ""
	if (old.SHA != s.SHA || old.QA != s.QA) && (s.QA == "SUCCESS" || s.QA == "FAILURE" || s.QA == "ERROR") {
		qa = "QA " + s.QA + " · "
	}
	if qa != "" || (s.Done && (!old.Done || old.SHA != s.SHA || old.Run != s.Run || (s.Ready && !old.Ready))) {
		return qa + s.summary(r)
	}
	return ""
}

func label(url string) string {
	return strings.Replace(strings.TrimPrefix(url, "https://github.com/"), "/pull/", "#", 1)
}

func scan(monitor bool) error {
	user, pulls, err := fetch()
	if err != nil {
		return err
	}
	fmt.Printf("@%s · %d open non-draft PRs\n", user, len(pulls))
	path := filepath.Join(dir, user+".json")
	prev := map[string]snapshot{}
	next := map[string]snapshot{}
	initial := false
	if monitor {
		b, e := os.ReadFile(path)
		if errors.Is(e, os.ErrNotExist) {
			initial = true
		} else if e != nil {
			return e
		} else if e = json.Unmarshal(b, &prev); e != nil {
			return e
		}
	}
	for _, r := range pulls {
		s := summarize(r)
		if !monitor {
			fmt.Printf("%s  %s\n  %s\n", label(r.URL), s.summary(r), r.URL)
			continue
		}
		old := prev[r.URL]
		if msg := event(old, s, r); !initial && msg != "" {
			if err := notify(label(r.URL), msg, r.Title); err != nil {
				fmt.Fprintln(os.Stderr, err)
				next[r.URL] = old
				continue
			}
		}
		if r.MergeStateStatus == "UNKNOWN" && old.SHA == s.SHA && old.Run == s.Run {
			s.Ready = old.Ready
		}
		next[r.URL] = s.snapshot
	}
	if !monitor {
		return nil
	}
	reconcile(prev, next, lookup, notify)
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path+".tmp", b, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
