package mode

import "time"

// Blitz is the quick, hint-forward chess-puzzle-style mode. Timer runs for
// pace/streak purposes, not punishment; hints are cheap since the point is
// speed and pattern recognition, not a clean-solve badge. Good for daily
// warm-ups.
func Blitz() Policy {
	return Policy{
		Name: NameBlitz,
		Timer: Timer{
			Enabled:  true,
			CountsUp: false,
			Duration: 10 * time.Minute,
		},
		Hints: HintPolicy{
			Cheap:      true,
			FlagIfUsed: false,
			MaxLevel:   4,
		},
		Coverage: TestCoverage{
			IncludeEdgeCases:  false,
			IncludeStressSize: false,
		},
	}
}
