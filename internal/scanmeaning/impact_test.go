package scanmeaning

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func outcomes(o ...Outcome) func(func(Outcome) bool) {
	return slices.Values(o)
}

func home(kind, id string, worst Outcome, impact int) RepairHome {
	return RepairHome{Kind: kind, ID: id, Worst: worst, Impact: impact, ImpactKnown: impact > 0}
}

// TestRepairImpactRank is 350.27 on the one comparator: the tiers, equal
// priority for Vulnerable and Exposed, more distinct entries before fewer,
// known impact before unknown, the kind and the ID as the last tie breaks,
// and the same ranks for any input order.
func TestRepairImpactRank(t *testing.T) {
	for _, tc := range []struct {
		name string
		// homes are in the expected rank order.
		homes []RepairHome
	}{
		{"the acceptance example: a card of ten routes before a route of two vulnerabilities",
			[]RepairHome{home(HomeCard, "c", OutcomeExposed, 10), home(HomeRoute, "r", OutcomeConfirmed, 1)}},
		{"the acceptance example reversed: the outcomes swapped give the same order",
			[]RepairHome{home(HomeCard, "c", OutcomeConfirmed, 10), home(HomeRoute, "r", OutcomeExposed, 1)}},
		{"one of each ties, impact decides",
			[]RepairHome{home(HomeRoute, "z", OutcomeExposed, 2), home(HomeCard, "a", OutcomeConfirmed, 1)}},
		{"one of each ties at equal impact: kind, then ID, never the column",
			[]RepairHome{home(HomeCard, "b", OutcomeExposed, 3), home(HomeCard, "c", OutcomeConfirmed, 3), home(HomeRoute, "a", OutcomeConfirmed, 3)}},
		{"a Vulnerable route before a Poor practice card of any reach",
			[]RepairHome{home(HomeRoute, "r", OutcomeConfirmed, 1), home(HomeCard, "c", OutcomePoorPractice, 500)}},
		{"a broad Review after every repair",
			[]RepairHome{home(HomeRoute, "r", OutcomePoorPractice, 1), {Kind: HomeCard, ID: "c", Worst: OutcomeReview}}},
		{"known impact before unknown, unknown before every Review",
			[]RepairHome{home(HomeRoute, "r", OutcomeConfirmed, 1), {Kind: HomeSetting, ID: "s", Worst: OutcomeConfirmed},
				home(HomeRoute, "p", OutcomePoorPractice, 1), {Kind: HomeSetting, ID: "a", Worst: OutcomeReview}}},
		{"equal priority and impact: setting, card, route",
			[]RepairHome{home(HomeSetting, "z", OutcomeConfirmed, 2), home(HomeCard, "y", OutcomeConfirmed, 2), home(HomeRoute, "x", OutcomeConfirmed, 2)}},
		{"investigation and context by outcome, then kind and ID; impact is never read",
			[]RepairHome{{Kind: HomeRoute, ID: "a", Worst: OutcomeReview}, {Kind: HomeSetting, ID: "z", Worst: OutcomeProtected},
				{Kind: HomeCard, ID: "b", Worst: OutcomeProtected}, {Kind: HomeCard, ID: "a", Worst: OutcomeNotApplicable}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for seed := range uint64(20) {
				shuffled := slices.Clone(tc.homes)
				rand.New(rand.NewPCG(seed, 7)).Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
				ranks, err := RankRepairHomes(shuffled)
				if err != nil {
					t.Fatal(err)
				}
				for n, h := range shuffled {
					want := slices.IndexFunc(tc.homes, func(w RepairHome) bool { return w.Kind == h.Kind && w.ID == h.ID }) + 1
					if ranks[n] != want {
						t.Fatalf("seed %d: %s %s has rank %d, want %d", seed, h.Kind, h.ID, ranks[n], want)
					}
				}
			}
		})
	}
	if _, err := RankRepairHomes([]RepairHome{home(HomeCard, "a", OutcomeConfirmed, 1), home(HomeCard, "a", OutcomeReview, 0)}); err == nil {
		t.Error("a repeated home is ranked")
	}
	if ranks, err := RankRepairHomes([]RepairHome{home(HomeCard, "a", OutcomeConfirmed, 1), home(HomeRoute, "a", OutcomeConfirmed, 1)}); err != nil || !slices.Equal(ranks, []int{1, 2}) {
		t.Errorf("one ID in two kinds: %v %v", ranks, err)
	}
	for _, tc := range []struct {
		worst Outcome
		want  Tier
	}{
		{OutcomeConfirmed, TierRepair}, {OutcomeExposed, TierRepair}, {OutcomePoorPractice, TierRepair},
		{OutcomeReview, TierInvestigation}, {OutcomeProtected, TierContext}, {OutcomeNotApplicable, TierContext},
	} {
		if got := TierOf(tc.worst); got != tc.want {
			t.Errorf("%s is in tier %v", tc.worst.Words(), got)
		}
	}
}

