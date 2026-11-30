package rally

// ChangeEnds reports whether players change ends after the given number of games in a set.
// It returns true after odd-numbered games and false for zero or negative counts.
func ChangeEnds(gamesPlayed int) bool {
	return gamesPlayed%2 == 1
}
