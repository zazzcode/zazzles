package analysis

// SameCallPath reports whether two call paths (CandidateUse.CallPath) hold the
// same calls in the same order. Two records of one operation in one entry are
// different invocations when their call paths differ.
func SameCallPath(a, b []Evidence) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Span != b[i].Span {
			return false
		}
	}
	return true
}
