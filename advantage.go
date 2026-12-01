package rally

// Advantage returns the deuce or advantage call once both players have at
// least three points. It returns an empty string for all other scores.
func Advantage(a, b int) string {
	return Deuce(a, b)
}
