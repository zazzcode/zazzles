package platform

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

var compatibilityDate = time.Date(2026, time.December, 5, 12, 0, 0, 0, time.UTC)

func TestMongoServiceLifecycle(t *testing.T) {
	images := []model.PlatformImage{
		{ID: "ci", Repository: "docker.io/library/mongo", Tag: "4.0", Environment: "ci"},
		{ID: "live", Repository: "docker.io/library/mongo", Tag: "8.0.12-noble", Environment: "production"},
		{ID: "floating", Repository: "mongo", Tag: "latest", Environment: "local"},
		{ID: "major", Repository: "mongo", Tag: "8"},
		{ID: "other", Repository: "other.example/library/mongo", Tag: "4.0"},
	}
	rows, _ := Evaluate(images, nil, nil, nil, nil, compatibilityDate)
	if len(rows) != 4 {
		t.Fatalf("expected four recognized declarations, got %+v", rows)
	}
	want := map[string]string{"ci": "end-of-life", "live": "supported", "floating": "unknown", "major": "unknown"}
	for _, row := range rows {
		if row.Status != want[row.ImageID] {
			t.Errorf("%s has status %s", row.ImageID, row.Status)
		}
		if row.ImageID == "ci" && (row.EndOfLife != "2022-04-30" || row.Source == "" || row.Checked != "2026-12-05") {
			t.Errorf("missing dated vendor evidence: %+v", row)
		}
		if row.ImageID == "live" && row.Version != "8.0.12" {
			t.Errorf("release tag did not preserve patch: %+v", row)
		}
	}
	rows, _ = Evaluate(images[:1], nil, nil, nil, nil, compatibilityDate.AddDate(1, 0, 0))
	if rows[0].Status != "unknown" || rows[0].Reason != "lifecycle_evidence_stale" || rows[0].EndOfLife == "" {
		t.Fatalf("stale snapshot did not retain date without claiming current status: %+v", rows[0])
	}
	if len(CompatibilityDataSHA256()) != 64 {
		t.Fatal("vendor projection has no digest")
	}
}

func TestDriverCompatibility(t *testing.T) {
	images := []model.PlatformImage{
		{ID: "ci-mongo", Repository: "mongo", Tag: "4.0", Environment: "ci"},
		{ID: "dev-mongo", Repository: "mongo", Tag: "8.0", Environment: "development"},
	}
	driver := model.PlatformDriver{
		Project: ".", Ecosystem: "npm", Product: "mongodb", Package: "mongodb",
		Version: "2.2.36", Runtime: "nodejs", RuntimeVersion: "18.20.0",
	}
	projects := []model.Project{
		{Dir: ".", Ecosystem: "npm", Libraries: []model.Library{
			{Name: "mongodb", Version: "2.2.36", Fix: model.Fix{Package: "mongodb", Target: "7.10.0"}},
			{Name: "bson", Version: "1.0.9", Paths: []model.Path{{Chain: []string{"mongodb", "bson"}}},
				Fix: model.Fix{Package: "mongodb", Target: "7.10.0"}},
		}},
		{Dir: "another-project", Ecosystem: "npm", Libraries: []model.Library{
			{Name: "mongodb", Version: "2.2.36", Fix: model.Fix{Package: "mongodb", Target: "9.9.9"}},
		}},
	}
	groups := []model.CandidateGroupSummary{
		{Project: ".", Ecosystem: "npm", Package: "mongodb", Current: "2.2.36", Target: "7.10.0", Declared: true},
		{Project: ".", Ecosystem: "pnpm", Package: "mongodb", Current: "2.2.36", Target: "9.9.9", Declared: true},
		{Project: ".", Ecosystem: "npm", Package: "mongodb", Current: "2.2.37", Target: "9.9.9", Declared: true},
	}
	_, checks := Evaluate(images, []model.PlatformDriver{driver}, nil, nil, projects, compatibilityDate, groups...)
	if len(checks) != 4 {
		t.Fatalf("wanted two locked and two candidate rows: %+v", checks)
	}
	for _, check := range checks {
		switch {
		case !check.Candidate && (check.DriverVersion != "2.2.36" || check.Status != "unknown"):
			t.Errorf("legacy version should have no unproved compatibility: %+v", check)
		case check.Candidate:
			want := "supported"
			if check.Environment == "ci" {
				want = "incompatible"
			}
			if check.DriverVersion != "7.10.0" || check.Status != want || check.RuntimeStatus != "incompatible" ||
				check.RuntimeBasis != "repository_declaration" || check.Association != "possible" ||
				check.Source == "" || check.RuntimeSource == "" || want == "incompatible" && check.RuntimeSource == check.Source {
				t.Errorf("wrong source-scoped driver result: %+v", check)
			}
		}
	}
	groups[0].Target = "7.5.0"
	_, checks = Evaluate(images, []model.PlatformDriver{driver}, nil, nil, nil, compatibilityDate, groups...)
	if !slices.ContainsFunc(checks, func(check model.PlatformCompatibility) bool {
		return check.Candidate && check.DriverVersion == "7.5.0" && check.Status == "supported" && check.ImageID == "dev-mongo"
	}) {
		t.Fatalf("independently verified candidate missing: %+v", checks)
	}
}

