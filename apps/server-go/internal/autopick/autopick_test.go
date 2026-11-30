package autopick

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ozankasikci/aiandtechnews/apps/server-go/internal/newsroom"
)

type fakeStore struct {
	pending []Candidate
	next    *time.Time
	saved   []Run
	nextAt  time.Time
}

func (s *fakeStore) Pending(context.Context, int) ([]Candidate, error) { return s.pending, nil }
func (s *fakeStore) History(context.Context, time.Time, int) (History, error) {
	return History{}, nil
}
func (s *fakeStore) NextRun(context.Context) (*time.Time, error) { return s.next, nil }
func (s *fakeStore) SaveRun(_ context.Context, run Run, next time.Time) error {
	s.saved = append(s.saved, run)
	s.nextAt = next
	return nil
}

type fakeQueue struct{ published, rejected, refused []int64 }

func (q *fakeQueue) Publish(_ context.Context, ids []int64) ([]newsroom.Candidate, []newsroom.Skipped, error) {
	var out []newsroom.Candidate
	var skipped []newsroom.Skipped
	for _, id := range ids {
		if slices.Contains(q.refused, id) {
			skipped = append(skipped, newsroom.Skipped{ID: id, Reason: "not pending"})
			continue
		}
		q.published = append(q.published, id)
		out = append(out, newsroom.Candidate{ID: id})
	}
	return out, skipped, nil
}

func (q *fakeQueue) Reject(_ context.Context, ids []int64) ([]int64, []newsroom.Skipped, error) {
	var done []int64
	var skipped []newsroom.Skipped
	for _, id := range ids {
		if slices.Contains(q.refused, id) {
			skipped = append(skipped, newsroom.Skipped{ID: id, Reason: "not pending"})
			continue
		}
		q.rejected = append(q.rejected, id)
		done = append(done, id)
	}
	return done, skipped, nil
}

type fakeEditor struct {
	decisions []Decision
	err       error
}

func (e fakeEditor) Decide(context.Context, []Candidate, History) ([]Decision, error) {
	return e.decisions, e.err
}

type quietLogger struct{}

func (quietLogger) InfoContext(context.Context, string, ...any)  {}
func (quietLogger) ErrorContext(context.Context, string, ...any) {}

var now = time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)

func picker(store *fakeStore, queue *fakeQueue, editor Editor) *Picker {
	return &Picker{Store: store, Queue: queue, Editor: editor, Interval: 6 * time.Hour, Now: func() time.Time { return now }, Logger: quietLogger{}}
}

func TestRunQueuesPicksInPriorityOrderAndRejectsTheRest(t *testing.T) {
	store := &fakeStore{pending: []Candidate{{ID: 1}, {ID: 2, Original: true}, {ID: 3, Original: true}, {ID: 4}, {ID: 5}}}
	queue := &fakeQueue{}
	editor := fakeEditor{decisions: []Decision{
		{ID: 1, Publish: false},
		{ID: 2, Publish: true, Score: 8, Priority: 2},
		{ID: 3, Publish: true, Score: 8, Priority: 1},
		{ID: 4, Publish: false},
		{ID: 99, Publish: true, Score: 8, Priority: 1}, // not a candidate
		// 5 has no answer and stays pending
	}}
	run, err := picker(store, queue, editor).RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(queue.published, []int64{3, 2}) {
		t.Errorf("published %v, want [3 2]", queue.published)
	}
	if !slices.Equal(queue.rejected, []int64{1, 4}) {
		t.Errorf("rejected %v, want [1 4]", queue.rejected)
	}
	if run.Undecided != 1 || run.Rejected != 2 || len(run.Picked) != 2 {
		t.Errorf("run %+v", run)
	}
	if !store.nextAt.Equal(now.Add(6 * time.Hour)) {
		t.Errorf("next run %s", store.nextAt)
	}
}

