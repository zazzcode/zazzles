package pipaudit

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestPipAuditReader(t *testing.T) {
	const root = "../../../testdata/pip-audit"
	for _, test := range []struct {
		file      string
		libraries int
		skipped   bool
	}{
		{"threatbyte/audit.json", 4, false},
		{"outputs/clean.json", 0, false},
		{"outputs/no-fix.json", 1, false},
		{"outputs/skipped.json", 1, true},
	} {
		t.Run(test.file, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(root, test.file))
			if err != nil {
				t.Fatal(err)
			}
			rows, err := Read(raw, "dev")
			if (err != nil) != test.skipped || len(rows) != test.libraries {
				t.Fatalf("rows=%d error=%v", len(rows), err)
			}
			if len(rows) == 0 {
				return
			}
			flask := rows[0]
			if flask.Name != "flask" || flask.Version != "2.2.5" || flask.Scope != "dev" || len(flask.Advisories) == 0 {
				t.Fatalf("Flask: %+v", flask)
			}
			var ids []string
			for _, a := range flask.Advisories {
				ids = append(ids, a.IDs...)
				if a.Severity != "unknown" || a.Title != "" {
					t.Fatalf("advisory: %+v", a)
				}
			}
			for _, prefix := range []string{"CVE-", "GHSA-", "PYSEC-"} {
				if !slices.ContainsFunc(ids, func(id string) bool { return strings.HasPrefix(id, prefix) }) {
					t.Errorf("no %s alias in %v", prefix, ids)
				}
			}
			if test.file == "threatbyte/audit.json" && !slices.ContainsFunc(rows, func(row model.Library) bool { return row.Name == "pyjwt" && len(row.Advisories) > 1 }) {
				t.Error("missing distinct advisories on one package")
			}
			if test.file == "outputs/no-fix.json" && (flask.Fix.Available || len(flask.Fix.Unresolved) == 0) {
				t.Errorf("missing unresolved advisory: %+v", flask.Fix)
			}
		})
	}
	for _, raw := range []string{"[]", "{}", `{"dependencies":null}`, `{"dependencies":[{"name":"flask","version":"2.2.5"}]}`} {
		if _, err := Read([]byte(raw), "prod"); err == nil {
			t.Errorf("accepted malformed report %s", raw)
		}
	}
}

// TestReported: a report names what it audited by release and what it skipped by name.
func TestReported(t *testing.T) {
	audited, skipped, ok := Reported([]byte(`{"dependencies":[{"name":"Zz_Two","version":"1.0","vulns":[]},{"name":"zz-private","skip_reason":"not found on PyPI"}]}`))
	if !ok || len(audited) != 1 || !audited[ReleaseKey("zz-two", "1.0.0")] || len(skipped) != 1 || !skipped["zz-private"] {
		t.Errorf("readable %v; audited %v, skipped %v", ok, audited, skipped)
	}
	if _, _, ok := Reported([]byte(`{}`)); ok {
		t.Error("a report without dependencies was read")
	}
}
