package publisher

import (
	"fmt"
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
			if state, in, atStart := line.State(row[0]), false, false; line.order.valid(row[0]) && !line.Unsettled() {
				for _, b := range line.Blocked(c.name) {
					for _, r := range b.Ranges {
						in = in || within(line.order, row[0], r.Events)
						atStart = atStart || row[0] == r.Events[0].Introduced
					}
				}
				if in != (state != Clear) && !(in && atStart) {
					t.Errorf("%s %s: %s, blocked=%v", c.id, row[0], state, in)
				}
			}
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

func within(o order, version string, events []model.OSVRangeEvent) bool {
	if from := events[0].Introduced; from != "0" && o.compare(version, from) < 0 {
		return false
	}
	if len(events) == 1 {
		return true
	}
	if events[1].Fixed != "" {
		return o.compare(version, events[1].Fixed) < 0
	}
	return o.compare(version, events[1].LastAffected) <= 0
}

// Only pre-releases of 3.0.0 lie between the end of the 2.x line and 3.0.0: no empty range is written.
func TestAffectedWritesNoEmptyRange(t *testing.T) {
	line, _ := Match("npm", "pkg", []Entry{written("npm", "pkg", "<3.0.0", "2.5.1, 3.0.0")})
	if got := line.Affected(); got != "<2.5.1" {
		t.Errorf("%q", got)
	}
}

func TestBlocked(t *testing.T) {
	entry := func(text, patched string) []Entry { return []Entry{written("npm", "pkg", text, patched)} }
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

func TestBlockedNames(t *testing.T) {
	for ecosystem, want := range map[string]string{"npm": "npm", "python": "PyPI", "php": "Packagist"} {
		line, _ := Match(ecosystem, "v/p", []Entry{written(feedName(ecosystem), "v/p", "<2.0.0", "2.0.0")})
		if ecosystem == "python" {
			line, _ = Match(ecosystem, "p", []Entry{written("pip", "p", "<2.0.0", "2.0.0")})
		}
		if blocked := line.Blocked("p"); len(blocked) != 1 || blocked[0].Ecosystem != want {
			t.Errorf("%s: %+v", ecosystem, blocked)
		}
	}
}

func TestReadRange(t *testing.T) {
	for text, want := range map[string]string{
		">=1.26.0, <2.8.1":                     "[1.26.0 2.8.1)",
		"<=2.0.5,>2":                           "(2.0.0 2.0.5]",
		"> 1.1.1 < 2.0.0":                      "(1.1.1 2.0.0)",
		"7.0.0 < 7.29.0; 8.0.0 < 8.9.0":        "[7.0.0 7.29.0) [8.0.0 8.9.0)",
		">1.0.0,<1.44.7  || >2.0.0,<2.15.3":    "(1.0.0 1.44.7) (2.0.0 2.15.3)",
		"18.0.0,18.0.1":                        "[18.0.0 18.0.0] [18.0.1 18.0.1]",
		">= 13.3, >= 14":                       "[13.3.0 ) [14.0.0 )",
		"<=12.3.5, <=13.5.9":                   "[ 12.3.5] [ 13.5.9]",
		">=13.0.0 < 15.5.15, >= 16.0 < 16.2.3": "[13.0.0 15.5.15) [16.0.0 16.2.3)",
		"<= v5.28.2, >= v6.0.0 <= v6.6.0":      "[ 5.28.2] [6.0.0 6.6.0]",
		"10.x":                                 "[10.0.0-0 11.0.0-0)",
		"15.0.0 - 15.4.4":                      "[15.0.0 15.4.4]",
		">=1.0.0\n<2.0.0":                      "[1.0.0 ) [ 2.0.0)",
		"*":                                    "[ )",
		"":                                     "unreadable",
		"all versions":                         "unreadable",
		"^1.2.0":                               "unreadable",
		"!=1.2.0":                              "unreadable",
	} {
		alternatives, ok := orderOf("npm").alternatives(text)
		var got []string
		for _, a := range alternatives {
			open, end := "[", ")"
			if a.lowOut {
				open = "("
			}
			if a.highIn {
				end = "]"
			}
			got = append(got, open+a.low+" "+a.high+end)
		}
		if !ok {
			got = []string{"unreadable"}
		}
		if s := strings.Join(got, " "); s != want {
			t.Errorf("%q: %s, want %s", text, s, want)
		}
	}
}

// A publisher's text comes from the network, so text and lists beyond the limits are not read.
func TestMatchLimits(t *testing.T) {
	var ranges, fixes []string
	for i := range 60 {
		ranges = append(ranges, fmt.Sprintf("<%d.0.5", i))
		fixes = append(fixes, fmt.Sprintf("%d.0.5", i))
	}
	most := written("npm", "pkg", strings.Join(ranges, ","), strings.Join(fixes, ","))
	line, _ := Match("npm", "pkg", []Entry{most})
	if line.State("3.0.4") != Affected || line.State("3.0.5") != Clear {
		t.Error("a long advisory within the limits is not decided")
	}
	for _, entries := range [][]Entry{{most, most, most}, {written("npm", "pkg", "<"+strings.Repeat("1", 1<<20), "")}} {
		if line, named := Match("npm", "pkg", entries); !named || !line.Unsettled() {
			t.Error("an advisory above the limits is decided")
		}
	}
}

func written(ecosystem, name, affected, patched string) Entry {
	return Entry{Ecosystem: ecosystem, Package: name, Range: affected, Patched: patched}
}

// A repository that publishes for many packages states only its entries for the one asked for.
func TestStatedEntries(t *testing.T) {
	both := []Entry{written("composer", "symfony/a", "<1.0.0", "1.0.0"), written("composer", "symfony/b", "<2.0.0", "2.0.0")}
	saved := Saved{Packages: []Package{{Ecosystem: "php", Name: "symfony/b", Repositories: []string{"symfony/symfony"}, State: Checked}},
		Repositories: []Repository{{Name: "symfony/symfony", State: Checked, Advisories: []Advisory{{ID: "1", Entries: both}, {ID: "2", Entries: []Entry{}}}}}}
	_, stated, _ := saved.Of("php", "symfony/b")
	if len(stated) != 2 || len(stated[0].Entries) != 1 || stated[0].Entries[0] != both[1] || stated[0].State("1.5.0") != Affected {
		t.Errorf("%+v", stated)
	}
	if stated[1].Entries == nil || len(stated[1].Entries) != 0 || !stated[1].Unsettled() || len(saved.Repositories[0].Advisories[0].Entries) != 2 {
		t.Errorf("%+v", stated[1].Entries)
	}
}
