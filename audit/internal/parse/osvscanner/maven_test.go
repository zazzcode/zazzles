package osvscanner

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type mavenRow struct {
	Name, Version, Target string
	Affected              [][]event
	Inside                bool
}

type object = map[string]any

// mavenRecord is an OSV record with one entry for each list of events.
func mavenRecord(id, name string, affected [][]event) object {
	entries := []object{{"package": object{"ecosystem": "Maven", "name": "g:other"},
		"ranges": []object{{"type": "ECOSYSTEM", "events": []object{{"introduced": "0"}, {"fixed": "99"}}}}}}
	for _, events := range affected {
		var list []object
		for _, e := range events {
			for kind, value := range map[string]string{"introduced": e.Introduced, "fixed": e.Fixed, "last_affected": e.LastAffected} {
				if value != "" {
					list = append(list, object{kind: value})
				}
			}
		}
		entries = append(entries, object{"package": object{"ecosystem": "Maven", "name": name}, "ranges": []object{
			{"type": "GIT", "events": []object{{"introduced": "0"}, {"fixed": "0123456789abcdef"}}}, {"type": "ECOSYSTEM", "events": list}}})
	}
	return object{"id": id, "summary": "x", "affected": entries}
}

func scanOf(t *testing.T, source, name, version string, records ...object) []byte {
	t.Helper()
	data, err := json.Marshal(object{"results": []object{{"source": object{"type": source}, "packages": []object{
		{"package": object{"name": name, "version": version, "ecosystem": "Maven"}, "vulnerabilities": records}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func mavenFix(t *testing.T, version string, records ...object) model.Fix {
	t.Helper()
	rows, err := ReadMaven(scanOf(t, "sbom", "g:a", version, records...))
	if err != nil || len(rows) != 1 || len(rows[0].Advisories) != len(records) {
		t.Fatalf("%+v %v", rows, err)
	}
	return model.NodeFix(model.Library{Name: "g:a", Version: version, Advisories: rows[0].Advisories}, model.MavenMatchRange, model.MavenVersions)
}

// The rows are read by the range readers of report and enrich too (TestMavenRangeReadersAgree).
func TestMavenFixTarget(t *testing.T) {
	data, err := os.ReadFile("../../../testdata/maven/ranges.json")
	if err != nil {
		t.Fatal(err)
	}
	// The events use OSV's own names.
	var rows []mavenRow
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) < 10 {
		t.Fatalf("%d rows, %v", len(rows), err)
	}
	for _, row := range rows {
		fix := mavenFix(t, row.Version, mavenRecord("GHSA-aaaa-aaaa-aaaa", "g:a", row.Affected))
		if fix.Target != row.Target || fix.Available != (row.Target != "") || (len(fix.Unresolved) == 0) != (row.Target != "") {
			t.Errorf("%s: %+v, want %q", row.Name, fix, row.Target)
		}
	}
	one := func(events ...event) [][]event { return [][]event{events} }
	first := mavenRecord("GHSA-aaaa-aaaa-aaaa", "g:a", one(event{Introduced: "0"}, event{Fixed: "1.6"}))
	for _, c := range []struct {
		name       string
		second     object
		target     string
		unresolved []string
	}{
		{"the target of the first lies inside the range of the second", mavenRecord("GHSA-bbbb-bbbb-bbbb", "g:a", one(event{Introduced: "0"}, event{Fixed: "1.5"}, event{Introduced: "1.6"}, event{Fixed: "1.6.3"})), "1.6.3", []string{}},
		{"an advisory without a target", mavenRecord("GHSA-bbbb-bbbb-bbbb", "g:a", one(event{Introduced: "0"}, event{LastAffected: "1.4"})), "1.6", []string{"GHSA-bbbb-bbbb-bbbb"}},
	} {
		if fix := mavenFix(t, "1.4", first, c.second); fix.Target != c.target || !slices.Equal(fix.Unresolved, c.unresolved) {
			t.Errorf("%s: %+v", c.name, fix)
		}
	}
}

func TestReadMavenRefuses(t *testing.T) {
	record := mavenRecord("GHSA-aaaa-aaaa-aaaa", "g:a", nil)
	good := scanOf(t, "sbom", "g:a", "1", record)
	if _, err := ReadMaven(good); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string][]byte{
		"no JSON":             []byte("{bad"),
		"a lockfile":          scanOf(t, "lockfile", "g:a", "1", record),
		"a name without :":    scanOf(t, "sbom", "a", "1", record),
		"no version":          scanOf(t, "sbom", "g:a", "", record),
		"another ecosystem":   []byte(strings.ReplaceAll(string(good), "Maven", "npm")),
		"an advisory ID":      scanOf(t, "sbom", "g:a", "1", object{"id": "/etc"}),
		"two results":         []byte(`{"results":[{"source":{"type":"sbom"},"packages":[]},{"source":{"type":"sbom"},"packages":[]}]}`),
		"no list of packages": []byte(`{"results":[{"source":{"type":"sbom"}}]}`),
	} {
		if rows, err := ReadMaven(raw); err == nil {
			t.Errorf("%s: read %+v", name, rows)
		}
	}
	// A Maven scan is no Node or Python lockfile.
	if _, err := ReadNPM(good); err == nil {
		t.Error("the Node reader read it")
	}
}
