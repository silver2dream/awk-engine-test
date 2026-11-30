package rally

// ServeSide returns the court side for the next serve in a game.
// It returns "deuce" after an even number of points and "ad" after an odd number.
func ServeSide(pointsPlayed int) string {
	if pointsPlayed%2 == 0 {
		return "deuce"
	}
	return "ad"
}
