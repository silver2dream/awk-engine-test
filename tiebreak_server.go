package rally

// TiebreakServer returns "first" or "second" for the next point of a tiebreak.
// The first player serves the opening point, then players alternate every two points.
// It returns an empty string for a negative number of points played.
func TiebreakServer(pointsPlayed int) string {
	if pointsPlayed < 0 {
		return ""
	}

	switch pointsPlayed % 4 {
	case 1, 2:
		return "second"
	default:
		return "first"
	}
}
