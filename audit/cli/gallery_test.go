package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	depdigest "github.com/zazzcode/zazzles/audit/internal/digest"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/report"
)

// The public gallery is a curated pair of JSON files per application. It has
// neither the private raw bundle nor the dependency stream. Never use this
// fixture-only reconstruction for an untrusted report command.
func TestAuditPlanningGallery(t *testing.T) {
	parallel(t)
	for _, sample := range []struct {
		name, source                string
		packages, sets, occurrences int
		auditOnly                   bool // no page of the plan is published
	}{
		{"juice-shop", "https://github.com/juice-shop/juice-shop", 91, 271, 350, false},
		{"vuln-nextjs", "https://github.com/zazzcode/vuln-nextjs", 16, 106, 138, false},
		{"vuln-symfony", "https://github.com/zazzcode/vuln-symfony", 30, 146, 146, false},
		{"ThreatByte", "https://github.com/anotherik/ThreatByte", 4, 23, 23, false},
		{"capital", "https://github.com/Checkmarx/capital", 106, 309, 378, false},
		{"Damn-Vulnerable-GraphQL-Application", "https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application", 14, 60, 60, false},
		{"vuln-yarn-berry", "https://github.com/zazzcode/vuln-yarn-berry", 7, 14, 14, false},
		{"vuln-yarn-classic", "https://github.com/zazzcode/vuln-yarn-classic", 6, 13, 13, false},
		{"vulnapp-python", "https://github.com/AquilaX-AI/vulnapp-python", 10, 30, 30, false},
		{"vuln-django-play-plus", "https://github.com/zazzcode/vuln-django-play-plus", 11, 88, 107, false},
		{"DVWA", "https://github.com/digininja/DVWA", 1, 2, 2, true},
		{"python-lockfiles", "", 10, 25, 31, true},
		{"candidate-recommendations", "", 10, 7, 10, true},
	} {
		t.Run(sample.name, func(t *testing.T) {
			dir := filepath.Join("../../docs/samples/dependency-audit", sample.name)
			f, err := loadFindings(dir)
			if err != nil {
				t.Fatal(err)
			}
			if f.Totals == nil || f.Totals.Records != sample.packages || f.Totals.Advisories.Total() != sample.sets || f.Totals.Occurrences.Total() != sample.occurrences {
				t.Fatalf("unexpected source counts %+v", f.Totals)
			}
			companion := reportCompanion(dir, f)
			if companion == nil {
				t.Fatal("missing or altered remediation companion")
			}
			in := bundle{}.digestInputWithoutTrials(f, companion)
			built := depdigest.Build(in)
			if built.Unbalanced != "" {
				t.Fatal(built.Unbalanced)
			}
			if f.Run == nil || f.Run.Options == nil || f.Run.Options.RemediationFacts == nil || !*f.Run.Options.RemediationFacts {
				t.Fatal("sample lacks remediation evaluation")
			}
			completeSampleVersions(t, in, built.Records)
			displayCandidates(&f, in.Candidates)
			// The page of the plan is drawn from its public record alone, and the report leaves the steps to it.
			_, err = os.Stat(filepath.Join(dir, planName))
			if sample.auditOnly != errors.Is(err, fs.ErrNotExist) {
				t.Fatal("record of the plan", err)
			}
			if _, page := os.Stat(filepath.Join(dir, planPageName)); sample.auditOnly != errors.Is(page, fs.ErrNotExist) {
				t.Fatal("page of the plan", page)
			}
			if !sample.auditOnly {
				var plan bytes.Buffer
				stage := t.TempDir()
				record := publishedPlan(t, sample.name)
				put(t, filepath.Join(stage, planName), record)
				if err := planPageOf(record, &plan); err != nil {
					t.Fatal(err)
				}
				// The page names the published plan by its hash, not the copy that this test reads.
				drawn := bytes.ReplaceAll(plan.Bytes(), sha256Text(record), sha256Text(get(t, filepath.Join(dir, planName))))
				sampleFile(t, filepath.Join(dir, planPageName), drawn)
				if f.PlanPage = planPageBeside(f, stage, dir); f.PlanPage == nil {
					t.Fatal("the plan is not of these findings")
				}
			}
			var page bytes.Buffer
			if err := report.WriteHTMLEvidence(&page, f, sample.source, &report.Digest{Header: built.Header, Records: built.Records, Copies: built.Copies}, nil); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(dir, "report.html")
			before, _ := os.ReadFile(file)
			t.Logf("%s %d to %d bytes, %d copies", sample.name, len(before), page.Len(), len(built.Copies))
			sampleFile(t, file, page.Bytes())
		})
	}
}

