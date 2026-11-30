package rally

const (
	// FirstBallChange is the number of games played before the first ball change.
	FirstBallChange = 7
	// BallChangeEvery is the number of games between ball changes.
	BallChangeEvery = 9
)

// BallChange reports whether new balls come into play after the given number of games in a match.
func BallChange(gamesPlayed int) bool {
	return gamesPlayed >= FirstBallChange && (gamesPlayed-FirstBallChange)%BallChangeEvery == 0
}