// TestImpactEntries is the count of impact_entries: distinct entries whose
// own worst outcome has the item's top priority, each once, and null for an
// item without repair work, an unknown reach or no such entry.
func TestImpactEntries(t *testing.T) {
	for _, tc := range []struct {
		name    string
		worst   Outcome
		known   bool
		entries []Outcome
		want    int
		ok      bool
	}{
		{"the mixed example: an Exposed entry and a Vulnerable entry count together", OutcomeConfirmed, true, []Outcome{OutcomeExposed, OutcomeConfirmed}, 2, true},
		{"lower siblings are left out", OutcomeConfirmed, true, []Outcome{OutcomeConfirmed, OutcomePoorPractice, OutcomeReview, OutcomeProtected}, 1, true},
		{"a Poor practice item counts its Poor practice entries", OutcomePoorPractice, true, []Outcome{OutcomePoorPractice, OutcomePoorPractice, OutcomeReview}, 2, true},
		{"one affected entry and ten to verify", OutcomeExposed, true,
			append([]Outcome{OutcomeExposed}, slices.Repeat([]Outcome{OutcomeProtected}, 10)...), 1, true},
		{"a Review item has no impact", OutcomeReview, true, []Outcome{OutcomeReview}, 0, false},
		{"a Protected item has no impact", OutcomeProtected, true, []Outcome{OutcomeProtected}, 0, false},
		{"an unknown reach has no impact", OutcomeConfirmed, false, []Outcome{OutcomeConfirmed}, 0, false},
		{"an empty reach has no impact, never zero", OutcomeConfirmed, true, nil, 0, false},
	} {
		n, ok := ImpactEntries(tc.worst, tc.known, outcomes(tc.entries...))
		if n != tc.want || ok != tc.ok {
			t.Errorf("%s: %d %v, want %d %v", tc.name, n, ok, tc.want, tc.ok)
		}
		// Affects is the rule of the count, entry by entry.
		affected := 0
		for _, o := range tc.entries {
			if Affects(tc.worst, o) {
				affected++
			}
		}
		if tc.known && affected != tc.want {
			t.Errorf("%s: Affects names %d entries, the impact is %d", tc.name, affected, tc.want)
		}
	}
}

// TestCheckImpact is the bound of the validation boundary: a repair item of
// recorded reach has an impact from 1 through entries_active, at most
// entries_total; every other item has none.
func TestCheckImpact(t *testing.T) {
	n := func(v int) *int { return &v }
	for _, tc := range []struct {
		name                  string
		worst                 Outcome
		impact, active, total *int
		ok                    bool
	}{
		{"repair within bounds", OutcomeExposed, n(10), n(10), n(10), true},
		{"repair below active", OutcomeConfirmed, n(1), n(11), n(11), true},
		{"repair of unknown reach is null", OutcomeConfirmed, nil, nil, nil, true},
		{"repair of empty reach is null", OutcomeConfirmed, nil, n(0), n(0), true},
		{"null on a repair of known reach", OutcomeConfirmed, nil, n(2), n(2), false},
		{"zero", OutcomeConfirmed, n(0), n(2), n(2), false},
		{"negative", OutcomeConfirmed, n(-1), n(2), n(2), false},
		{"inflated over active", OutcomePoorPractice, n(3), n(2), n(4), false},
		{"inflated over total", OutcomePoorPractice, n(5), n(5), n(4), false},
		{"impact on an unknown reach", OutcomeConfirmed, n(1), nil, nil, false},
		{"impact on Review", OutcomeReview, n(1), n(1), n(1), false},
		{"Review without impact", OutcomeReview, nil, n(3), n(3), true},
		{"Protected without impact", OutcomeProtected, nil, n(0), n(3), true},
	} {
		if err := CheckImpact(tc.worst, tc.impact, tc.active, tc.total); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// TestOneRepairComparator checks that each reader delegates ranking once
// and that no part of a split reader restores a local comparator.
func TestOneRepairComparator(t *testing.T) {
	for pattern, gone := range map[string][]string{
		"../../agent/internal/codescan/packet_homes.go": {"compareRepair", "repairKindRank"},
		"../../scan/internal/analysis/homes*.go":        {"compareSettingGroups", "Cards, func(a, b Card)", "func (h *Homes) Start()"},
	} {
		files, err := filepath.Glob(filepath.FromSlash(pattern))
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			src := string(raw)
			calls += rankRepairCalls(t, file, raw)
			for _, name := range gone {
				if strings.Contains(src, name) {
					t.Errorf("%s still holds %q", file, name)
				}
			}
		}
		if calls != 1 {
			t.Errorf("%s has %d calls to scanmeaning.RankRepairHomes, want one", pattern, calls)
		}
	}
}

func rankRepairCalls(t *testing.T, file string, raw []byte) int {
	t.Helper()
	reader, err := parser.ParseFile(token.NewFileSet(), file, raw, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	names := make(map[string]bool)
	for _, imp := range reader.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != "github.com/zazzcode/zazzles/internal/scanmeaning" {
			continue
		}
		name := "scanmeaning"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = true
	}
	if len(names) == 0 {
		return 0
	}
	calls := 0
	for node := range ast.Preorder(reader) {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			continue
		}
		switch fun := ast.Unparen(call.Fun).(type) {
		case *ast.SelectorExpr:
			pkg, ok := ast.Unparen(fun.X).(*ast.Ident)
			if ok && names[pkg.Name] && fun.Sel.Name == "RankRepairHomes" {
				calls++
			}
		case *ast.Ident:
			if names["."] && fun.Name == "RankRepairHomes" {
				calls++
			}
		}
	}
	return calls
}

