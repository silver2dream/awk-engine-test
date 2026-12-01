package rally

// Advantage returns the umpire's deuce or advantage call for the first and
// second players' point totals. Once both have at least three points, a tie
// returns "deuce" and a one-point lead returns "advantage first" or
// "advantage second". It returns an empty string for all other scores.
// Use [GameScore] for the full game call.
func Advantage(a, b int) string {
	return Deuce(a, b)
}