func TestRunMayPickNothing(t *testing.T) {
	store := &fakeStore{pending: []Candidate{{ID: 1}, {ID: 2}}}
	queue := &fakeQueue{}
	editor := fakeEditor{decisions: []Decision{{ID: 1}, {ID: 2}}}
	if _, err := picker(store, queue, editor).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(queue.published) != 0 || len(queue.rejected) != 2 {
		t.Errorf("published %v rejected %v", queue.published, queue.rejected)
	}
}

func TestFailedRunChangesNothingAndRetriesSooner(t *testing.T) {
	store := &fakeStore{pending: []Candidate{{ID: 1}}}
	queue := &fakeQueue{}
	p := picker(store, queue, fakeEditor{decisions: []Decision{{ID: 1}}, err: errors.New("codex down")})
	var logs bytes.Buffer
	p.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	_, err := p.RunOnce(context.Background())
	if err == nil {
		t.Fatal("want error")
	}
	if len(queue.published)+len(queue.rejected) != 0 {
		t.Errorf("queue touched: %+v", queue)
	}
	if !store.nextAt.Equal(now.Add(retryAfter)) || store.saved[0].Error == "" {
		t.Errorf("next %s run %+v", store.nextAt, store.saved)
	}
	if strings.Contains(logs.String(), "autopick decision") {
		t.Errorf("failed editor run logged decisions: %s", logs.String())
	}
}

func TestTickWaitsForTheNextRun(t *testing.T) {
	later := now.Add(time.Hour)
	store := &fakeStore{pending: []Candidate{{ID: 1}}, next: &later}
	queue := &fakeQueue{}
	picker(store, queue, fakeEditor{decisions: []Decision{{ID: 1}}}).tick(context.Background())
	if len(store.saved) != 0 || len(queue.rejected) != 0 {
		t.Fatal("ran before it was due")
	}
	store.next = nil
	picker(store, queue, fakeEditor{decisions: []Decision{{ID: 1}}}).tick(context.Background())
	if len(store.saved) != 1 {
		t.Fatal("did not run when due")
	}
}

func TestTickLogsAppliedDecisionsAndRunSummary(t *testing.T) {
	store := &fakeStore{}
	queue := &fakeQueue{refused: []int64{2, maxPicks + 3}}
	editor := fakeEditor{}
	for i := range maxPicks + 3 {
		id := int64(i + 1)
		store.pending = append(store.pending, Candidate{ID: id, Title: fmt.Sprintf("Story %d", id), Source: "Test News", Original: i%2 == 0})
		publish := i <= maxPicks
		score := 9
		if !publish {
			score = 5
		}
		editor.decisions = append(editor.decisions, Decision{ID: id, Publish: publish, Score: score, Priority: i + 1, Reason: fmt.Sprintf("Reason %d", id)})
	}
	store.pending = append(store.pending, Candidate{ID: maxPicks + 4}) // No editor decision.
	editor.decisions = append(editor.decisions, Decision{ID: 1}, Decision{ID: 999})

	var logs bytes.Buffer
	p := picker(store, queue, editor)
	p.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	p.tick(context.Background())

	records := make(map[int64]map[string]any)
	var summary map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatal(err)
		}
		switch entry["msg"] {
		case "autopick decision":
			id, ok := entry["id"].(float64)
			if !ok || records[int64(id)] != nil {
				t.Fatalf("missing or repeated id in %v", entry)
			}
			records[int64(id)] = entry
		case "autopick run":
			summary = entry
		}
	}
	if len(records) != maxPicks+3 {
		t.Fatalf("got %d decision logs, want %d", len(records), maxPicks+3)
	}
	for i, decision := range editor.decisions[:maxPicks+3] {
		candidate := store.pending[i]
		outcome := "skipped"
		switch {
		case slices.Contains(queue.published, candidate.ID):
			outcome = "picked"
		case slices.Contains(queue.rejected, candidate.ID):
			outcome = "rejected"
		case candidate.ID == maxPicks+1:
			outcome = "pending"
		}
		for key, want := range map[string]any{
			"level": "INFO", "title": candidate.Title, "source": candidate.Source, "original": candidate.Original,
			"score": float64(decision.Score), "publish": decision.Publish, "outcome": outcome, "reason": decision.Reason,
		} {
			if got := records[candidate.ID][key]; got != want {
				t.Errorf("decision %d %s = %v, want %v", candidate.ID, key, got, want)
			}
		}
	}
	for key, want := range map[string]any{
		"level": "INFO", "considered": float64(maxPicks + 4), "picked": float64(maxPicks - 1),
		"rejected": float64(1), "undecided": float64(2),
	} {
		if got := summary[key]; got != want {
			t.Errorf("summary %s = %v, want %v", key, got, want)
		}
	}
}

