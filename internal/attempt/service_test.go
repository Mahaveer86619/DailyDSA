package attempt

import (
	"context"
	"testing"
	"time"
)

// fakeRepository is an in-memory stand-in for Repository so Service's
// clean-solve/pass computation can be tested without a database.
type fakeRepository struct {
	nextID int64
	byID   map[int64]*Attempt
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{byID: make(map[int64]*Attempt)}
}

func (f *fakeRepository) Create(ctx context.Context, a *Attempt) (int64, error) {
	f.nextID++
	cp := *a
	cp.ID = f.nextID
	f.byID[cp.ID] = &cp
	return cp.ID, nil
}

func (f *fakeRepository) AddHint(ctx context.Context, h *HintEvent) error {
	a := f.byID[h.AttemptID]
	a.Hints = append(a.Hints, *h)
	return nil
}

func (f *fakeRepository) AddTestResult(ctx context.Context, r *TestCaseResult) error {
	a := f.byID[r.AttemptID]
	a.TestResults = append(a.TestResults, *r)
	return nil
}

func (f *fakeRepository) Finish(ctx context.Context, attemptID int64, passed, cleanSolve bool, complexity ComplexityReadout, finishedAt time.Time) error {
	a := f.byID[attemptID]
	a.Passed, a.CleanSolve, a.Complexity, a.FinishedAt = passed, cleanSolve, complexity, finishedAt
	return nil
}

func (f *fakeRepository) GetByID(ctx context.Context, id int64) (*Attempt, error) {
	return f.byID[id], nil
}

func (f *fakeRepository) ListByProblem(ctx context.Context, problemID int64) ([]*Attempt, error) {
	var out []*Attempt
	for _, a := range f.byID {
		if a.ProblemID == problemID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (f *fakeRepository) ProgressByTopic(ctx context.Context) (map[string]struct{ Solved, Total int }, error) {
	return nil, nil
}

func TestServiceCleanSolve(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeRepository())

	a, err := svc.Start(ctx, 1, "Arena", "go")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := svc.RecordTestResult(ctx, a.ID, TestCaseResult{TestIndex: 0, Passed: true}); err != nil {
		t.Fatalf("RecordTestResult: %v", err)
	}

	finished, err := svc.Finish(ctx, a.ID, ComplexityReadout{TimeClass: ClassON})
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if !finished.Passed || !finished.CleanSolve {
		t.Errorf("expected passed+clean solve with no hints, got Passed=%v CleanSolve=%v", finished.Passed, finished.CleanSolve)
	}
}

func TestServiceHintedSolveIsNotClean(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeRepository())

	a, err := svc.Start(ctx, 1, "Arena", "go")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := svc.RecordHint(ctx, a.ID, NudgeCategory, "stuck", "what data structure gives O(1) lookup?"); err != nil {
		t.Fatalf("RecordHint: %v", err)
	}
	if err := svc.RecordTestResult(ctx, a.ID, TestCaseResult{TestIndex: 0, Passed: true}); err != nil {
		t.Fatalf("RecordTestResult: %v", err)
	}

	finished, err := svc.Finish(ctx, a.ID, ComplexityReadout{})
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if !finished.Passed || finished.CleanSolve {
		t.Errorf("expected passed but not clean (hint used), got Passed=%v CleanSolve=%v", finished.Passed, finished.CleanSolve)
	}
}

func TestServiceFailedTestMeansNotPassed(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeRepository())

	a, err := svc.Start(ctx, 1, "Blitz", "go")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := svc.RecordTestResult(ctx, a.ID, TestCaseResult{TestIndex: 0, Passed: false}); err != nil {
		t.Fatalf("RecordTestResult: %v", err)
	}

	finished, err := svc.Finish(ctx, a.ID, ComplexityReadout{})
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if finished.Passed || finished.CleanSolve {
		t.Errorf("expected not passed and not clean, got Passed=%v CleanSolve=%v", finished.Passed, finished.CleanSolve)
	}
}