func TestRankRepairCalls(t *testing.T) {
	for _, tc := range []struct {
		alias, body string
		want        int
	}{
		{"", "scanmeaning.RankRepairHomes(a) // scanmeaning.RankRepairHomes(b)", 1},
		{"", "scanmeaning.RankRepairHomes(a); scanmeaning.RankRepairHomes /* initial */ (b)", 2},
		{"", `_ = "scanmeaning.RankRepairHomes(a)"`, 0},
		{"", "_ = scanmeaning.RankRepairHomes; other.RankRepairHomes(a)", 0},
		{"meaning", "(meaning.RankRepairHomes)(a)", 1},
		{".", "RankRepairHomes(a)", 1},
	} {
		src := "package p\nimport " + tc.alias + " \"github.com/zazzcode/zazzles/internal/scanmeaning\"\nfunc f(){\n" + tc.body + "\n}"
		if got := rankRepairCalls(t, "reader.go", []byte(src)); got != tc.want {
			t.Errorf("%s: counted %d calls, want %d", tc.body, got, tc.want)
		}
	}
}

func TestRankRepairCallsMultipleImports(t *testing.T) {
	const src = `package p
import "github.com/zazzcode/zazzles/internal/scanmeaning"
import ranking "github.com/zazzcode/zazzles/internal/scanmeaning"
func f() {
	scanmeaning.RankRepairHomes(a)
	ranking.RankRepairHomes(b)
}`
	if got := rankRepairCalls(t, "reader.go", []byte(src)); got != 2 {
		t.Errorf("counted %d calls across two import names, want 2", got)
	}
}

var (
	homeListSort   = regexp.MustCompile(`(?:slices\.Sort(?:Stable)?Func|sort\.Slice(?:Stable)?)\((?:(?:h\.Settings|h\.Cards|h\.Repair|h\.repair|lines)\b.*|.*func\(\w+, \w+ \*?(?:\w+\.)?(?:RankedHome|repairItem|indexLine|Card|SettingsGroup)\).*)`)
	homeSortByRank = regexp.MustCompile(`cmp\.Compare\(a\.[Rr]ank, b\.[Rr]ank\) \}\)$|, compareIndexLines\)$`)
)

// TestHomeListsSortByRank widens T6 past the names of the old comparators.
// In the three packages that read homes, every sort of a list of home
// items (the settings, the cards, the ranked items, the index lines) orders
// by the rank alone, whatever the list is called, and CompareRepairHomes is called outside this package
// only where the saved reader checks an order that it did not make. A sort
// of such a list under a new name, in any file of these packages, fails. It
// reads the source and knows the types of today: the page pins hold the
// agreement of the readers past that.
func TestHomeListsSortByRank(t *testing.T) {
	sorts := 0
	for _, dir := range []string{"../../scan/internal/analysis", "../../scan/internal/report", "../../agent/internal/codescan"} {
		files, err := filepath.Glob(filepath.Join(filepath.FromSlash(dir), "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %d files, %v", dir, len(files), err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, call := range homeListSort.FindAllString(string(raw), -1) {
				sorts++
				if !homeSortByRank.MatchString(call) {
					t.Errorf("%s sorts home items by something other than their rank: %s", file, call)
				}
			}
			if strings.Contains(string(raw), "CompareRepairHomes(") && filepath.Base(file) != "packet_saved.go" {
				t.Errorf("%s calls CompareRepairHomes; only RankRepairHomes ranks", file)
			}
		}
	}
	if sorts != 3 {
		t.Errorf("%d sorts of home lists found, want the page's items, the Agent's items and the index lines", sorts)
	}
}

// TestAlso is the mixed problem: a member is shown beside the worst outcome
// when it is another outcome of the same priority, so only Exposed beside
// Vulnerable and Vulnerable beside Exposed; never a lower outcome, never the
// worst itself.
func TestAlso(t *testing.T) {
	for _, worst := range Outcomes() {
		for _, member := range Outcomes() {
			want := worst != member && worst.Repair() && member.Repair() && worst != OutcomePoorPractice && member != OutcomePoorPractice
			if got := Also(worst, member); got != want {
				t.Errorf("Also(%s, %s) = %v", worst.Key(), member.Key(), got)
			}
		}
	}
}
