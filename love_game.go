package rally

// LoveGame reports whether a finished game was won to love: one player has
// 4 points and the other has none. Negative points return false.
func LoveGame(a, b int) bool {
	return (a == 4 && b == 0) || (a == 0 && b == 4)
}
