package rally

// TiebreakAt is the number of games each player must win to trigger a tiebreak.
const TiebreakAt = 6

// TiebreakGame reports whether the next game is a tiebreak at a set score of 6-6.
func TiebreakGame(gamesA, gamesB int) bool {
	return gamesA == TiebreakAt && gamesB == TiebreakAt
}
