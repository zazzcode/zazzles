package lifecycle

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

func TestPlatformCheckWithoutPHPDeclaration(t *testing.T) {
	for _, value := range []string{`false`, `"php-only"`} {
		t.Run(value, func(t *testing.T) {
			s := harness(t)
			raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "php"}}, map[string]string{
				"composer.json": `{"require":{"zz/api":"^1.0"},"config":{"platform-check":` + value + `}}`,
				"composer.lock": `{"platform-overrides":{"php":"8.3.1"}}`,
			}, s)
			d, err := Derive(raw, s)
			if err != nil {
				t.Fatal(err)
			}
			platform := row(t, d, ".", "platform")
			if !slices.Contains(platform.Limits, "platform_check_disabled") || len(platform.Lines) != 1 ||
				platform.Lines[0].Line != "8.3" {
				t.Errorf("platform row: %+v", platform)
			}
			if !slices.ContainsFunc(raw.Declarations, func(d model.RuntimeDeclaration) bool {
				return d.File == "composer.json" && d.Line == 1 && d.Field == "config.platform-check" &&
					d.Kind == "disabled" && len(d.Normalized) == 0
			}) {
				t.Error("missing source of the disabled checks")
			}
			if err := Validate(raw, raw.Projects, s); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPythonLockConstraintLocations(t *testing.T) {
	for _, tc := range []struct {
		name, content string
		want          []int
	}{
		{"poetry.lock", "[[package]]\nname = 'abc'\npython-versions = '>=3.7'\n[metadata]\npython-versions = '>=3.11'\n", []int{5}},
		{"pdm.lock", "[[metadata.targets]]\nrequires_python = '>=3.11'\n[[metadata.targets]]\nrequires_python = '>=3.12'\n", []int{2, 4}},
		{"pdm.lock", "[metadata]\ntargets = [\n  {requires_python = '>=3.11'},\n  {requires_python = '>=3.12'},\n]\n", []int{3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := capture(t, []model.Project{{Dir: ".", Ecosystem: "python"}}, map[string]string{tc.name: tc.content}, harness(t))
			var lines []int
			for _, d := range raw.Declarations {
				if d.File == tc.name {
					lines = append(lines, d.Line)
				}
			}
			if !slices.Equal(lines, tc.want) {
				t.Errorf("lock declaration lines %v, want %v", lines, tc.want)
			}
		})
	}
}

func TestDiscoveryReadsInheritedFilesOnce(t *testing.T) {
	reads := map[string]int{}
	source := files(map[string]string{"package.json": `{"engines":{"node":">=22"}}`, ".nvmrc": "20.11.0"})
	in := Input{Files: func(rel string) ([]byte, error) {
		reads[rel]++
		return source(rel)
	}, Schedule: harness(t), AssessedAt: assessed, CapturedBy: "run"}
	for i := range 10 {
		in.Projects = append(in.Projects, model.Project{Dir: fmt.Sprintf("apps/app%d", i), Ecosystem: "npm"})
	}
	raw, err := Discover(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"package.json", ".nvmrc", "apps/package.json", "apps/.nvmrc"} {
		if reads[file] != 1 {
			t.Errorf("%s was read %d times", file, reads[file])
		}
	}
	if len(raw.Declarations) != 2*len(in.Projects) {
		t.Fatalf("lost inherited declarations: %d", len(raw.Declarations))
	}
	for _, d := range raw.Declarations {
		if d.Binding != "inherited" || !strings.HasPrefix(d.Project, "apps/app") {
			t.Errorf("incorrect project binding: %+v", d)
		}
	}
}
