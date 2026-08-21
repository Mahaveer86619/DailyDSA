// Package problem defines the core Problem entity: a single DSA question
// sourced from LeetCode/NeetCode, tagged with a Skill Map topic and a
// difficulty tier. This is the thing every other package (attempt, mode,
// coach, execution) revolves around.
package problem

import "time"

// Difficulty mirrors LeetCode's own difficulty labels.
type Difficulty string

const (
	Easy   Difficulty = "Easy"
	Medium Difficulty = "Medium"
	Hard   Difficulty = "Hard"
)

// Tier is which curated list a problem belongs to. Tiers are cumulative in
// signal-per-problem terms: B75 is the highest-signal, smallest set; All is
// the long tail. The Timeframe Planner walks tiers in this order.
type Tier string

const (
	TierBlind75 Tier = "B75"
	Tier150     Tier = "150"
	Tier250     Tier = "250"
	TierAll     Tier = "All"
)

// SourceStatus records whether the problem statement was actually fetched
// from the source (LeetCode), or whether fetching failed (e.g. premium-locked
// problems) — see Note for why.
type SourceStatus string

const (
	StatusOK     SourceStatus = "ok"
	StatusFailed SourceStatus = "failed"
)

// Problem is one DSA question. The ID is stable across reseeds: it is the
// same id assigned in the source data (notes/DailyDSA/data/problem_statements.json),
// not a fresh autoincrement, so re-running the seed script is idempotent and
// attempts/badges that reference a ProblemID never dangle.
type Problem struct {
	ID          int64
	Topic       string // Skill Map node name, e.g. "Arrays & Hashing"
	Title       string
	Slug        string // derived from Title, url/file-safe
	Difficulty  Difficulty
	Tier        Tier
	LeetCodeURL string
	Status      SourceStatus
	StatementMD string // markdown problem statement (may be empty if Status == StatusFailed)
	Note        string // free-text note, e.g. why fetching failed
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Fetched reports whether this problem has a usable statement. Problems with
// StatusFailed (e.g. premium-locked) should be excluded from selection until
// their statement is backfilled.
func (p *Problem) Fetched() bool {
	return p.Status == StatusOK && p.StatementMD != ""
}
