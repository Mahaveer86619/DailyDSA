package main

import (
	"context"
	"path/filepath"
	"testing"

	"dailydsa/internal/storage"
	"dailydsa/internal/storage/repository"
)

const fixtureDir = "../../tests/fixtures"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Contains Duplicate":           "contains-duplicate",
		"Two Sum":                      "two-sum",
		"Encode and Decode Strings":    "encode-and-decode-strings",
		"3Sum":                         "3sum",
		"  leading/trailing--dashes  ": "leading-trailing-dashes",
	}
	for in, want := range cases {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadSourceProblems(t *testing.T) {
	problems, err := loadSourceProblems(fixtureDir)
	if err != nil {
		t.Fatalf("loadSourceProblems: %v", err)
	}
	if len(problems) != 5 {
		t.Fatalf("got %d problems, want 5", len(problems))
	}

	byID := make(map[int64]sourceProblem, len(problems))
	for _, p := range problems {
		byID[p.ID] = p
	}

	two := byID[0]
	if two.Title != "Contains Duplicate" || two.Status != "ok" || two.StatementMarkdown == "" {
		t.Errorf("unexpected fixture row for id 0: %+v", two)
	}

	failed := byID[3]
	if failed.Status != "failed" || failed.StatementMarkdown != "" {
		t.Errorf("expected id 3 to be a failed/empty-statement fixture row, got %+v", failed)
	}
}

// TestRunEndToEnd seeds a scratch SQLite DB from the fixtures and checks the
// resulting rows, exercising the same path `go run ./cmd/seed` does against
// the real notes/DailyDSA/data.
func TestRunEndToEnd(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "seed_test.db")

	if err := run(fixtureDir, dbPath, false); err != nil {
		t.Fatalf("run: %v", err)
	}

	ctx := context.Background()
	db, err := storage.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()

	store := repository.NewProblemStore(db)

	// Re-run to prove idempotency: same fixture set, row count unchanged.
	if err := run(fixtureDir, dbPath, false); err != nil {
		t.Fatalf("second run (idempotency check): %v", err)
	}

	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM problems`).Scan(&count); err != nil {
		t.Fatalf("count problems: %v", err)
	}
	if count != 5 {
		t.Errorf("problems count = %d, want 5 (reseeding should upsert, not duplicate)", count)
	}

	p, err := store.GetByID(ctx, 0)
	if err != nil {
		t.Fatalf("GetByID(0): %v", err)
	}
	if p.Title != "Contains Duplicate" || p.Slug != "contains-duplicate" {
		t.Errorf("unexpected problem for id 0: %+v", p)
	}

	topics, err := store.Topics(ctx)
	if err != nil {
		t.Fatalf("Topics: %v", err)
	}
	if len(topics) == 0 {
		t.Error("expected at least one skill node after seeding")
	}
}
