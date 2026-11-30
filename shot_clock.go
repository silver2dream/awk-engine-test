package rally

// ShotClock returns "time violation" when the server takes more than 25 seconds
// between points and "in time" otherwise.
func ShotClock(seconds int) string {
	const limitSeconds = 25
	if seconds > limitSeconds {
		return "time violation"
	}
	return "in time"
}
