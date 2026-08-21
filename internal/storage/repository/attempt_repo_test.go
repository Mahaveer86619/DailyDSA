package repository

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"dailydsa/internal/attempt"
	"dailydsa/internal/problem"
	"dailydsa/internal/storage"
)

func TestAttemptStoreLifecycle(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()

	problems := NewProblemStore(db)
	p := &problem.Problem{
		ID: 1, Topic: "Arrays & Hashing", Title: "Two Sum", Slug: "two-sum",
		Difficulty: problem.Easy, Tier: problem.TierBlind75,
		LeetCodeURL: "https://leetcode.com/problems/two-sum/", Status: problem.StatusOK,
		StatementMD: "...",
	}
	if err := problems.UpsertWithPosition(ctx, p, 1); err != nil {
		t.Fatalf("seed problem: %v", err)
	}

	attempts := NewAttemptStore(db)

	id, err := attempts.Create(ctx, &attempt.Attempt{ProblemID: 1, Mode: "Arena", Language: "go", Code: "func twoSum() {}"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := attempts.AddHint(ctx, &attempt.HintEvent{AttemptID: id, Level: attempt.NudgeClarifying, Prompt: "stuck", Response: "what does the input guarantee?"}); err != nil {
		t.Fatalf("AddHint: %v", err)
	}
	if err := attempts.AddTestResult(ctx, &attempt.TestCaseResult{AttemptID: id, TestIndex: 0, Input: "[2,7,11,15],9", Expected: "[0,1]", Actual: "[0,1]", Passed: true}); err != nil {
		t.Fatalf("AddTestResult: %v", err)
	}

	readout := attempt.ComplexityReadout{TimeClass: attempt.ClassON, SpaceClass: attempt.ClassON, Confidence: 0.9}
	if err := attempts.Finish(ctx, id, true, false, readout, time.Now().UTC()); err != nil {
		t.Fatalf("Finish: %v", err)
	}

	got, err := attempts.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if !got.Passed {
		t.Error("expected Passed = true")
	}
	if got.CleanSolve {
		t.Error("expected CleanSolve = false (a hint was used)")
	}
	if len(got.Hints) != 1 || got.Hints[0].Level != attempt.NudgeClarifying {
		t.Errorf("unexpected hints: %+v", got.Hints)
	}
	if len(got.TestResults) != 1 || !got.TestResults[0].Passed {
		t.Errorf("unexpected test results: %+v", got.TestResults)
	}
	if got.Complexity.TimeClass != attempt.ClassON {
		t.Errorf("Complexity.TimeClass = %q, want %q", got.Complexity.TimeClass, attempt.ClassON)
	}

	progress, err := attempts.ProgressByTopic(ctx)
	if err != nil {
		t.Fatalf("ProgressByTopic: %v", err)
	}
	tp := progress["Arrays & Hashing"]
	if tp.Total != 1 || tp.Solved != 1 {
		t.Errorf("progress = %+v, want {Solved:1 Total:1}", tp)
	}

	list, err := attempts.ListByProblem(ctx, 1)
	if err != nil {
		t.Fatalf("ListByProblem: %v", err)
	}
	if len(list) != 1 || list[0].ID != id {
		t.Errorf("ListByProblem = %+v", list)
	}
}
