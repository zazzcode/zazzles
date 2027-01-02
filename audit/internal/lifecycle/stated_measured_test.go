package lifecycle

import (
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// TestMeasuredComesFirst: one measured release wins over each other place alone, and that place stands beside it. Of two
// of one line the lowest counts. Two of different lines state nothing, and the other place is asked as if nobody had measured.
// One that is older than what a file states says that the file is not deployed yet, so the file counts.
func TestMeasuredComesFirst(t *testing.T) {
	const ci = ".github/workflows/ci.yml"
	type place struct{ name, file, content, alone, text string }
	for runtime, tc := range map[string]struct {
		first, lowest, otherLine, older string
		places                          []place
	}{
		"node": {"26.5.2", "26.4.1", "25.1.0", "16.20.2", []place{
			{"a version file", "app/.nvmrc", "24.1.0\n", "pin 24.1.0 exact app/.nvmrc", "pin 24.1.0 app/.nvmrc"},
			{"an image", "app/Dockerfile", "FROM node:22\n", "image 22 line app/Dockerfile", "image node:22 app/Dockerfile"},
			{"CI", ci, workflow("node", "23"), "ci 23 line " + ci, "ci 23 " + ci},
			{"a floor", "app/package.json", `{"engines":{"node":">=18"}}`, "floor 1.0.0 floor app/package.json", "floor >=18 app/package.json"},
		}},
		"php": {"8.7.12", "8.7.9", "8.6.4", "8.1.2", []place{
			{"Composer's platform", "app/composer.json", `{"config":{"platform":{"php":"8.4.1"}}}`, "pin 8.4.1 exact app/composer.json", "pin 8.4.1 app/composer.json"},
			{"a version file", "app/.php-version", "8.4\n", "pin 8.4 line app/.php-version", "pin 8.4 app/.php-version"},
			{"an image", "app/Dockerfile", "FROM php:8.3-fpm\n", "image 8.3 line app/Dockerfile", "image php:8.3-fpm app/Dockerfile"},
			{"CI", ci, workflow("php", "8.5"), "ci 8.5 line " + ci, "ci 8.5 " + ci},
			{"a floor", "app/composer.json", `{"require":{"php":">=8.0"}}`, "floor 1.0.0 floor app/composer.json", "floor >=8.0 app/composer.json"},
		}},
		"python": {"3.16.7", "3.16.1", "3.15.2", "3.9.1", []place{
			{"a version file", "app/.python-version", "3.14.0\n", "pin 3.14.0 exact app/.python-version", "pin 3.14.0 app/.python-version"},
			{"a lock", "app/Pipfile.lock", `{"_meta":{"requires":{"python_version":"3.12"}}}`, "pin 3.12 line app/Pipfile.lock", "pin 3.12 app/Pipfile.lock"},
			{"an image", "app/Dockerfile", "FROM python:3.13\n", "image 3.13 line app/Dockerfile", "image python:3.13 app/Dockerfile"},
			{"CI", ci, workflow("python", "3.11"), "ci 3.11 line " + ci, "ci 3.11 " + ci},
			{"a floor", "app/pyproject.toml", "[project]\nrequires-python = \">=3.8\"\n", "floor 1.0.0 floor app/pyproject.toml", "floor >=3.8 app/pyproject.toml"},
		}},
	} {
		measured := func(versions ...string) []model.RuntimeObservation {
			var out []model.RuntimeObservation
			for i, version := range versions {
				out = append(out, model.RuntimeObservation{Project: "app", Environment: []string{"production", "staging"}[i], Runtime: runtime, Version: version,
					Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)})
			}
			return out
		}
		for _, p := range tc.places {
			t.Run(runtime+", "+p.name, func(t *testing.T) {
				floor, older, besideOlder := "", p.alone, "measured "+tc.older+" "
				if p.name == "a floor" {
					floor, older, besideOlder = "1.0.0", "measured "+tc.older+" exact", p.text
				}
				for _, c := range []struct {
					name     string
					observed []model.RuntimeObservation
					want     string
					beside   []string
				}{
					{"nobody measured", nil, p.alone, []string{}},
					{"one", measured(tc.first), "measured " + tc.first + " exact", []string{p.text}},
					{"two of one line", measured(tc.first, tc.lowest), "measured " + tc.lowest + " exact", []string{p.text}},
					{"the lowest first", measured(tc.lowest, tc.first), "measured " + tc.lowest + " exact", []string{p.text}},
					{"one that is older", measured(tc.older), older, []string{besideOlder}},
					{"two of different lines", measured(tc.first, tc.otherLine), p.alone, []string{"measured " + tc.first + " ", "measured " + tc.otherLine + " "}},
				} {
					raw := captured(t, map[string]string{p.file: p.content}, c.observed, model.Project{Dir: "app", Ecosystem: ecosystemOf[runtime]})
					got := ask(raw, "app", runtime, floor)
					if said(got) != c.want || !slices.Equal(listed(got), c.beside) {
						t.Errorf("%s: %q beside %q, want %q beside %q", c.name, said(got), listed(got), c.want, c.beside)
					}
				}
			})
		}
	}
}

