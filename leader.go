package rally

// Leader returns the umpire's call for the server's (a) and receiver's (b) point totals.
// It returns "server" or "receiver" for a lead, "level" for a tie,
// and an empty string if either total is negative.
func Leader(a, b int) string {
	switch {
	case a < 0 || b < 0:
		return ""
	case a > b:
		return "server"
	case b > a:
		return "receiver"
	default:
		return "level"
	}
}
