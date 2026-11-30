package osvscanner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestOSVScannerReader(t *testing.T) {
	const root = "../../../testdata/osv-scanner"
	for _, test := range []struct{ folder, file, name, scope string }{
		{"uv", "uv.lock", "protobuf", "prod"},
		{"poetry", "poetry.lock", "protobuf", "prod"},
		{"pipenv-findings", "Pipfile.lock", "requests", "dev"},
		{"pdm", "pdm.lock", "", "prod"},
		{"pylock", "pylock.toml", "requests", "prod"},
	} {
		t.Run(test.folder, func(t *testing.T) {
			load := func(name string) []byte {
				t.Helper()
				b, err := os.ReadFile(filepath.Join(root, test.folder, name))
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			rows, err := Read(load("audit.json"), load(test.file), test.file)
			if err != nil {
				t.Fatal(err)
			}
			if test.name == "" {
				if len(rows) != 0 {
					t.Fatalf("expected a clean lockfile, got %v", rows)
				}
				return
			}
			for _, row := range rows {
				if row.Scope != test.scope {
					t.Fatalf("scope: %+v", row)
				}
				if row.Name != test.name {
					continue
				}
				if row.Version == "" || !row.Fix.Available || row.Fix.Target == "" ||
					!slices.ContainsFunc(row.Advisories, func(a model.Advisory) bool {
						return len(a.IDs) > 1 && strings.HasPrefix(a.IDs[0], "CVE-")
					}) {
					t.Fatalf("missing captured fix or aliases: %+v", row)
				}
				return
			}
			t.Fatalf("no %s in %v", test.name, rows)
		})
	}
}

func TestOSVScannerReaderNoFix(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/osv-scanner/outputs/no-fix.json")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Read(raw, nil, "uv.lock")
	if err != nil || len(rows) != 1 {
		t.Fatalf("read open affected interval: %d rows, %v", len(rows), err)
	}
	if rows[0].Fix.Available || len(rows[0].Fix.Unresolved) != 1 {
		t.Fatalf("open interval offers no exact fixed release: %+v", rows[0].Fix)
	}
}
