package pnpm

import (
	"os"
	"testing"
)

func TestPNPMInventory(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/pnpm/vuln-nextjs/pnpm-lock.yaml")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Inventory(data, []string{".", "targets/react2shell"}, "all")
	if err != nil {
		t.Fatal(err)
	}
	versions := map[string]bool{}
	var nonAdvisory bool
	for _, p := range rows {
		if p.Name == "next" && p.Direct && !p.Public {
			versions[p.Version] = true
		}
		if p.Name == "mongodb" && p.Direct && p.Version == "7.9.1" {
			nonAdvisory = true
		}
	}
	if len(rows) < 100 || !versions["13.4.19"] || !versions["15.0.4"] || !nonAdvisory {
		t.Fatalf("incomplete workspace inventory: %d records, Next.js versions %v, MongoDB %v", len(rows), versions, nonAdvisory)
	}
}

func TestPNPMInventoryRequiresPublicOrigin(t *testing.T) {
	data := []byte(`lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      example: {specifier: 1.0.0, version: 1.0.0}
      unknown: {specifier: 1.0.0, version: 1.0.0}
packages:
  example@1.0.0:
    resolution: {tarball: 'https://registry.npmjs.org/example/-/example-1.0.0.tgz'}
  unknown@1.0.0:
    resolution: {integrity: 'sha512-example'}
snapshots:
  example@1.0.0: {}
  unknown@1.0.0: {}
time:
  unknown@1.0.0: '2020-01-01T00:00:00Z'
`)
	rows, err := Inventory(data, []string{"."}, "all")
	if err != nil || len(rows) != 2 || !rows[0].Public || rows[1].Public || rows[1].Published == "" {
		t.Fatalf("explicit and indeterminate provenance not distinguished: %+v, %v", rows, err)
	}
}