func TestParseAnswer(t *testing.T) {
	decisions, err := ParseAnswer([]byte("noise {\"decisions\":[{\"id\":7,\"publish\":true,\"priority\":1,\"reason\":\" big \"}]}"))
	if err != nil || len(decisions) != 1 || decisions[0].ID != 7 || decisions[0].Reason != "big" {
		t.Fatalf("%+v %v", decisions, err)
	}
}

func TestPromptCarriesTheOwnersStandingInstructions(t *testing.T) {
	prompt, err := Prompt([]Candidate{{ID: 1, Title: "A story"}}, History{Notes: "- No local records disputes."})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "Standing instructions from the site's owner") || !strings.Contains(prompt, "No local records disputes.") {
		t.Fatalf("prompt: %s", prompt)
	}
	plain, _ := Prompt([]Candidate{{ID: 1}}, History{})
	if strings.Contains(plain, "Standing instructions") {
		t.Fatal("no notes, no instructions section")
	}
}

func TestPicksBelowTheMinimumScoreAreRejected(t *testing.T) {
	store := &fakeStore{pending: []Candidate{{ID: 1, Original: true}, {ID: 2, Original: true}, {ID: 3, Original: true}}}
	queue := &fakeQueue{}
	editor := fakeEditor{decisions: []Decision{
		{ID: 1, Publish: true, Score: 6, Priority: 1},
		{ID: 2, Publish: true, Score: 7, Priority: 2},
		{ID: 3, Publish: true, Priority: 3}, // no score
	}}
	if _, err := picker(store, queue, editor).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(queue.published, []int64{2}) || !slices.Equal(queue.rejected, []int64{1, 3}) {
		t.Fatalf("published %v rejected %v", queue.published, queue.rejected)
	}
}

func TestPlanRequiresMajorNewsForPressRewrites(t *testing.T) {
	for _, tt := range []struct {
		name     string
		original bool
		publish  bool
		score    int
		picked   bool
	}{
		{name: "original at minimum", original: true, publish: true, score: 7, picked: true},
		{name: "original below minimum", original: true, publish: true, score: 6},
		{name: "press below minimum", publish: true, score: 6},
		{name: "press at minimum", publish: true, score: 7, picked: true},
		{name: "original declined", original: true, score: 10},
		{name: "press declined", score: 10},
		{name: "press without score", publish: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{pending: []Candidate{{ID: 1, Original: tt.original}}}
			editor := fakeEditor{decisions: []Decision{{ID: 1, Publish: tt.publish, Score: tt.score}}}
			run, rejected, err := picker(store, &fakeQueue{}, editor).Plan(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if tt.picked {
				if len(run.Picked) != 1 || run.Picked[0].ID != 1 || len(rejected) != 0 || run.Rejected != 0 {
					t.Fatalf("run %+v rejected %v", run, rejected)
				}
			} else if len(run.Picked) != 0 || !slices.Equal(rejected, []int64{1}) || run.Rejected != 1 {
				t.Fatalf("run %+v rejected %v", run, rejected)
			}
			if run.Undecided != 0 {
				t.Fatalf("undecided = %d, want 0", run.Undecided)
			}
		})
	}
}

func TestPromptMarksOriginalsAndPrefersPrimarySources(t *testing.T) {
	prompt, err := Prompt([]Candidate{{ID: 1, Original: true}, {ID: 2}}, History{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"original": true`, `"original": false`, "Prefer original reports from primary sources", "when both cover the same event", "Publish an original report only if it scores at least 7. Publish a press rewrite only if it scores at least 7."} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}
