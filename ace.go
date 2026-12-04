package rally

// Ace reports whether the serve landed in and the receiver did not touch the ball.
func Ace(serveIn, returnTouched bool) bool {
	return serveIn && !returnTouched
}
