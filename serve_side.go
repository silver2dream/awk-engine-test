package rally

// ServeSide returns the court side for the next serve in a game.
// It returns "deuce" after an even number of points and "ad" after an odd number.
func ServeSide(pointsPlayed int) string {
	if pointsPlayed%2 == 0 {
		return "deuce"
	}
	return "ad"
}

// IsAdSide reports whether the next serve of a game is from the ad court:
// after an odd number of points played.
func IsAdSide(pointsPlayed int) bool {
	return ServeSide(pointsPlayed) == "ad"
}

// IsDeuceSide reports whether the next serve in a game is from the deuce court.
func IsDeuceSide(pointsPlayed int) bool {
	return ServeSide(pointsPlayed) == "deuce"
}
