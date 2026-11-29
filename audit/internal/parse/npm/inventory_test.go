package npm

import "testing"

func TestInventoryPreservesPerVersionProvenance(t *testing.T) {
	lock := []byte(`{"lockfileVersion":3,"packages":{
		"": {"dependencies":{"example":"^1.0.0"}},
		"node_modules/example":{"version":"1.0.0","resolved":"https://registry.npmjs.org/example/-/example-1.0.0.tgz"},
		"node_modules/a/node_modules/example":{"version":"1.0.0"},
		"node_modules/b/node_modules/example":{"version":"2.0.0","resolved":"https://private.invalid/example/-/example-2.0.0.tgz"}
	}}`)
	rows, err := Inventory(lock, []string{"."}, "all")
	if err != nil || len(rows) != 2 || !rows[0].Public || rows[1].Public || !rows[0].Direct {
		t.Fatalf("per-version registry evidence: %+v, %v", rows, err)
	}
}
