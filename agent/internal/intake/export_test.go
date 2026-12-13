package intake

import "testing"

// LockedMinimumRequest exposes the locked-minimum capture to the strict-check test, which runs
// the command line from outside this package.
func LockedMinimumRequest(t *testing.T) Request {
	t.Helper()
	return lockedMinimumRequest(t)
}
