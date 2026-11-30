package rally

// GoldenPoint describes the next point in a no-ad game. At 3-3 it reports the
// receiver's chosen side ("deuce" or "ad"), or just "deciding point" for an
// unsupported choice. At every other score it returns "not a deciding point".
func GoldenPoint(choice string, a, b int) string {
	if !NoAdDeciding(a, b) {
		return "not a deciding point"
	}

	switch choice {
	case "deuce", "ad":
		return "deciding point: receiver on the " + choice + " side"
	default:
		return "deciding point"
	}
}
