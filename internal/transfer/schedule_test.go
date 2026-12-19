package transfer

import (
	"path/filepath"
	"testing"
	"time"
)

func TestScheduleHoldsAndReleases(t *testing.T) {
	q := NewQueue(2, func(string, interface{}) {})
	at := time.Now().Add(time.Hour)
	q.Schedule(at)
	a := q.Add(Download, "/tmp/a", "/a", Target{ConnID: "c1", Host: "h1", Account: "ftp://u@h1:21"}, false)
	b := q.Add(Download, "/tmp/b", "/b", Target{ConnID: "c2", Host: "h2", Account: "ftp://u@h2:21"}, false)
	if s := q.mustGet(t, a.ID).Status; s != StatusPaused {
		t.Fatalf("job added while scheduled: %s, want paused", s)
	}
	if !q.ScheduledAt().Equal(at) {
		t.Fatal("ScheduledAt")
	}
	missing := q.ReleaseSchedule(func(j Job) (Target, bool) {
		if j.Account == "ftp://u@h1:21" {
			return Target{ConnID: "c9", Host: "h1", Account: j.Account}, true
		}
		return Target{}, false
	})
	if !q.ScheduledAt().IsZero() {
		t.Fatal("schedule not cleared")
	}
	if len(missing) != 1 || missing[0] != "ftp://u@h2:21" {
		t.Fatalf("missing = %v", missing)
	}
	if j := q.mustGet(t, a.ID); j.Status == StatusPaused || j.ConnID != "c9" {
		t.Fatalf("a not restarted on c9: %+v", j.Status)
	}
	if s := q.mustGet(t, b.ID).Status; s != StatusPaused {
		t.Fatalf("b without connection: %s, want paused", s)
	}
}

func TestScheduleSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "queue.json")
	q := NewQueue(1, func(string, interface{}) {})
	q.EnableStore(path)
	at := time.Now().Add(2 * time.Hour).Truncate(time.Millisecond)
	q.Schedule(at)
	q.Add(Upload, "/tmp/x", "/x", Target{ConnID: "c1", Account: "ftp://u@h:21"}, false)
	if err := q.Save(); err != nil {
		t.Fatal(err)
	}
	q2 := NewQueue(1, func(string, interface{}) {})
	q2.EnableStore(path)
	if !q2.ScheduledAt().Equal(at) {
		t.Fatalf("schedule after restart = %v, want %v", q2.ScheduledAt(), at)
	}
	if n := len(q2.GetAll()); n != 1 {
		t.Fatalf("%d jobs after restart", n)
	}
}

func (q *Queue) mustGet(t *testing.T, id string) Job {
	j, ok := q.Get(id)
	if !ok {
		t.Fatalf("job %s not found", id)
	}
	return j
}
