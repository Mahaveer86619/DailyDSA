package execution

// Constraints captures the parsed numeric bounds from a problem statement
// (e.g. "1 <= nums.length <= 10^5"), used to pick a safe, meaningful input
// ramp for empirical complexity fitting.
type Constraints struct {
	MinN, MaxN int
	// TooSmallForFit is true when MaxN is small enough (e.g. <= 20) that
	// timing differences between complexity classes are noise, not signal —
	// see DailyDSA.md Open Questions. Callers should report
	// attempt.ClassUnknown rather than a confident-looking guess.
	TooSmallForFit bool
}

// RampSizes returns the input sizes to run the ramp at, clamped to
// Constraints so the fit stays both meaningful and safe to actually execute.
func (c Constraints) RampSizes(steps int) []int {
	if steps <= 0 || c.TooSmallForFit {
		return nil
	}
	sizes := make([]int, 0, steps)
	lo, hi := c.MinN, c.MaxN
	if lo < 1 {
		lo = 1
	}
	if hi <= lo {
		return []int{lo}
	}
	for i := 0; i < steps; i++ {
		// geometric spacing so the ramp covers small-n and large-n alike
		frac := float64(i) / float64(steps-1)
		size := lo + int(frac*frac*float64(hi-lo))
		sizes = append(sizes, size)
	}
	return sizes
}