// sampleFile compares a published page with the page that this build draws, and writes it with -update.
func sampleFile(t *testing.T, file string, want []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(file, want, 0644); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(get(t, file), want) {
		t.Errorf("%s: regenerate the offline planning gallery with -run TestAuditPlanningGallery -update", filepath.Base(file))
	}
}

// yarnSampleCatalog is a Yarn sample's planted ground truth, committed before its capture
// (specification 24, D-5).
type yarnSampleCatalog struct {
	Schema   string `json:"schema"`
	Sample   string `json:"sample"`
	Revision string `json:"revision"`
	Yarn     string `json:"yarn"`
	Project  struct {
		Dir                string                `json:"dir"`
		Workspaces         []string              `json:"workspaces"`
		ReleaseAgeDeclared model.ReleaseAgeValue `json:"release_age_declared"`
		RegistryPublic     bool                  `json:"registry_public"`
		Limits             []string              `json:"limits"`
	} `json:"project"`
	Findings []struct {
		Case       string   `json:"case"`
		Name       string   `json:"name"`
		Version    string   `json:"version"`
		Scope      string   `json:"scope"`
		Direct     bool     `json:"direct"`
		Members    []string `json:"members"`
		Advisories []string `json:"advisories"`
		FixedIn    string   `json:"fixed_in"`
		Action     string   `json:"action"`
	} `json:"findings"`
}

// yarnSampleCopy is the part of a remediation.json copy the catalog is matched on.
type yarnSampleCopy struct {
	Name, Version string
	Members       []struct{ Dir string }
}

