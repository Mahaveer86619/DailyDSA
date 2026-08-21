package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"dailydsa/internal/coach"
	"dailydsa/internal/problem"
	"dailydsa/internal/settings"
	"dailydsa/internal/storage/repository"
)

// tierPriority is the tier-priority rule DailyDSA.md's Timeframe Planner
// and Skill Map both use: highest-signal-per-problem first.
var tierPriority = []problem.Tier{problem.TierBlind75, problem.Tier150, problem.Tier250, problem.TierAll}

// DojoPlan is a generated, persisted Dojo course: a day-by-day queue of
// real problems (Items), pulled from the local bank according to the
// day-by-day topic/mode schedule the AI provider proposed. Today() resolves
// "day N" against wall-clock time since CreatedAt rather than needing
// explicit "mark this day done" bookkeeping — skipping a day just skips
// ahead, the same as a real calendar-based habit would.
type DojoPlan struct {
	CreatedAt time.Time
	Timeframe problem.PlanRequest
	Items     []problem.PlanItem
}

// TotalDays is the last day number the plan covers — less than
// Timeframe.Days whenever the timeframe was generous enough that the AI
// provider stopped before every topic needed a day (see
// coach.DojoPlanSystemPrompt's stopping rule).
func (p DojoPlan) TotalDays() int {
	max := 0
	for _, it := range p.Items {
		if it.Day > max {
			max = it.Day
		}
	}
	return max
}

// Today resolves which day of the plan "now" falls on and that day's
// items. finished is true once day has run past TotalDays() — the course
// is complete, not stalled.
func (p DojoPlan) Today() (day int, items []problem.PlanItem, finished bool) {
	day = int(time.Since(p.CreatedAt).Hours()/24) + 1
	total := p.TotalDays()
	if day > total {
		return day, nil, true
	}
	for _, it := range p.Items {
		if it.Day == day {
			items = append(items, it)
		}
	}
	return day, items, false
}

// LoadDojoPlan returns the user's saved plan, if any. ok is false (not an
// error) when the user has never generated one, or explicitly skipped the
// timeframe prompt.
func (a *App) LoadDojoPlan(ctx context.Context) (*DojoPlan, bool, error) {
	raw, ok, err := a.Settings.Get(ctx, settings.KeyDojoPlan)
	if err != nil || !ok {
		return nil, false, err
	}
	var plan DojoPlan
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		return nil, false, fmt.Errorf("app: load dojo plan: %w", err)
	}
	return &plan, true, nil
}

// SaveDojoPlan persists plan so it resumes across restarts.
func (a *App) SaveDojoPlan(ctx context.Context, plan *DojoPlan) error {
	raw, err := json.Marshal(plan)
	if err != nil {
		return fmt.Errorf("app: save dojo plan: %w", err)
	}
	return a.Settings.Set(ctx, settings.KeyDojoPlan, string(raw))
}

// ClearDojoPlan drops the saved plan, so the next Dojo entry asks for a
// timeframe again instead of resuming the old one.
func (a *App) ClearDojoPlan(ctx context.Context) error {
	return a.Settings.Delete(ctx, settings.KeyDojoPlan)
}

// PlanDojoCourse asks the configured AI provider to pace the Skill Map's
// topics (roadmap order) against req, then fills in real ProblemIDs from
// the local bank, tier-priority first — the provider never invents a
// problem, only the day-by-day topic/mode schedule (see
// coach.DojoPlanSystemPrompt). Persists the result via SaveDojoPlan.
func (a *App) PlanDojoCourse(ctx context.Context, req problem.PlanRequest) (*DojoPlan, error) {
	if a.AI == nil {
		return nil, ErrAIProviderNotConfigured
	}

	topics, err := a.Problems.Topics(ctx)
	if err != nil {
		return nil, fmt.Errorf("app: plan dojo course: list topics: %w", err)
	}
	topics = repository.OrderTopics(topics)

	prompt := coach.BuildDojoPlanPrompt(coach.DojoPlanRequest{
		Topics:        topics,
		Days:          req.Days,
		MinutesPerDay: req.MinutesPerDay,
		Target:        req.Target,
	})
	raw, err := a.AI.Complete(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("app: plan dojo course: %w", err)
	}
	days, err := coach.ParseDojoPlan(raw)
	if err != nil {
		return nil, err
	}

	items := make([]problem.PlanItem, 0, len(days))
	seen := make(map[int64]bool) // never schedule the same problem twice across the plan
	for _, d := range days {
		n := d.ProblemCount
		if n <= 0 {
			n = 1
		}
		picked := 0
		for _, tier := range tierPriority {
			if picked >= n {
				break
			}
			list, err := a.Problems.List(ctx, problem.Filter{Topic: d.Topic, Tier: tier, FetchedOnly: true, Limit: n})
			if err != nil {
				return nil, fmt.Errorf("app: plan dojo course: list problems for %q: %w", d.Topic, err)
			}
			for _, p := range list {
				if picked >= n {
					break
				}
				if seen[p.ID] {
					continue
				}
				seen[p.ID] = true
				items = append(items, problem.PlanItem{Day: d.Day, ProblemID: p.ID, Topic: d.Topic, Mode: d.Mode})
				picked++
			}
		}
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("app: plan dojo course: no problems in the local bank matched the proposed schedule")
	}

	plan := &DojoPlan{CreatedAt: time.Now().UTC(), Timeframe: req, Items: items}
	if err := a.SaveDojoPlan(ctx, plan); err != nil {
		return nil, err
	}
	return plan, nil
}
