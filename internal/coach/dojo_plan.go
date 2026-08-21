package coach

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DojoPlanSystemPrompt is the instruction anchoring the Dojo course
// planner call: pace the Skill Map's topics against a timeframe, but never
// invent a problem — the provider doesn't know the local bank, only the
// topic list it's handed, so it only ever proposes the day-by-day
// topic/mode schedule. internal/app.PlanDojoCourse fills in real
// problem IDs from that schedule afterward.
const DojoPlanSystemPrompt = `You are DailyDSA's course planner for Dojo Mode.
You are given an ordered list of Skill Map topics (roadmap order — earlier
topics are foundational, later ones build on them) and a student's stated
timeframe. Produce a day-by-day study plan as strict JSON and nothing else
(no markdown fences, no commentary before or after): an array of objects,
one per day, each shaped exactly like:
  {"day": 1, "topic": "<one of the given topics, verbatim>", "problem_count": 2, "mode": "Blitz"}

Rules:
- "day" is a 1-based sequential day number. Skip no days: if the plan is N
  days long, every integer from 1 to N appears exactly once, in order.
- "topic" must be copied verbatim from the given topic list — never invent
  a topic name.
- Walk topics in the given order. A topic may span multiple consecutive
  days if the timeframe is short relative to the number of topics. A short
  timeframe may not reach every topic — that's fine; just stop the plan at
  the last day the budget allows rather than compressing everything in.
- "problem_count" is how many problems that day's session should include,
  scaled to the student's stated daily-minutes budget if given: a light
  budget means 1-2, a generous one means 3-5.
- "mode" is "Blitz" for a reinforcement/warm-up day on a topic already
  covered, "Arena" for a topic's first, harder pass. Never use any other
  mode name.
- If a target is given (a company's interview, "just fundamentals", a weak
  topic), bias pacing toward it, but never skip a foundational topic it
  depends on.`

// DojoPlanRequest is the input to the planner prompt. Kept separate from
// problem.PlanRequest so this package doesn't need to import problem —
// internal/app.PlanDojoCourse does that translation.
type DojoPlanRequest struct {
	Topics        []string
	Days          int
	MinutesPerDay int
	Target        string
}

// DojoPlanDay is one parsed day of the provider's JSON response.
type DojoPlanDay struct {
	Day          int    `json:"day"`
	Topic        string `json:"topic"`
	ProblemCount int    `json:"problem_count"`
	Mode         string `json:"mode"`
}

// BuildDojoPlanPrompt renders the user-turn content sent alongside
// DojoPlanSystemPrompt.
func BuildDojoPlanPrompt(req DojoPlanRequest) string {
	var b strings.Builder
	b.WriteString(DojoPlanSystemPrompt)
	b.WriteString("\n\nSkill Map topics, in order:\n")
	for i, t := range req.Topics {
		fmt.Fprintf(&b, "%d. %s\n", i+1, t)
	}
	fmt.Fprintf(&b, "\nTimeframe: %d day(s)", req.Days)
	if req.MinutesPerDay > 0 {
		fmt.Fprintf(&b, ", about %d minutes/day", req.MinutesPerDay)
	}
	if req.Target != "" {
		fmt.Fprintf(&b, "\nTarget: %s", req.Target)
	}
	b.WriteString("\n\nRespond with the JSON array only.")
	return b.String()
}

// ParseDojoPlan parses the provider's response, tolerating a ```json
// fenced block since some providers add one despite being told not to.
func ParseDojoPlan(raw string) ([]DojoPlanDay, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")
	raw = strings.TrimSpace(raw)

	var days []DojoPlanDay
	if err := json.Unmarshal([]byte(raw), &days); err != nil {
		return nil, fmt.Errorf("coach: parse dojo plan: %w", err)
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("coach: parse dojo plan: provider returned an empty plan")
	}
	return days, nil
}