// TestYarnSampleCatalogs matches each Yarn sample's published findings and recommendations with
// its catalog by D-5's rule. The action class, registry_public and the Yarn command line are
// capture facts recorded with the run; a finding the catalog does not name is logged.
func TestYarnSampleCatalogs(t *testing.T) {
	parallel(t)
	// The planted cases of each line (D-4): the expected class, scope and directness.
	type plant struct {
		action, scope string
		direct        bool
	}
	plants := map[string]plant{
		"direct-prod":    {"bump", "prod", true},
		"direct-dev":     {"bump", "dev", true},
		"parent-upgrade": {"parent-led", "prod", false},
		"override":       {"override", "prod", false},
		"refresh":        {"refresh-in-range", "prod", false},
		"no-fix":         {"remove-unused", "prod", true},
		"shared":         {"bump", "prod", true},
	}
	for _, sample := range []struct {
		name, yarn string
		cases      []string
	}{
		{"vuln-yarn-berry", "4.19.0", []string{"direct-prod", "direct-dev", "parent-upgrade", "override", "refresh", "no-fix", "shared"}},
		{"vuln-yarn-classic", "1.22.22", []string{"direct-prod", "direct-dev", "parent-upgrade", "override", "no-fix", "shared"}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			dir := filepath.Join("../../docs/samples/dependency-audit", sample.name)
			var catalog yarnSampleCatalog
			dec := json.NewDecoder(bytes.NewReader(get(t, filepath.Join(dir, "expected-findings.json"))))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&catalog); err != nil {
				t.Fatal(err)
			}
			if catalog.Schema != "zazzles.sample.expected-findings/v1" || catalog.Sample != sample.name || catalog.Yarn != sample.yarn ||
				!regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(catalog.Revision) || !catalog.Project.RegistryPublic {
				t.Fatalf("catalog header %+v", catalog)
			}
			var cases []string
			for _, want := range catalog.Findings {
				p, ok := plants[want.Case]
				if !ok || want.Action != p.action || want.Scope != p.scope || want.Direct != p.direct || len(want.Members) == 0 ||
					len(want.Advisories) == 0 || (want.FixedIn == "") != (want.Case == "no-fix") || (want.Case == "shared") != (len(want.Members) > 1 && want.Direct) {
					t.Errorf("catalog entry %+v does not fit its case", want)
				}
				cases = append(cases, want.Case)
			}
			if slices.Sort(cases); !slices.Equal(cases, slices.Sorted(slices.Values(sample.cases))) {
				t.Fatalf("catalog cases %v, want %v", cases, sample.cases)
			}

			f, err := loadFindings(dir)
			if err != nil {
				t.Fatal(err)
			}
			if f.TargetRevision != catalog.Revision {
				t.Fatalf("findings revision %s, catalog %s", f.TargetRevision, catalog.Revision)
			}
			i := slices.IndexFunc(f.Projects, func(p model.Project) bool { return p.Dir == catalog.Project.Dir && p.Ecosystem == "yarn" })
			if i < 0 {
				t.Fatalf("no Yarn project at %s", catalog.Project.Dir)
			}
			project := f.Projects[i]
			if !slices.Equal(project.Workspaces, catalog.Project.Workspaces) {
				t.Errorf("workspaces %v, catalog %v", project.Workspaces, catalog.Project.Workspaces)
			}
			if project.ReleaseAgePolicy == nil || !reflect.DeepEqual(project.ReleaseAgePolicy.Declared, catalog.Project.ReleaseAgeDeclared) {
				t.Errorf("release age %+v, catalog %+v", project.ReleaseAgePolicy, catalog.Project.ReleaseAgeDeclared)
			}
			prefix := project.Dir + " (yarn): "
			for _, limit := range catalog.Project.Limits {
				if !slices.ContainsFunc(f.Limits, func(l string) bool { return strings.HasPrefix(l, prefix) && strings.Contains(l, limit) }) {
					t.Errorf("no limit %q among %q", limit, f.Limits)
				}
			}

			var companion struct {
				Projects []struct {
					Dir, Ecosystem string
					Copies         []yarnSampleCopy
				}
			}
			if err := json.Unmarshal(get(t, filepath.Join(dir, "remediation.json")), &companion); err != nil {
				t.Fatal(err)
			}
			var copies []yarnSampleCopy
			for _, p := range companion.Projects {
				if p.Dir == project.Dir && p.Ecosystem == "yarn" {
					copies = p.Copies
				}
			}

			matched := map[int]bool{}
			for _, want := range catalog.Findings {
				lib := slices.IndexFunc(project.Libraries, func(l model.Library) bool {
					return l.Name == want.Name && l.Version == want.Version && l.Scope == want.Scope && l.Direct == want.Direct
				})
				if lib < 0 {
					t.Errorf("%s: no %s %s record %s@%s", want.Case, want.Scope, map[bool]string{true: "direct", false: "transitive"}[want.Direct], want.Name, want.Version)
					continue
				}
				matched[lib] = true
				if fix := project.Libraries[lib].Fix; fix.Available != (want.FixedIn != "") || fix.Target != want.FixedIn {
					t.Errorf("%s: %s@%s fix available %t target %q, catalog fixed_in %q", want.Case, want.Name, want.Version, fix.Available, fix.Target, want.FixedIn)
				}
				var ids []string
				for _, a := range project.Libraries[lib].Advisories {
					ids = append(ids, a.IDs...)
				}
				for _, id := range want.Advisories {
					if !slices.Contains(ids, id) {
						t.Errorf("%s: %s@%s lacks advisory %s among %v", want.Case, want.Name, want.Version, id, ids)
					}
				}
				members := slices.Sorted(slices.Values(want.Members))
				if !slices.ContainsFunc(copies, func(c yarnSampleCopy) bool {
					var dirs []string
					for _, m := range c.Members {
						dirs = append(dirs, m.Dir)
					}
					slices.Sort(dirs)
					return c.Name == want.Name && c.Version == want.Version && slices.Equal(slices.Compact(dirs), members)
				}) {
					t.Errorf("%s: no copy %s@%s reached by exactly %v", want.Case, want.Name, want.Version, members)
				}
			}
			for i, l := range project.Libraries {
				if !matched[i] {
					t.Logf("extra finding, explained in the sample section: %s %s@%s", l.Scope, l.Name, l.Version)
				}
			}
		})
	}
}
