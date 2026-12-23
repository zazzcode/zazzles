package publisher

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

type recorded struct {
	id, ecosystem, name string
	entries             []Entry
	rows                [][]string
}

func readCases(t *testing.T) []recorded {
	t.Helper()
	data, err := os.ReadFile("testdata/cases.txt")
	if err != nil {
		t.Fatal(err)
	}
	var cases []recorded
	for text := range strings.SplitSeq(string(data), "\n") {
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if rest, ok := strings.CutPrefix(text, "case "); ok {
			f := strings.Fields(rest)
			cases = append(cases, recorded{id: f[0], ecosystem: f[1], name: f[2]})
			continue
		}
		c := &cases[len(cases)-1]
		if rest, ok := strings.CutPrefix(text, "entry "); ok {
			// A range can hold "||", so only " | " separates the four fields.
			f := strings.Split(rest+" ", " | ")
			c.entries = append(c.entries, Entry{Ecosystem: f[0], Package: f[1], Range: f[2], Patched: strings.TrimSpace(f[3])})
			continue
		}
		c.rows = append(c.rows, strings.Fields(text))
	}
	return cases
}

func TestMatchRecorded(t *testing.T) {
	cases := readCases(t)
	if len(cases) < 30 {
		t.Fatalf("read %d cases", len(cases))
	}
	for _, c := range cases {
		line, named := Match(c.ecosystem, c.name, c.entries)
		if none := c.rows[0][0] == "none"; none == named {
			t.Errorf("%s %s: named=%v", c.id, c.name, named)
			continue
		} else if none {
			continue
		}
		for _, row := range c.rows {
			fix := line.Fix(row[0])
			if fix == "" || row[1] == "clear" {
				fix = "-"
			}
			if got := line.State(row[0]).String(); got != row[1] || fix != row[2] {
				t.Errorf("%s %s %s: got %s, fix %s; want %s, fix %s", c.id, c.name, row[0], got, fix, row[1], row[2])
			}
		}
	}
}

// The range Audit writes means to its own matchers what the matcher decided, and no release that
// is not clear stays outside the blocked intervals.
func TestAffectedText(t *testing.T) {
	match := map[string]func(string, string) (bool, bool){
		"npm": npm.MatchRange, "python": model.MatchPythonSpecifier, "php": model.MatchComposerConstraint,
	}
	stable := map[string]func(string) bool{
		"npm": model.IsStableVersion, "python": model.StablePythonVersion, "php": model.IsComposerStable,
	}
	for _, c := range readCases(t) {
		line, named := Match(c.ecosystem, c.name, c.entries)
		if !named {
			continue
		}
		text := line.Affected()
		for _, row := range c.rows {
			if !stable[c.ecosystem](row[0]) {
				continue
			}
			want := line.State(row[0]) == Affected
			if text == "" {
				if want {
					t.Errorf("%s: no text for an affected version", c.id)
				}
				continue
			}
			if got, known := match[c.ecosystem](row[0], text); !known || got != want {
				t.Errorf("%s %s: %q matches=%v known=%v, want %v", c.id, row[0], text, got, known, want)
			}
		}
	}
}

func TestBlocked(t *testing.T) {
	entry := func(written, patched string) []Entry { return []Entry{{"npm", "pkg", written, patched}} }
	for _, c := range []struct {
		written, patched string
		want             []model.OSVRangeEvent
	}{
		{"<4.0.9", "4.0.10", []model.OSVRangeEvent{{Introduced: "0"}, {Fixed: "4.0.10"}}},
		{">=1.0.0, <=1.2.0", "", []model.OSVRangeEvent{{Introduced: "1.0.0"}, {LastAffected: "1.2.0"}}},
		{">=1.16.0", "", []model.OSVRangeEvent{{Introduced: "1.16.0"}}},
		{"nobody knows", "", nil},
	} {
		line, _ := Match("npm", "pkg", entry(c.written, c.patched))
		blocked := line.Blocked("pkg")
		if c.want == nil {
			if blocked != nil || !line.Unsettled() {
				t.Errorf("%q blocks %v", c.written, blocked)
			}
			continue
		}
		if len(blocked) != 1 || len(blocked[0].Ranges) != 1 || !slices.Equal(blocked[0].Ranges[0].Events, c.want) {
			t.Errorf("%q: %+v, want %+v", c.written, blocked, c.want)
		}
	}
}
