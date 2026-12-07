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

func TestInventoryTreatsOmittedResolvedAsDefaultRegistry(t *testing.T) {
	lock := []byte(`{"lockfileVersion":3,"packages":{
		"": {"dependencies":{"plain":"^1.0.0","private":"^1.0.0","owner":"^1.0.0","fromgit":"github:o/fromgit"}},
		"node_modules/plain":{"version":"1.0.0"},
		"node_modules/private":{"version":"1.0.0","resolved":"https://private.invalid/private/-/private-1.0.0.tgz"},
		"node_modules/owner":{"version":"1.0.0","bundleDependencies":["inner"]},
		"node_modules/owner/node_modules/inner":{"version":"1.0.0","inBundle":true},
		"node_modules/fromgit":{"version":"git+ssh://git@github.com/o/fromgit.git#abc","resolved":"git+ssh://git@github.com/o/fromgit.git#abc"}
	}}`)
	rows, err := Inventory(lock, []string{"."}, "all")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"plain": true, "private": false, "owner": true, "inner": false}
	if len(rows) != len(want) {
		t.Fatalf("rows %+v", rows)
	}
	for _, row := range rows {
		if row.Public != want[row.Name] {
			t.Errorf("%s: public %v, want %v (an entry without resolved installs from the configured default registry; bundled and private copies do not)", row.Name, row.Public, want[row.Name])
		}
	}
	graph, err := CopyGraph(lock, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	for location, public := range map[string]bool{"node_modules/plain": true, "node_modules/private": false, "node_modules/owner/node_modules/inner": false} {
		if graph.Nodes[location].Public != public {
			t.Errorf("copy %s: public %v, want %v", location, graph.Nodes[location].Public, public)
		}
	}
}
