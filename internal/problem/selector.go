package problem

import (
	"context"
	"time"
)

// Progress is the per-topic signal the Selector weighs: how much of a Skill
// Map node has been cleared, and how long it has been since it was touched.
// The attempt package is the source of truth for this; it is passed in
// rather than pulled directly to keep problem decoupled from attempt.
type Progress struct {
	Topic         string
	Solved        int
	Total         int
	LastPracticed time.Time // zero value == never practiced
}

// Selector picks the next problem for the "assisted order" flow: the
// default "just give me a problem" entry point. See DailyDSA.md ("Skill
// Map" / "Timeframe Planner") for the intended weighting:
//   - weighted toward Skill Map nodes with lower completion,
//   - spaced-repetition-style pull toward nodes not touched recently,
//   - within a node, lowest untried tier first (B75 -> 150 -> 250 -> All).
//
// The MVP implementation (see storage/repository) can start as "least
// recently practiced topic, lowest tier, lowest difficulty, not yet solved"
// and grow into real spaced-repetition weighting later.
type Selector interface {
	Next(ctx context.Context, progress []Progress) (*Problem, error)
}

// PlanRequest describes a Timeframe Planner request: a time budget and an
// optional target, turned into an ordered queue of problems.
type PlanRequest struct {
	Days          int
	MinutesPerDay int
	Target        string // free text, e.g. "weak topic: DP", "" for none
	WeakTopics    []string
}

// PlanItem is one entry in a generated plan.
type PlanItem struct {
	Day       int
	ProblemID int64
	Topic     string
	Mode      string // "Blitz" | "Arena" (see internal/mode)
}

// Planner turns a PlanRequest into an ordered queue, walking Skill Map nodes
// in roadmap order and pulling tiers top-down (B75 first) per node, same
// tier-priority rule the Selector uses day-to-day. Not implemented yet —
// this is the interface the future planner slots into.
type Planner interface {
	Plan(ctx context.Context, req PlanRequest) ([]PlanItem, error)
}
