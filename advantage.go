package rally

// Advantage is an alias for Deuce. It returns "deuce" for a tie or
// "advantage first" or "advantage second" for a one-point lead once both
// players have at least three points. For all other scores it returns "".
func Advantage(a, b int) string {
	return Deuce(a, b)
}
