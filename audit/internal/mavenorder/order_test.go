package mavenorder

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// resolverAnswers are the answers of Maven's own classes (maven-resolver-util 1.9.25, which Maven
// 3.9.12 uses): the order of every pair of versions, and for each requirement text whether it is
// a range and which of the versions it holds.
type resolverAnswers struct {
	Versions []string `json:"versions"`
	Order    []string `json:"order"` // one row for each version: <, = or > against every version
	Ranges   []struct {
		Text  string   `json:"text"`
		Kind  string   `json:"kind"` // soft, hard or error
		Holds []string `json:"holds"`
	} `json:"ranges"`
}

func readResolverAnswers(t *testing.T) resolverAnswers {
	t.Helper()
	var answers resolverAnswers
	data, err := os.ReadFile(filepath.Join("testdata", "resolver.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &answers); err != nil {
		t.Fatal(err)
	}
	if len(answers.Versions) < 100 || len(answers.Order) != len(answers.Versions) || len(answers.Ranges) < 30 {
		t.Fatalf("the saved answers are incomplete: %d versions, %d ranges", len(answers.Versions), len(answers.Ranges))
	}
	return answers
}

func TestVersionOrderIsTheResolvers(t *testing.T) {
	answers := readResolverAnswers(t)
	for i, a := range answers.Versions {
		for j, b := range answers.Versions {
			want := map[byte]int{'<': -1, '=': 0, '>': 1}[answers.Order[i][j]]
			if got := Compare(a, b); got != want {
				t.Errorf("%q against %q is %d, the resolver says %d", a, b, got, want)
			}
		}
	}
	// A number with a leading zero is the number: the defect of the library that was used before.
	if Compare("2.01.0", "2.1.5") >= 0 || Compare("2.01", "2.1") != 0 {
		t.Error("a leading zero changes the order")
	}
}

func TestConstraintsAreTheResolvers(t *testing.T) {
	answers := readResolverAnswers(t)
	for _, r := range answers.Ranges {
		c, err := ParseConstraint(r.Text)
		kind := "soft"
		switch {
		case err != nil:
			kind = "error"
		case c.Hard():
			kind = "hard"
		}
		if kind != r.Kind {
			t.Errorf("%q is %s (%v), the resolver says %s", r.Text, kind, err, r.Kind)
			continue
		}
		var holds []string
		for _, text := range answers.Versions {
			if err == nil && c.Contains(Parse(text)) {
				holds = append(holds, text)
			}
		}
		if !slices.Equal(holds, r.Holds) {
			t.Errorf("%q holds %q, the resolver says %q", r.Text, holds, r.Holds)
		}
	}
}

// One version in brackets is the version itself for Maven, and no range to look up.
func TestOnlyVersionOfARange(t *testing.T) {
	for text, want := range map[string]string{
		"[1.0]": "1.0", "[1.0,1.0]": "1.0", "[ 1.0 ]": "1.0", "1.0": "", "[1.0,2.0]": "", "[1.0,)": "", "(,1.0]": "",
		"[1.0],[2.0]": "", "[1.0,1.0.0]": "1.0",
	} {
		c, err := ParseConstraint(text)
		if err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		if got, ok := c.Only(); got != want || ok != (want != "") {
			t.Errorf("%s: %q %v", text, got, ok)
		}
	}
}

// A range with an open end at one version is not that version: Maven refuses it or reads the list.
func TestOnlyNeedsBothEndsClosed(t *testing.T) {
	for _, text := range []string{"[1,1)", "(1,1]", "(1,1)", "[1.0,1.0)", "(1.0,1.0]"} {
		c, err := ParseConstraint(text)
		if err != nil {
			continue // not a requirement at all
		}
		if only, ok := c.Only(); ok {
			t.Errorf("%s is taken for the version %s", text, only)
		}
	}
	// An end that is written as another text of the same version is still that one version, and
	// the text is that of the lower end.
	c, err := ParseConstraint("[1.0,1]")
	if only, ok := c.Only(); err != nil || !ok || only != "1.0" {
		t.Errorf("[1.0,1]: %q %v %v", only, ok, err)
	}
}
