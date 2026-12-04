package rally

// ChallengesLeft returns the number of line-call challenges a player has left
// in a set. The allowance is three, or four in a tiebreak. Negative usage counts
// as zero, and an exhausted allowance returns zero.
func ChallengesLeft(used int, tiebreak bool) int {
	const (
		setLimit      = 3
		tiebreakLimit = 4
	)
	limit := setLimit
	if tiebreak {
		limit = tiebreakLimit
	}
	return max(0, limit-max(0, used))
}
