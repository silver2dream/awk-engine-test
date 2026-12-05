package rally

// ServeOutcome returns the first successful serve's label, or "double fault"
// if both serves are out.
func ServeOutcome(firstIn, secondIn bool) string {
	if firstIn {
		return "first serve"
	}
	if secondIn {
		return "second serve"
	}
	return "double fault"
}
