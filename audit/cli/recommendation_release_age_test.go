package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func readAgeFixture(t *testing.T, ecosystem, toolVersion string, files map[string]string) *releaseAgeDeclaration {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var d copyDeclarations
	project := model.Project{Dir: ".", Ecosystem: ecosystem}
	project.Tool.Name, project.Tool.Version = ecosystem, toolVersion
	d.readReleaseAge(root, project)
	return d.ReleaseAge
}

func TestReadReleaseAge(t *testing.T) {
	workspace := "minimumReleaseAge: 4320\nminimumReleaseAgeExclude:\n  - '@scope/*'\n  - fresh-pkg@1.2.3 || 1.2.4\n"
	got := readAgeFixture(t, "pnpm", "11.0.0", map[string]string{"pnpm-workspace.yaml": workspace})
	if got == nil || got.Minutes != 4320 || got.Source != "pnpm-workspace.yaml" ||
		!slices.Equal(got.Exclude, []string{"@scope/*", "fresh-pkg@1.2.3||1.2.4"}) {
		t.Fatalf("workspace policy: %+v", got)
	}
	if got := readAgeFixture(t, "pnpm", "11.0.0", map[string]string{"pnpm-workspace.yaml": workspace + "  - 'bad name!'\n"}); got == nil || got.Source != "unknown" {
		t.Fatalf("invalid exclusion must hold the policy: %+v", got)
	}
	if got := readAgeFixture(t, "pnpm", "11.0.0", map[string]string{"pnpm-workspace.yaml": "minimumReleaseAge: 0\n"}); got == nil || got.Minutes != 0 {
		t.Fatalf("explicit zero must beat the default: %+v", got)
	}
	if got := readAgeFixture(t, "npm", "11.10.0", map[string]string{".npmrc": "# c\nmin-release-age=3\n"}); got == nil || got.Minutes != 4320 || got.Source != ".npmrc" {
		t.Fatalf("npm days: %+v", got)
	}
	if got := readAgeFixture(t, "pnpm", "10.20.0", map[string]string{".npmrc": "minimum-release-age=60\n"}); got == nil || got.Minutes != 60 {
		t.Fatalf("pnpm 10 npmrc: %+v", got)
	}
	if got := readAgeFixture(t, "npm", "11.0.0", nil); got != nil {
		t.Fatalf("npm default must be none: %+v", got)
	}
}

func TestReadReleaseAgePNPMDefaults(t *testing.T) {
	if got := readAgeFixture(t, "pnpm", "11.1.0", nil); got == nil || got.Minutes != 1440 || got.Source != "pnpm-11-default" {
		t.Fatalf("tool 11: %+v", got)
	}
	if got := readAgeFixture(t, "pnpm", "10.9.0", nil); got != nil {
		t.Fatalf("pnpm 10 has no default: %+v", got)
	}
	// The pinned packageManager wins over the audited tool.
	pin := map[string]string{"package.json": `{"packageManager":"pnpm@11.0.2+sha512.abcd"}`}
	if got := readAgeFixture(t, "pnpm", "10.9.0", pin); got == nil || got.Minutes != 1440 {
		t.Fatalf("pin 11: %+v", got)
	}
	pin = map[string]string{"package.json": `{"packageManager":"pnpm@10.4.0"}`}
	if got := readAgeFixture(t, "pnpm", "11.1.0", pin); got != nil {
		t.Fatalf("pin 10: %+v", got)
	}
	if got := readAgeFixture(t, "pnpm", "", nil); got == nil || got.Source != "unknown" || got.Minutes != 0 {
		t.Fatalf("unknown version: %+v", got)
	}
}

