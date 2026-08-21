package mode

import "time"

// Arena is the full timed game: no coaching crutch by default, wide
// auto-generated test coverage (including stress-size ramp inputs), and
// every hint used gets flagged so a clean solve is distinguishable from a
// hinted one. Closest thing to real interview conditions.
func Arena() Policy {
	return Policy{
		Name: NameArena,
		Timer: Timer{
			Enabled:  true,
			CountsUp: false,
			Duration: 45 * time.Minute,
		},
		Hints: HintPolicy{
			Cheap:      false,
			FlagIfUsed: true,
			MaxLevel:   4,
		},
		Coverage: TestCoverage{
			IncludeEdgeCases:  true,
			IncludeStressSize: true,
		},
	}
}
