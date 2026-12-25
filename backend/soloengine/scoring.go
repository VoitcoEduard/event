package soloengine

import "math"

// StandardPoints calculates base points (halved on hint) plus a linear streak bonus capped at +100.
// Streak is the updated post-answer streak (>= 1 for a correct answer).
func StandardPoints(base, streak int, hintUsed bool) (total int, streakBonus int) {
	effectiveBase := base
	if hintUsed {
		effectiveBase = int(math.Round(float64(base) * 0.5))
	}
	if streak >= 2 {
		steps := streak - 1
		if steps > 4 {
			steps = 4
		}
		streakBonus = 25 * steps
	}
	return effectiveBase + streakBonus, streakBonus
}

// MultiplierPoints calculates base * min(1.0 + preStreak*step, maxMult), rounded to nearest integer.
func MultiplierPoints(base, preStreak int, step, maxMult float64) int {
	if preStreak < 0 {
		preStreak = 0
	}
	mult := 1.0 + float64(preStreak)*step
	if mult > maxMult {
		mult = maxMult
	}
	return int(math.Round(float64(base) * mult))
}
