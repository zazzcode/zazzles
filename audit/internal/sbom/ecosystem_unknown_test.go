package sbom

import (
	"bytes"
	"strings"
	"testing"
)

// A lockfile without a reader is unavailable, not a project without packages.
func TestUnknownEcosystemIsRefused(t *testing.T) {
	lock := []byte(`{"lockfileVersion":3,"packages":{"":{},"node_modules/left":{"version":"1.0.0"}}}`)
	for _, ecosystem := range []string{"zz-unknown", ""} {
		in := Input{Project: ".", Ecosystem: ecosystem, Source: "lock", Data: lock}
		if packages, gaps, err := Inventory(in, "all"); err == nil || packages != nil || gaps != nil {
			t.Errorf("%q: packages %v, gaps %v, error %v", ecosystem, packages, gaps, err)
		}
		var out bytes.Buffer
		if err := Write(&out, "app", "", "all", []Input{in}); err != nil || !strings.Contains(out.String(), "lock · unavailable") {
			t.Errorf("%q: %v\n%s", ecosystem, err, out.String())
		}
	}
	if packages, _, err := Inventory(Input{Project: ".", Ecosystem: "npm", Members: []string{"."}, Data: lock}, "all"); err != nil || len(packages) != 1 {
		t.Errorf("npm: packages %v, error %v", packages, err)
	}
}
