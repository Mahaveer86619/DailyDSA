package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"dailydsa/internal/attempt"
)

// AttemptStore is the SQLite-backed attempt.Repository implementation.
type AttemptStore struct {
	db *sql.DB
}

var _ attempt.Repository = (*AttemptStore)(nil)

func NewAttemptStore(db *sql.DB) *AttemptStore { return &AttemptStore{db: db} }

func (s *AttemptStore) Create(ctx context.Context, a *attempt.Attempt) (int64, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO attempts (problem_id, mode, language, code, started_at, complexity_time_class, complexity_space_class, complexity_confidence, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ProblemID, a.Mode, a.Language, a.Code, now,
		string(attempt.ClassUnknown), string(attempt.ClassUnknown), 0, now,
	)
	if err != nil {
		return 0, fmt.Errorf("repository: create attempt for problem %d: %w", a.ProblemID, err)
	}
	return res.LastInsertId()
}

func (s *AttemptStore) AddHint(ctx context.Context, h *attempt.HintEvent) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO hint_events (attempt_id, level, prompt, response, created_at) VALUES (?, ?, ?, ?, ?)`,
		h.AttemptID, int(h.Level), h.Prompt, h.Response, now,
	)
	if err != nil {
		return fmt.Errorf("repository: add hint for attempt %d: %w", h.AttemptID, err)
	}
	return nil
}

func (s *AttemptStore) AddTestResult(ctx context.Context, r *attempt.TestCaseResult) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO test_case_results (attempt_id, test_index, input, expected, actual, passed, duration_ms)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		r.AttemptID, r.TestIndex, r.Input, r.Expected, r.Actual, r.Passed, r.DurationMs,
	)
	if err != nil {
		return fmt.Errorf("repository: add test result for attempt %d: %w", r.AttemptID, err)
	}
	return nil
}

func (s *AttemptStore) Finish(ctx context.Context, attemptID int64, passed, cleanSolve bool, complexity attempt.ComplexityReadout, finishedAt time.Time) error {
	// The duration is computed in Go rather than via SQL date math: the
	// modernc.org/sqlite driver round-trips time.Time through its own
	// encoding rather than a text format SQLite's julianday() understands,
	// so that would silently NULL out instead of erroring loudly.
	var startedAt time.Time
	if err := s.db.QueryRowContext(ctx, `SELECT started_at FROM attempts WHERE id = ?`, attemptID).Scan(&startedAt); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("repository: finish attempt %d: not found", attemptID)
		}
		return fmt.Errorf("repository: finish attempt %d: read started_at: %w", attemptID, err)
	}
	durationSeconds := int(finishedAt.Sub(startedAt).Seconds())

	res, err := s.db.ExecContext(ctx, `
		UPDATE attempts SET
			passed = ?, clean_solve = ?,
			complexity_time_class = ?, complexity_space_class = ?, complexity_confidence = ?,
			finished_at = ?, duration_seconds = ?
		WHERE id = ?`,
		passed, cleanSolve,
		string(complexity.TimeClass), string(complexity.SpaceClass), complexity.Confidence,
		finishedAt, durationSeconds, attemptID,
	)
	if err != nil {
		return fmt.Errorf("repository: finish attempt %d: %w", attemptID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("repository: finish attempt %d: not found", attemptID)
	}
	return nil
}

func (s *AttemptStore) GetByID(ctx context.Context, id int64) (*attempt.Attempt, error) {
	a, err := s.scanAttempt(ctx, s.db.QueryRowContext(ctx, attemptSelect+` WHERE id = ?`, id))
	if err != nil {
		return nil, err
	}
	if err := s.loadChildren(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *AttemptStore) ListByProblem(ctx context.Context, problemID int64) ([]*attempt.Attempt, error) {
	rows, err := s.db.QueryContext(ctx, attemptSelect+` WHERE problem_id = ? ORDER BY started_at`, problemID)
	if err != nil {
		return nil, fmt.Errorf("repository: list attempts for problem %d: %w", problemID, err)
	}
	defer rows.Close()

	var out []*attempt.Attempt
	for rows.Next() {
		a, err := scanAttemptRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, a := range out {
		if err := s.loadChildren(ctx, a); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *AttemptStore) ProgressByTopic(ctx context.Context) (map[string]struct{ Solved, Total int }, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.topic,
		       COUNT(DISTINCT p.id) AS total,
		       COUNT(DISTINCT CASE WHEN a.passed THEN a.problem_id END) AS solved
		FROM problems p
		LEFT JOIN attempts a ON a.problem_id = p.id
		GROUP BY p.topic`)
	if err != nil {
		return nil, fmt.Errorf("repository: progress by topic: %w", err)
	}
	defer rows.Close()

	out := make(map[string]struct{ Solved, Total int })
	for rows.Next() {
		var topic string
		var total, solved int
		if err := rows.Scan(&topic, &total, &solved); err != nil {
			return nil, err
		}
		out[topic] = struct{ Solved, Total int }{Solved: solved, Total: total}
	}
	return out, rows.Err()
}

