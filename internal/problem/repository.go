package problem

import "context"

// Filter narrows a problem listing. Zero-value fields are unconstrained.
type Filter struct {
	Topic       string
	Difficulty  Difficulty
	Tier        Tier
	FetchedOnly bool // exclude Status == StatusFailed / empty statements
	Limit       int
	Offset      int
}

// Repository is the storage-agnostic contract for reading/writing problems.
// The SQLite implementation lives in internal/storage/repository; the seed
// command is the primary writer, the selector/TUI are the primary readers.
type Repository interface {
	// Upsert inserts or updates a problem by its stable ID. Used by the seed
	// script so reseeding is idempotent.
	Upsert(ctx context.Context, p *Problem) error

	GetByID(ctx context.Context, id int64) (*Problem, error)

	// List returns problems matching f, ordered by Topic then ID.
	List(ctx context.Context, f Filter) ([]*Problem, error)

	// Topics returns the distinct topic names currently in storage, in the
	// order they should appear on the Skill Map (roadmap order where known,
	// alphabetical fallback for anything unrecognized).
	Topics(ctx context.Context) ([]string, error)

	Count(ctx context.Context, f Filter) (int, error)
}
