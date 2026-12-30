package run

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A discovered file stays an input, whatever another file says of it with -c. Only one whose path says that it
// holds constraints is left out.
func TestInputsOfConstraints(t *testing.T) {
	const pin = "django==3.2.0\n"
	many, names := map[string]string{"requirements/base.txt": pin}, map[string]bool{}
	for i := range 12 {
		name := fmt.Sprintf("constraints-python-3.%d.txt", i)
		many["requirements/"+name], names["requirements/"+name] = "sqlparse<1\n", true
		many["requirements/base.txt"] += "-c " + name + "\n"
	}
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
		out   string // the files that the inputs only obey
	}{
		"-c to the requirements": {map[string]string{"requirements.txt": pin, "requirements-dev.txt": "-c requirements.txt\npytest==8.3.4\n"},
			"requirements-dev.txt requirements.txt", ""},
		"--constraint": {map[string]string{"requirements.txt": pin, "requirements-dev.txt": "--constraint=requirements.txt\npytest==8.3.4\n"},
			"requirements-dev.txt requirements.txt", ""},
		"in a folder": {map[string]string{"requirements/base.txt": pin, "requirements/tools.txt": "-c base.txt\npytest==8.3.4\n"},
			"requirements/base.txt requirements/tools.txt", ""},
		"a chain": {map[string]string{"requirements.txt": pin, "requirements-dev.txt": "-c requirements.txt\n", "requirements-ci.txt": "-c requirements-dev.txt\n"},
			"requirements-ci.txt requirements-dev.txt requirements.txt", ""},
		"each names the other": {map[string]string{"requirements.txt": "-c requirements-dev.txt\n" + pin, "requirements-dev.txt": "-c requirements.txt\n"},
			"requirements-dev.txt requirements.txt", ""},
		"-c and -r": {map[string]string{"requirements.txt": pin, "requirements-dev.txt": "-c requirements.txt\n-r requirements.txt\n"},
			"requirements-dev.txt requirements.txt", ""},
		"a constraints file": {map[string]string{"requirements.txt": "-c constraints.txt\n" + pin, "constraints.txt": "sqlparse<1\n"},
			"requirements.txt", "constraints.txt"},
		"constraints in the folder": {map[string]string{"requirements/base.txt": "-c constraints.txt\n" + pin, "requirements/constraints.txt": "sqlparse<1\n"},
			"requirements/base.txt", "requirements/constraints.txt"},
		"constraints as a word": {map[string]string{"requirements.txt": "-c requirements-constraints.txt\n-c constraint-requirements.txt\n" + pin,
			"requirements-constraints.txt": "sqlparse<1\n", "constraint-requirements.txt": "asgiref<4\n"},
			"requirements.txt", "constraint-requirements.txt requirements-constraints.txt"},
		"constraints as a folder": {map[string]string{"requirements/base.txt": "-c constraints/shared.txt\n" + pin, "requirements/constraints/shared.txt": "sqlparse<1\n"},
			"requirements/base.txt", "requirements/constraints/shared.txt"},
		"constraints that are installed too": {map[string]string{"requirements/a.txt": "-c constraints.txt\n", "requirements/b.txt": "-r constraints.txt\n", "requirements/constraints.txt": pin},
			"requirements/a.txt requirements/b.txt requirements/constraints.txt", ""},
		"constraints that no file names": {map[string]string{"requirements/base.txt": pin, "requirements/constraints.txt": pin},
			"requirements/base.txt requirements/constraints.txt", ""},
		"only constraints, each for the other": {map[string]string{"requirements/constraints.txt": "-c constraints-2.txt\n", "requirements/constraints-2.txt": "-c constraints.txt\n"},
			"requirements/constraints-2.txt requirements/constraints.txt", ""},
		"constraints of constraints": {map[string]string{"requirements/base.txt": "-c constraints.txt\n" + pin, "requirements/constraints.txt": "-c constraints-2.txt\n", "requirements/constraints-2.txt": pin},
			"requirements/base.txt", "requirements/constraints-2.txt requirements/constraints.txt"},
		"two that no other file names": {map[string]string{"requirements/base.txt": pin, "requirements/constraints.txt": "-c constraints-2.txt\n", "requirements/constraints-2.txt": "-c constraints.txt\n"},
			"requirements/base.txt requirements/constraints-2.txt requirements/constraints.txt", ""},
		"many of them": {many, "requirements/base.txt", strings.Join(slices.Sorted(maps.Keys(names)), " ")},
	} {
		dir := t.TempDir()
		for file, data := range tc.files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, file)), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		d := Detect(dir, "")
		if got := strings.Join(d.Python["."].Files, " "); got != tc.want {
			t.Errorf("%s: inputs %q, want %q", name, got, tc.want)
		}
		var out []string
		for _, input := range d.Python["."].Files {
			_, obeyed := RequirementNames(dir, input)
			for _, file := range obeyed {
				if !slices.Contains(d.Python["."].Files, file) && !slices.Contains(out, file) {
					out = append(out, file)
				}
			}
		}
		if strings.Join(out, " ") != tc.out {
			t.Errorf("%s: only obeyed %q, want %q", name, out, tc.out)
		}
	}
}
