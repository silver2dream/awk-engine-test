package rally

// TiebreakGame reports whether the next game is a tiebreak at a set score of 6-6.
func TiebreakGame(gamesA, gamesB int) bool {
	return gamesA == 6 && gamesB == 6
}
