package reference

// withinBudget checks measured TCP Mbps in both directions against the agreed synthetic limits.
func withinBudget(path string, a, b float64) bool {
	switch path {
	case "wan1":
		return a >= 900 && a <= 1100 && b >= 900 && b <= 1100
	case "wan2":
		return a >= 90 && a <= 110 && b >= 90 && b <= 110
	default:
		return false
	}
}
