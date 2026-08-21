package mode

// Dojo is the no-timer-pressure, theory-first mode: teaches the underlying
// data structure/algorithm for the current Skill Map node — worked examples
// and AI-guided walkthroughs — before or alongside attempting that node's
// problems. Hints go all the way to the top of the ladder since the point
// is understanding, not withholding.
func Dojo() Policy {
	return Policy{
		Name: NameDojo,
		Timer: Timer{
			Enabled:  false,
			CountsUp: false,
		},
		Hints: HintPolicy{
			Cheap:      true,
			FlagIfUsed: false,
			MaxLevel:   4,
		},
		Coverage: TestCoverage{
			IncludeEdgeCases:  true,
			IncludeStressSize: false,
		},
	}
}