const attemptSelect = `
	SELECT id, problem_id, mode, language, code, started_at, finished_at, duration_seconds,
	       passed, clean_solve, complexity_time_class, complexity_space_class, complexity_confidence, created_at
	FROM attempts`

func (s *AttemptStore) scanAttempt(ctx context.Context, row *sql.Row) (*attempt.Attempt, error) {
	return scanAttemptRow(row)
}

func scanAttemptRow(row scanner) (*attempt.Attempt, error) {
	var a attempt.Attempt
	var finishedAt sql.NullTime
	var timeClass, spaceClass string
	err := row.Scan(
		&a.ID, &a.ProblemID, &a.Mode, &a.Language, &a.Code, &a.StartedAt, &finishedAt, &a.DurationSec,
		&a.Passed, &a.CleanSolve, &timeClass, &spaceClass, &a.Complexity.Confidence, &a.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("repository: scan attempt: %w", err)
	}
	if finishedAt.Valid {
		a.FinishedAt = finishedAt.Time
	}
	a.Complexity.TimeClass = attempt.ComplexityClass(timeClass)
	a.Complexity.SpaceClass = attempt.ComplexityClass(spaceClass)
	return &a, nil
}

func (s *AttemptStore) loadChildren(ctx context.Context, a *attempt.Attempt) error {
	hintRows, err := s.db.QueryContext(ctx, `
		SELECT id, attempt_id, level, prompt, response, created_at FROM hint_events WHERE attempt_id = ? ORDER BY created_at`, a.ID)
	if err != nil {
		return fmt.Errorf("repository: load hints for attempt %d: %w", a.ID, err)
	}
	defer hintRows.Close()
	for hintRows.Next() {
		var h attempt.HintEvent
		var level int
		if err := hintRows.Scan(&h.ID, &h.AttemptID, &level, &h.Prompt, &h.Response, &h.CreatedAt); err != nil {
			return err
		}
		h.Level = attempt.NudgeLevel(level)
		a.Hints = append(a.Hints, h)
	}
	if err := hintRows.Err(); err != nil {
		return err
	}

	testRows, err := s.db.QueryContext(ctx, `
		SELECT id, attempt_id, test_index, input, expected, actual, passed, duration_ms FROM test_case_results WHERE attempt_id = ? ORDER BY test_index`, a.ID)
	if err != nil {
		return fmt.Errorf("repository: load test results for attempt %d: %w", a.ID, err)
	}
	defer testRows.Close()
	for testRows.Next() {
		var r attempt.TestCaseResult
		if err := testRows.Scan(&r.ID, &r.AttemptID, &r.TestIndex, &r.Input, &r.Expected, &r.Actual, &r.Passed, &r.DurationMs); err != nil {
			return err
		}
		a.TestResults = append(a.TestResults, r)
	}
	return testRows.Err()
}
