package main

import (
	"strings"
	"testing"
)

func fixture(values ...check) pull {
	r := pull{HeadRefOid: "abc", MergeStateStatus: "UNSTABLE"}
	r.Commits.Nodes = []commitNode{{Commit: commit{Oid: "abc", StatusCheckRollup: rollup{Contexts: checks{Nodes: values}}}}}
	return r
}

func TestPendingStatusOverridesFinishedJobs(t *testing.T) {
	job := check{ID: "a", Name: "qa-automation", Status: "COMPLETED", Conclusion: "SUCCESS"}
	scan := check{ID: "b", Context: "optional", State: "FAILURE"}
	qa := check{ID: "c", Context: "QA-Automation", State: "PENDING"}
	r := fixture(job, scan, qa)
	before := summarize(r)
	if before.Done || before.Ready || event(snapshot{}, before, r) != "" {
		t.Fatal(before)
	}
	qa.State = "SUCCESS"
	r = fixture(scan, qa, job)
	after := summarize(r)
	msg := event(before.snapshot, after, r)
	if !after.Done || !after.Ready || !strings.Contains(msg, "QA SUCCESS") || !strings.Contains(msg, "optional") {
		t.Fatal(msg)
	}
	if event(after.snapshot, summarize(fixture(job, qa, scan)), r) != "" {
		t.Fatal("duplicate")
	}
}

func TestRerunsAndReview(t *testing.T) {
	job := check{ID: "a", Name: "build", Status: "COMPLETED", Conclusion: "SUCCESS"}
	r := fixture(job)
	r.MergeStateStatus = "BLOCKED"
	before := summarize(r)
	if !before.Done || before.Ready || event(snapshot{}, before, r) == "" {
		t.Fatal(before)
	}
	r.MergeStateStatus = "CLEAN"
	if event(before.snapshot, summarize(r), r) == "" {
		t.Fatal("missing ready alert")
	}
	job.ID = "rerun"
	if event(before.snapshot, summarize(fixture(job)), r) == "" {
		t.Fatal("missed rerun")
	}
	before.SHA = "previous"
	if event(before.snapshot, summarize(r), r) == "" {
		t.Fatal("missed new commit")
	}
}

func TestNoPrematureCompletion(t *testing.T) {
	for _, r := range []pull{fixture(), fixture(check{Status: "QUEUED"}), fixture(check{Status: "IN_PROGRESS"}), fixture(check{Context: "ci", State: "EXPECTED"})} {
		if summarize(r).Done {
			t.Fatal(r)
		}
	}
	r := fixture(check{Context: "QA-Automation", State: "FAILURE"}, check{Name: "test", Status: "IN_PROGRESS"})
	s := summarize(r)
	if s.Done || !strings.Contains(event(snapshot{}, s, r), "QA FAILURE") {
		t.Fatal(s)
	}
	r = fixture(check{Status: "COMPLETED", Conclusion: "SKIPPED"}, check{Status: "COMPLETED", Conclusion: "CANCELLED"})
	if s := summarize(r); !s.Done || len(s.failed) != 1 {
		t.Fatal(s)
	}
	r.HeadRefOid = "new"
	if summarize(r).Done {
		t.Fatal("stale commit")
	}
}
