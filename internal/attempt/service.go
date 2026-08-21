package attempt

import (
	"context"
	"time"
)

// Repository persists attempts and their nested hint/test-case rows.
type Repository interface {
	Create(ctx context.Context, a *Attempt) (int64, error)
	AddHint(ctx context.Context, h *HintEvent) error
	AddTestResult(ctx context.Context, r *TestCaseResult) error
	Finish(ctx context.Context, attemptID int64, passed, cleanSolve bool, complexity ComplexityReadout, finishedAt time.Time) error

	GetByID(ctx context.Context, id int64) (*Attempt, error)
	ListByProblem(ctx context.Context, problemID int64) ([]*Attempt, error)

	// ProgressByTopic aggregates solved/total per topic, feeding
	// problem.Selector and the Skill Map's mastery display.
	ProgressByTopic(ctx context.Context) (map[string]struct{ Solved, Total int }, error)
}

// Service is the use-case layer the TUI/CLI drive: start an attempt, record
// hints/test results as they happen, finish it with a verdict. Kept as an
// interface so mode-specific policy (internal/mode) can wrap it (e.g. Arena
// flags every hint in the log; Blitz doesn't penalize them at all).
type Service interface {
	Start(ctx context.Context, problemID int64, mode, language string) (*Attempt, error)
	RecordHint(ctx context.Context, attemptID int64, level NudgeLevel, prompt, response string) error
	RecordTestResult(ctx context.Context, attemptID int64, r TestCaseResult) error
	Finish(ctx context.Context, attemptID int64, complexity ComplexityReadout) (*Attempt, error)
}

type service struct {
	repo Repository
}

// NewService wires a Repository into a Service. Business rules beyond
// straight persistence (clean-solve computation, complexity gap vs. best
// known) get layered in here as they're implemented.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Start(ctx context.Context, problemID int64, mode, language string) (*Attempt, error) {
	a := &Attempt{ProblemID: problemID, Mode: mode, Language: language}
	id, err := s.repo.Create(ctx, a)
	if err != nil {
		return nil, err
	}
	a.ID = id
	return a, nil
}

func (s *service) RecordHint(ctx context.Context, attemptID int64, level NudgeLevel, prompt, response string) error {
	return s.repo.AddHint(ctx, &HintEvent{AttemptID: attemptID, Level: level, Prompt: prompt, Response: response})
}

func (s *service) RecordTestResult(ctx context.Context, attemptID int64, r TestCaseResult) error {
	r.AttemptID = attemptID
	return s.repo.AddTestResult(ctx, &r)
}

func (s *service) Finish(ctx context.Context, attemptID int64, complexity ComplexityReadout) (*Attempt, error) {
	a, err := s.repo.GetByID(ctx, attemptID)
	if err != nil {
		return nil, err
	}
	passed := true
	for _, r := range a.TestResults {
		if !r.Passed {
			passed = false
			break
		}
	}
	cleanSolve := passed && len(a.Hints) == 0
	if err := s.repo.Finish(ctx, attemptID, passed, cleanSolve, complexity, time.Now()); err != nil {
		return nil, err
	}
	a.Passed, a.CleanSolve, a.Complexity = passed, cleanSolve, complexity
	return a, nil
}
