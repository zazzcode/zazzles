package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCycloneDXBundle(t *testing.T) {
	dir := t.TempDir()
	target, env := recommendationFixture(t, dir)
	out := filepath.Join(dir, "out")
	recommendationRun(t, env, target, out)
	file := filepath.Join(out, "sbom.cdx.json")
	initial := get(t, file)
	var doc struct {
		BomFormat, SpecVersion string
		Components             []struct{ Name, Version, PURL string }
	}
	if err := json.Unmarshal(initial, &doc); err != nil || doc.BomFormat != "CycloneDX" || doc.SpecVersion != "1.7" || len(doc.Components) < 2 {
		t.Fatalf("invalid inventory %v, %+v", err, doc)
	}
	for _, component := range doc.Components {
		if component.PURL == "" || component.Version == "" {
			t.Fatalf("missing identity %+v", component)
		}
	}
	if bytes.Contains(initial, []byte(dir)) {
		t.Fatal("absolute target path in inventory")
	}
	env.packageTransport = failingTransport(t)
	env.advisoryTransport = failingTransport(t)
	put(t, file, []byte("stale"))
	expect(t, 0, env, "report", "--out", out)
	if !bytes.Equal(get(t, file), initial) {
		t.Fatal("regeneration changed inventory")
	}
	replay := filepath.Join(dir, "replay")
	expect(t, 0, env, "ingest", "--raw", out, "--out", replay)
	if !bytes.Equal(get(t, filepath.Join(replay, "sbom.cdx.json")), initial) {
		t.Fatal("replay changed inventory")
	}
	only := filepath.Join(dir, "only")
	put(t, filepath.Join(only, "findings.json"), get(t, filepath.Join(out, "findings.json")))
	put(t, filepath.Join(only, "sbom.cdx.json"), initial)
	expect(t, 0, env, "report", "--out", only)
	if _, err := os.Stat(filepath.Join(only, "sbom.cdx.json")); !os.IsNotExist(err) {
		t.Fatal("stale inventory survived a findings-only report")
	}
}
