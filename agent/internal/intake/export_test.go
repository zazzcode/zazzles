package intake

import "testing"

// LockedMinimumRequest exposes the locked-minimum capture to the strict-check test, which runs
// the command line from outside this package.
func LockedMinimumRequest(t *testing.T) Request {
	t.Helper()
	return lockedMinimumRequest(t)
}

// verifyLockedSelectors checks selectors with no Yarn settings file, as the pnpm and Yarn
// selector tests call it.
func verifyLockedSelectors(ecosystem string, lock []byte, manifests map[string][]byte) error {
	return verifySelectors(ecosystem, lock, manifests, nil)
}
