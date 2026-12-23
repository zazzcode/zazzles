package digest

import (
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/registrystub"
)

// The local registry stub of the template checks, under the names this package's checks use.
type (
	stubRegistry = registrystub.Registry
	stubRelease  = registrystub.Release
)

func newStubRegistry(t *testing.T) *stubRegistry { return registrystub.New(t) }

func npmSettings(t *testing.T, home, registry, proxy string) []string {
	return registrystub.NPMSettings(t, home, registry, proxy)
}

func isolated(t *testing.T, home string, r *stubRegistry) []string {
	return registrystub.Isolated(t, home, r)
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	return registrystub.Read(t, path)
}
