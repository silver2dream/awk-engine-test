package rally

// ServeSpeedClass returns the class of a serve measured in kilometres per hour.
// Negative speeds return "invalid".
func ServeSpeedClass(kmh int) string {
	switch {
	case kmh < 0:
		return "invalid"
	case kmh < 140:
		return "slow"
	case kmh < 180:
		return "medium"
	case kmh < 220:
		return "fast"
	default:
		return "cannon"
	}
}
