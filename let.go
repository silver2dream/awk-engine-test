package rally

// IsLet reports whether a serve touched the net and landed in the service box,
// in which case the serve is replayed.
func IsLet(touchedNet, landedIn bool) bool {
	return touchedNet && landedIn
}