func TestLoadCopyDeclarationsReleaseAge(t *testing.T) {
	in := copyDeclarations{PublicRegistry: true, ReleaseAge: &releaseAgeDeclaration{Minutes: 1440, Source: "pnpm-11-default", Exclude: []string{"a@1.0.0||1.0.1"}}}
	data, _ := json.Marshal(in)
	out, ok := loadCopyDeclarations(data)
	if !ok || out.ReleaseAge == nil || out.ReleaseAge.Minutes != 1440 || out.ReleaseAge.Exclude[0] != "a@1.0.0||1.0.1" {
		t.Fatalf("round trip: %v %+v", ok, out.ReleaseAge)
	}
	for _, bad := range []string{
		`{"public_registry":true,"release_age":{"minutes":-1,"source":".npmrc"}}`,
		`{"public_registry":true,"release_age":{"minutes":5,"source":"elsewhere"}}`,
		`{"public_registry":true,"release_age":{"minutes":5,"source":"unknown"}}`,
		`{"public_registry":true,"release_age":{"minutes":5,"source":".npmrc","exclude":["no good"]}}`,
		`{"public_registry":true,"release_age":{"minutes":5,"source":".npmrc","extra":1}}`,
	} {
		if _, ok := loadCopyDeclarations([]byte(bad)); ok {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestEffectiveReleaseAge(t *testing.T) {
	pnpm11 := &releaseAgeDeclaration{Minutes: 1440, Source: "pnpm-11-default"}
	for name, tc := range map[string]struct {
		manager *releaseAgeDeclaration
		floor   int
		minutes int
		source  string
	}{
		"floor alone":            {nil, 1440, 1440, "zazzles-floor"},
		"floor 0, manager holds": {pnpm11, 0, 1440, "pnpm-11-default"},
		"manager larger":         {&releaseAgeDeclaration{Minutes: 4320, Source: ".npmrc"}, 1440, 4320, ".npmrc"},
		"floor larger":           {&releaseAgeDeclaration{Minutes: 60, Source: ".npmrc"}, 1440, 1440, "zazzles-floor"},
		"nothing":                {nil, 0, 0, "zazzles-floor"},
	} {
		got := effectiveReleaseAge(tc.manager, tc.floor)
		if got.Minutes != tc.minutes || got.Source != tc.source || got.Floor != tc.floor {
			t.Fatalf("%s: %+v", name, got)
		}
	}
}

func TestReplayUsesSavedReleaseAgeFloor(t *testing.T) {
	for saved, want := range map[string]time.Duration{"72h0m0s": 72 * time.Hour, "0s": 0, "": 0} {
		yes := true
		b := bundle{Raw: map[string][]byte{legacyCandidateInputsPath: []byte(`{"schema":"zazzles.audit.candidate-inputs/v1","packages":{},"artifacts":{}}`)}}
		b.Manifest.CandidateInputs = &model.File{Path: legacyCandidateInputsPath}
		b.Manifest.CandidateEvaluationVersion = new(recommendationEvaluator)
		b.Manifest.CandidateAssessedAt = "2026-06-10T12:00:00Z"
		b.Manifest.Run = &model.RunRecord{Options: &model.RunOptions{AdvisoryOptions: model.AdvisoryOptions{
			Sources: []string{"osv"}, MaxAge: "24h0m0s", RemediationFacts: &yes, MinReleaseAge: saved}}}
		if err := b.restoreCandidateInputs(); err != nil {
			t.Fatal(err)
		}
		if b.candidates.floor != want {
			t.Fatalf("saved %q: floor %v, want %v", saved, b.candidates.floor, want)
		}
	}
}

// pnpm 11 applies workspace exclusions to its default minimum as well.
func TestReadReleaseAgePNPMDefaultKeepsExclusions(t *testing.T) {
	got := readAgeFixture(t, "pnpm", "11.2.0", map[string]string{"pnpm-workspace.yaml": "minimumReleaseAgeExclude:\n  - '@scope/*'\n"})
	if got == nil || got.Minutes != 1440 || got.Source != "pnpm-11-default" || !slices.Equal(got.Exclude, []string{"@scope/*"}) {
		t.Fatalf("default with exclusions: %+v", got)
	}
}

// The floor is applied in whole minutes, so a value with seconds is refused.
func TestMinReleaseAgeWholeMinutes(t *testing.T) {
	for _, tc := range []struct {
		floor time.Duration
		want  bool
	}{{0, true}, {time.Minute, true}, {72 * time.Hour, true}, {30 * time.Second, false}, {90 * time.Second, false}} {
		flags := enrichmentFlags{minReleaseAge: tc.floor, sources: "osv"}
		if got := flags.validate(io.Discard); got != tc.want {
			t.Errorf("validate(%s) = %v, want %v", tc.floor, got, tc.want)
		}
	}
}
