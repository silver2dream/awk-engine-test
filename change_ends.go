package rally

// ChangeEnds reports whether players change ends after the given number of games in a set.
// It returns true after odd-numbered games and false for zero or negative counts.
func ChangeEnds(gamesPlayed int) bool {
	return gamesPlayed%2 == 1
}

// GamesToChange is how many more games are played before players next
// change ends: one after an even number of games, two after an odd one.
func GamesToChange(gamesPlayed int) int {
	if ChangeEnds(gamesPlayed) {
		return 2
	}
	return 1
}
