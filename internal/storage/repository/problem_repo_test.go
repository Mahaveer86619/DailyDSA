package repository

import (
	"context"
	"path/filepath"
	"testing"

	"dailydsa/internal/problem"
	"dailydsa/internal/storage"
)

func TestProblemStoreUpsertAndList(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	defer db.Close()

	store := NewProblemStore(db)

	p := &problem.Problem{
		ID:          1,
		Topic:       "Arrays & Hashing",
		Title:       "Two Sum",
		Slug:        "two-sum",
		Difficulty:  problem.Easy,
		Tier:        problem.TierBlind75,
		LeetCodeURL: "https://leetcode.com/problems/two-sum/",
		Status:      problem.StatusOK,
		StatementMD: "Given an array...",
	}
	if err := store.UpsertWithPosition(ctx, p, 1); err != nil {
		t.Fatalf("UpsertWithPosition: %v", err)
	}

	got, err := store.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Title != "Two Sum" || got.Difficulty != problem.Easy || got.Tier != problem.TierBlind75 {
		t.Errorf("unexpected problem: %+v", got)
	}

	// Upsert again with a changed field: should update, not duplicate.
	p.Note = "revised"
	if err := store.Upsert(ctx, p); err != nil {
		t.Fatalf("Upsert (update path): %v", err)
	}
	got, err = store.GetByID(ctx, 1)
	if err != nil {
		t.Fatalf("GetByID after update: %v", err)
	}
	if got.Note != "revised" {
		t.Errorf("Note = %q, want %q", got.Note, "revised")
	}

	n, err := store.Count(ctx, problem.Filter{})
	if err != nil {
		t.Fatalf("Count: %v", err)
	}
	if n != 1 {
		t.Errorf("Count = %d, want 1", n)
	}

	list, err := store.List(ctx, problem.Filter{Topic: "Arrays & Hashing"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != 1 {
		t.Errorf("List by topic = %+v, want one row with ID 1", list)
	}

	list, err = store.List(ctx, problem.Filter{Topic: "Graphs"})
	if err != nil {
		t.Fatalf("List (no match): %v", err)
	}
	if len(list) != 0 {
		t.Errorf("List for unrelated topic = %+v, want empty", list)
	}
}

func TestOrderTopics(t *testing.T) {
	in := []string{"Graphs", "JavaScript", "Arrays & Hashing", "Two Pointers"}
	got := OrderTopics(in)
	want := []string{"Arrays & Hashing", "Two Pointers", "Graphs", "JavaScript"}
	if len(got) != len(want) {
		t.Fatalf("OrderTopics(%v) = %v, want %v", in, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("OrderTopics(%v)[%d] = %q, want %q", in, i, got[i], want[i])
		}
	}
}
