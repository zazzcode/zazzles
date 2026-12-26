package analysis

import "strconv"

// CallPathKey is the identity of a call path (CandidateUse.CallPath): the places
// of its calls, in order. It is empty for an operation that no call leads to.
func CallPathKey(path []Evidence) string {
	key := ""
	for _, call := range path {
		key += "|" + call.Span.File + ":" + strconv.Itoa(call.Span.StartByte) + ":" + strconv.Itoa(call.Span.EndByte)
	}
	return key
}

// SameCallPath reports whether two call paths hold the same calls in the same
// order. Two records of one operation in one entry are different invocations when
// their call paths differ.
func SameCallPath(a, b []Evidence) bool { return CallPathKey(a) == CallPathKey(b) }
