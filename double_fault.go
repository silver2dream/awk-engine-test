package rally

// FaultsForDoubleFault is the number of consecutive service faults that cost the server the point.
const FaultsForDoubleFault = 2

// DoubleFault reports whether the server has lost the point after serving at least two consecutive faults.
func DoubleFault(faults int) bool {
	return faults >= FaultsForDoubleFault
}
