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
		if p.Name == "next" && p.Direct && p.Public {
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

func TestPNPMInventoryRequiresRegistryOrigin(t *testing.T) {
	data := []byte(`lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      example: {specifier: 1.0.0, version: 1.0.0}
      plain: {specifier: 1.0.0, version: 1.0.0}
      private: {specifier: 1.0.0, version: 1.0.0}
      fromgit: {specifier: github:owner/fromgit, version: 1.0.0}
      local: {specifier: file:local, version: 1.0.0}
      bare: {specifier: 1.0.0, version: 1.0.0}
packages:
  example@1.0.0:
    resolution: {tarball: 'https://registry.npmjs.org/example/-/example-1.0.0.tgz'}
  plain@1.0.0:
    resolution: {integrity: 'sha512-example'}
  private@1.0.0:
    resolution: {integrity: 'sha512-example', tarball: 'https://registry.example.test/private/-/private-1.0.0.tgz'}
  fromgit@1.0.0:
    resolution: {type: git, repo: 'https://github.com/owner/fromgit', commit: abc}
  local@1.0.0:
    resolution: {type: directory, directory: local}
  bare@1.0.0:
    resolution: {}
snapshots:
  example@1.0.0: {}
  plain@1.0.0: {}
  private@1.0.0: {}
  fromgit@1.0.0: {}
  local@1.0.0: {}
  bare@1.0.0: {}
time:
  plain@1.0.0: '2020-01-01T00:00:00Z'
`)
	rows, err := Inventory(data, []string{"."}, "all")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"example": true, "plain": true, "private": false, "fromgit": false, "local": false, "bare": false}
	for _, row := range rows {
		if expected, ok := want[row.Name]; !ok || row.Public != expected {
			t.Errorf("%s: public %v, want %v (an integrity-only entry names the configured default registry; other sources are not registry copies)", row.Name, row.Public, expected)
		}
		if row.Name == "plain" && row.Published == "" {
			t.Errorf("plain lost its publication time: %+v", row)
		}
	}
}