// TestMeasuredWinsOverWhatWasNotRead: a file that was not read can name any version, and a measured release is asked before it.
// A PHP version that the project turned off stays off.
func TestMeasuredWinsOverWhatWasNotRead(t *testing.T) {
	big := strings.Repeat("#\n", 1<<20)
	for runtime, tc := range map[string]struct{ file, version string }{
		"node": {".nvmrc", "22.1.0"}, "php": {".php-version", "8.3.1"}, "python": {".python-version", "3.12.1"},
	} {
		observed := []model.RuntimeObservation{{Project: ".", Environment: "production", Runtime: runtime, Version: tc.version, Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
		raw := captured(t, map[string]string{tc.file: big}, observed, model.Project{Dir: ".", Ecosystem: ecosystemOf[runtime]})
		if got := said(ask(raw, ".", runtime, "1.0.0")); got != "measured "+tc.version+" exact" {
			t.Errorf("%s: %q", runtime, got)
		}
	}
	observed := []model.RuntimeObservation{{Project: ".", Environment: "production", Runtime: "php", Version: "8.3.1", Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
	raw := captured(t, map[string]string{"composer.json": `{"config":{"platform":{"php":false}}}`}, observed, model.Project{Dir: ".", Ecosystem: "php"})
	if got := said(ask(raw, ".", "php", "")); got != "ended" {
		t.Errorf("a PHP version that is turned off: %q", got)
	}
}

// TestPinsThatDisagree: two pins of different lines state nothing and the next place is asked, for each runtime. Composer
// obeys its platform value, so a version file beside that takes nothing away.
func TestPinsThatDisagree(t *testing.T) {
	lock := func(version string) string { return `{"_meta":{"requires":{"python_full_version":"` + version + `"}}}` }
	for _, tc := range []struct {
		name, runtime string
		tree          map[string]string
		want          string
		beside        []string
	}{
		{"Node, an image is next", "node", map[string]string{".nvmrc": "22.1.0", ".node-version": "24.1.0", "Dockerfile": "FROM node:23"},
			"image 23 line Dockerfile", []string{"pin 22.1.0 .nvmrc", "pin 24.1.0 .node-version"}},
		{"Python, an image is next", "python", map[string]string{".python-version": "3.11.9", "Pipfile.lock": lock("3.12.7"), "Dockerfile": "FROM python:3.13"},
			"image 3.13 line Dockerfile", []string{"pin 3.11.9 .python-version", "pin 3.12.7 Pipfile.lock"}},
		{"Python, CI is next", "python", map[string]string{".python-version": "3.11.9", "Pipfile.lock": lock("3.12.7"), ".github/workflows/ci.yml": workflow("python", "3.10")},
			"ci 3.10 line .github/workflows/ci.yml", []string{"pin 3.11.9 .python-version", "pin 3.12.7 Pipfile.lock"}},
		{"Python, and nothing else but a floor", "python", map[string]string{".python-version": "3.11.9", "Pipfile.lock": lock("3.12.7"), "pyproject.toml": "[project]\nrequires-python = \">=3.9\"\n"},
			"", []string{}},
		{"Node, and nothing else but a floor", "node", map[string]string{".nvmrc": "24.1.0", ".node-version": "26.1.0", "package.json": `{"engines":{"node":">=18"}}`}, "", []string{}},
		{"Node, a file that was not read closes the later places", "node", map[string]string{".nvmrc": "24.1.0", ".node-version": "26.1.0", "Dockerfile": strings.Repeat("#\n", 1<<20)}, "", []string{}},
		{"Python, the image agrees with one of them", "python", map[string]string{".python-version": "3.11.9", "Pipfile.lock": lock("3.12.7"), "Dockerfile": "FROM python:3.12"},
			"image 3.12 line Dockerfile", []string{"pin 3.11.9 .python-version"}},
		{"Python, both name one line", "python", map[string]string{".python-version": "3.12", "Pipfile.lock": lock("3.12.7"), "Dockerfile": "FROM python:3.13"},
			"pin 3.12 line .python-version", []string{"image python:3.13 Dockerfile"}},
		{"Python, one names no version", "python", map[string]string{".python-version": "pypy3.10", "Pipfile.lock": lock("3.12.7"), "Dockerfile": "FROM python:3.13"},
			"pin 3.12.7 exact Pipfile.lock", []string{"pin pypy3.10 .python-version", "image python:3.13 Dockerfile"}},
		{"PHP, Composer obeys one of them", "php", map[string]string{"composer.json": `{"config":{"platform":{"php":"8.1.2"}}}`, ".php-version": "8.3", "Dockerfile": "FROM php:8.4"},
			"pin 8.1.2 exact composer.json", []string{"pin 8.3 .php-version", "image php:8.4 Dockerfile"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ask(captured(t, tc.tree, nil, model.Project{Dir: ".", Ecosystem: ecosystemOf[tc.runtime]}), ".", tc.runtime, "1.0.0")
			beside := listed(got)
			slices.Sort(beside)
			slices.Sort(tc.beside)
			if said(got) != tc.want || !slices.Equal(beside, tc.beside) {
				t.Errorf("%q beside %q, want %q beside %q", said(got), beside, tc.want, tc.beside)
			}
		})
	}
}

// TestPinsOfDifferentLines: when pins name different lines, the newest line and the oldest pin are kept, whatever states the
// version then. Pins that agree, and the one that Composer obeys, keep none. Only the first line of a version file counts.
func TestPinsOfDifferentLines(t *testing.T) {
	lock := func(version string) string { return `{"_meta":{"requires":{"python_full_version":"` + version + `"}}}` }
	for _, tc := range []struct {
		name, runtime, measured string
		tree                    map[string]string
		want, newest, oldest    string
	}{
		{"two version files", "node", "", map[string]string{".nvmrc": "24.1.0", ".node-version": "9.1.0"}, "", "24", "pin 9.1.0 exact .node-version"},
		{"the other way round", "node", "", map[string]string{".nvmrc": "9.1.0", ".node-version": "24.1.0"}, "", "24", "pin 9.1.0 exact .nvmrc"},
		{"and an older image", "node", "", map[string]string{".nvmrc": "24.1.0", ".node-version": "26.1.0", "Dockerfile": "FROM node:22"}, "image 22 line Dockerfile", "26", "pin 24.1.0 exact .nvmrc"},
		{"and a measured release", "python", "3.9.1", map[string]string{".python-version": "3.14.1", "Pipfile.lock": lock("3.13.7")}, "measured 3.9.1 exact", "3.14", "pin 3.13.7 exact Pipfile.lock"},
		{"the lock has the newest", "python", "", map[string]string{".python-version": "3.9.1", "Pipfile.lock": lock("3.13.7")}, "", "3.13", "pin 3.9.1 exact .python-version"},
		{"a second line in a version file", "python", "", map[string]string{".python-version": "3.8.9\n3.14.1\n", "Pipfile.lock": lock("3.9.7")}, "", "3.9", "pin 3.8.9 exact .python-version"},
		{"they agree", "python", "", map[string]string{".python-version": "3.13", "Pipfile.lock": lock("3.13.7")}, "pin 3.13 line .python-version", "", ""},
		{"Composer obeys one", "php", "", map[string]string{"composer.json": `{"config":{"platform":{"php":"8.1.2"}}}`, ".php-version": "8.3"}, "pin 8.1.2 exact composer.json", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var observed []model.RuntimeObservation
			if tc.measured != "" {
				observed = []model.RuntimeObservation{{Project: ".", Environment: "production", Runtime: tc.runtime, Version: tc.measured, Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
			}
			got := ask(captured(t, tc.tree, observed, model.Project{Dir: ".", Ecosystem: ecosystemOf[tc.runtime]}), ".", tc.runtime, "1.0.0")
			oldest := ""
			if got.Oldest != nil {
				oldest = said(*got.Oldest)
			}
			if said(got) != tc.want || got.Split != tc.newest || oldest != tc.oldest {
				t.Errorf("%q, newest %q, oldest %q, want %q, %q and %q", said(got), got.Split, oldest, tc.want, tc.newest, tc.oldest)
			}
		})
	}
}

// TestNewerAsFarAsBothGo: a line can be each of its releases, so a release of it is neither newer nor older.
func TestNewerAsFarAsBothGo(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"24", "18.19.0", true}, {"24.1.0", "24", false}, {"24", "24.1.0", false}, {"24.10.0", "24.9.1", true}, {"24.9.1", "24.10.0", false},
		{"v24.1", "24.0.9", true}, {"8.10", "8.9.3", true}, {"3.14.0rc1", "3.13.1", true}, {"24.1.0", "24.1.0", false}, {"lts", "18.0.0", false}, {"24", "", false},
	} {
		if got := newer(tc.a, tc.b); got != tc.want {
			t.Errorf("newer(%q, %q) is %t", tc.a, tc.b, got)
		}
	}
}

// TestPinsInTwoDirectories: a version file above the project counts beside the lock of the project.
func TestPinsInTwoDirectories(t *testing.T) {
	tree := map[string]string{".python-version": "3.13", "app/Pipfile.lock": `{"_meta":{"requires":{"python_version":"3.12"}}}`, "Dockerfile": "FROM python:3.11"}
	raw := captured(t, tree, nil, model.Project{Dir: "app", Ecosystem: "python"})
	if got := said(ask(raw, "app", "python", "")); got != "image 3.11 line Dockerfile" {
		t.Errorf("%q", got)
	}
}

// TestPinsThatDisagreeKnowNoLanguage: the same table and rows under the name of another runtime give the same answer.
func TestPinsThatDisagreeKnowNoLanguage(t *testing.T) {
	observed := []model.RuntimeObservation{{Project: ".", Environment: "production", Runtime: "python", Version: "3.9.1", Flag: "--runtime-evidence", SHA256: strings.Repeat("a", 64)}}
	tree := map[string]string{".python-version": "3.11.9", "Pipfile.lock": `{"_meta":{"requires":{"python_version":"3.12"}}}`, "Dockerfile": "FROM python:3.13"}
	for _, seen := range [][]model.RuntimeObservation{nil, observed} {
		raw := captured(t, tree, seen, model.Project{Dir: ".", Ecosystem: "python"})
		want := ask(raw, ".", "python", "")
		var order []statedSource
		for _, s := range statedOrder {
			if s.runtime == "python" {
				s.runtime = "node"
				order = append(order, s)
			}
		}
		for i := range raw.Declarations {
			raw.Declarations[i].Runtime = "node"
		}
		got := stated(order, raw.Declarations, raw.Limits, ".", "node", "")
		if want.Place == "" || said(got) != said(want) || !slices.Equal(listed(got), listed(want)) {
			t.Errorf("%q beside %q, want %q beside %q", said(got), listed(got), said(want), listed(want))
		}
	}
}
