package coach

import (
	"fmt"
	"strings"

	"dailydsa/internal/attempt"
)

// SystemPrompt is the strict instruction every provider call is anchored to:
// never produce solution code or state the final approach outright, only
// nudge, always steering back to the user reasoning it out themselves.
const SystemPrompt = `You are DailyDSA's Coach. Your one hard rule: never produce solution code and never state the final approach outright. You only ask questions or give nudges that steer the user toward reasoning it out themselves.`

// levelInstruction is the per-rung framing appended to SystemPrompt, mirroring
// the 4-level nudge ladder in DailyDSA.md.
var levelInstruction = map[attempt.NudgeLevel]string{
	attempt.NudgeClarifying:    "Ask a clarifying question about the problem itself — e.g. what does the input guarantee that isn't being used yet.",
	attempt.NudgeCategory:      "Nudge toward the relevant category or data structure, phrased as a question, not a label.",
	attempt.NudgeApproachShape: "Nudge toward the shape of an approach at a pseudocode level. Still no code.",
	attempt.NudgeNearAnswer:    "Last resort: give a heavily obfuscated near-answer. This must still stop short of literal solution code, and the caller must record this as a level-4 nudge.",
}

// Build renders the full prompt sent to the provider for one Nudge call.
func Build(c Context) string {
	var b strings.Builder
	b.WriteString(SystemPrompt)
	b.WriteString("\n\n")
	b.WriteString(levelInstruction[c.Level])
	b.WriteString("\n\nProblem statement:\n")
	b.WriteString(c.StatementMD)
	if c.UserCode != "" {
		b.WriteString("\n\nUser's current code:\n")
		b.WriteString(c.UserCode)
	}
	if len(c.RecentHistory) > 0 {
		b.WriteString("\n\nRelevant history (use for personalization, do not quote verbatim):\n")
		for _, h := range c.RecentHistory {
			fmt.Fprintf(&b, "- [%s] %s\n", h.Topic, h.Note)
		}
	}
	return b.String()
}
