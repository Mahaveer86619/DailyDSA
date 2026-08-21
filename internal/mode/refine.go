package mode

// Refine is the endgame-study mode: pulls one of the user's own previously
// solved problems back up, shows their historical solution, and asks them
// to improve it — usually by tightening constraints until brute-force stops
// being viable. No timer pressure; the point is brute-force -> optimal.
//
// Selection of which past Attempt to revisit (anything above "best known"
// complexity tier) is the caller's job (problem.Selector / attempt history),
// not this policy — Policy only covers the practice-mechanics side.
func Refine() Policy {
	return Policy{
		Name: NameRefine,
		Timer: Timer{
			Enabled:  false,
			CountsUp: true,
		},
		Hints: HintPolicy{
			Cheap:      false,
			FlagIfUsed: false,
			MaxLevel:   3, // the point is finding the better line yourself
		},
		Coverage: TestCoverage{
			IncludeEdgeCases:  true,
			IncludeStressSize: true, // the whole point is a tightened constraint
		},
	}
}
