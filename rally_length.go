package rally

// RallyLength classifies a rally by its shot count.
// It returns an empty string for negative counts.
func RallyLength(shots int) string {
	switch {
	case shots < 0:
		return ""
	case shots < 5:
		return "short rally"
	case shots < 9:
		return "medium rally"
	default:
		return "long rally"
	}
}