func TestPyMongoCompatibility(t *testing.T) {
	image := model.PlatformImage{ID: "mongo", Repository: "mongo", Tag: "9.0", Environment: "development"}
	driver := model.PlatformDriver{
		Project: ".", Ecosystem: "python", Product: "mongodb", Package: "pymongo",
		Version: "4.17.0", Runtime: "python", RuntimeVersion: "3.11.6",
	}
	_, rows := Evaluate([]model.PlatformImage{image}, []model.PlatformDriver{driver}, nil, nil, nil, compatibilityDate)
	if len(rows) != 1 || rows[0].Status != "partial" || rows[0].RuntimeStatus != "supported" {
		t.Fatalf("wrong PyMongo compatibility: %+v", rows)
	}
	image.Tag, driver.Version, driver.RuntimeVersion = "4.2", "4.19.0", "3.10.2"
	_, rows = Evaluate([]model.PlatformImage{image}, []model.PlatformDriver{driver}, nil, nil, nil, compatibilityDate)
	if rows[0].Status != "incompatible" || rows[0].RuntimeStatus != "incompatible" {
		t.Fatalf("server and runtime cutoff rules were not evaluated: %+v", rows)
	}
}

func TestPHPExtensionEvidence(t *testing.T) {
	images := []model.PlatformImage{
		{ID: "dev", Repository: "mongo", Tag: "4.2", Environment: "development"},
		{ID: "dev-other", Repository: "mongo", Tag: "9.0", Environment: "development"},
		{ID: "ci", Repository: "mongo", Tag: "4.0", Environment: "ci"},
	}
	drivers := []model.PlatformDriver{
		{Project: "app", Ecosystem: "php", Product: "mongodb", Package: "mongodb/mongodb",
			Version: "2.1.0", RuntimeVersion: "8.5.0", RuntimeConstraint: "^8.1", ExtensionConstraint: "^2.1",
			Input: "app/composer.lock"},
		{Project: "app", Ecosystem: "php", Product: "mongodb", Package: "doctrine/mongodb-odm-bundle",
			Version: "5.0.0", Role: "wrapper"},
	}
	connections := []model.PlatformConnection{{Project: "app", Product: "mongodb", Environment: "development", ImageID: "dev"}}
	runtimes := []model.PHPRuntimeEvidence{
		{Project: "app", Environment: "development", PHP: "8.2.2", ExtMongoDB: "2.1.14"},
		{Project: "app", Environment: "ci", PHP: "8.0.0", ExtMongoDB: "1.21.3"},
	}
	_, rows := Evaluate(images, drivers, connections, runtimes, nil, compatibilityDate)
	for _, row := range rows {
		if row.ImageID == "dev-other" {
			t.Fatalf("matched a different database declaration in an environment with linked evidence: %+v", row)
		}
	}
	development := checkIndex(rows, mongoPHP, "dev")
	ci := checkIndex(rows, mongoPHP, "ci")
	wrapper := checkIndex(rows, "doctrine/mongodb-odm-bundle", "dev")
	if development == -1 || ci == -1 || wrapper == -1 || checkIndex(rows, mongoPHPExt, "dev") == -1 {
		t.Fatalf("missing required compatibility rows: %+v", rows)
	}
	d := rows[development]
	if d.Association != "linked" || d.Status != "supported" || d.RuntimeStatus != "supported" ||
		d.RuntimeBasis != "caller_supplied" || d.RuntimeSource != "app/composer.lock" ||
		d.ExtensionStatus != "supported" || d.ExtensionSource != "app/composer.lock" {
		t.Errorf("incorrect linked Composer/runtime evidence: %+v", d)
	}
	c := rows[ci]
	if c.Association != "possible" || c.Status != "incompatible" || c.RuntimeStatus != "incompatible" || c.ExtensionStatus != "incompatible" {
		t.Errorf("CI reused another environment's compatibility: %+v", c)
	}
	if w := rows[wrapper]; w.Status != "unknown" || w.ExtensionStatus != "unknown" {
		t.Errorf("wrapper implied native compatibility: %+v", w)
	}
	_, rows = Evaluate(images, drivers, nil, nil, nil, compatibilityDate)
	d = rows[checkIndex(rows, mongoPHP, "dev")]
	if d.RuntimeStatus != "unknown" || d.ExtensionStatus != "unknown" || d.Status != "supported" {
		t.Errorf("lock or solver evidence implied native version: %+v", d)
	}

	images[0].Tag = "8.0"
	_, rows = Evaluate(images, drivers, connections, runtimes, nil, compatibilityDate)
	d = rows[checkIndex(rows, mongoPHP, "dev")]
	if d.Status != "supported" || !strings.Contains(d.Source, "php-driver-framework=php-driver") {
		t.Errorf("paired library and extension should have joint compatibility with MongoDB 8.0: %+v", d)
	}
	_, rows = Evaluate(images, drivers, connections, nil, nil, compatibilityDate)
	d = rows[checkIndex(rows, mongoPHP, "dev")]
	if d.Status != "unknown" || d.ExtensionStatus != "unknown" {
		t.Errorf("joint compatibility was inferred without extension evidence: %+v", d)
	}
}

func checkIndex(rows []model.PlatformCompatibility, name, imageID string) int {
	return slices.IndexFunc(rows, func(row model.PlatformCompatibility) bool {
		return row.Package == name && row.ImageID == imageID
	})
}

func TestCompatibilityComposerConstraintSemantics(t *testing.T) {
	for _, tc := range []struct{ version, constraint, status string }{
		{"2.4.0", "~2.1", "supported"},
		{"2.4.0", "~2.1.0", "incompatible"},
		{"2.2.0", "^1.21 || ^2.1", "supported"},
		{"2.2.0", ">= 2.1, < 2.5", "supported"},
		{"2.2.0", ">=2.1 <2.2", "incompatible"},
		{"2.2.0", "dev-main", "unknown"},
		{"", "^2.1", "unknown"},
	} {
		if got := composerPair(tc.version, tc.constraint); got != tc.status {
			t.Errorf("%s %s = %s, want %s", tc.version, tc.constraint, got, tc.status)
		}
	}
}
