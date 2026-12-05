package rally

// ServiceWinner reports whether the serve landed in, the receiver touched the
// ball, and the return failed to land in.
func ServiceWinner(serveIn, returnTouched, returnIn bool) bool {
	return serveIn && returnTouched && !returnIn
}
