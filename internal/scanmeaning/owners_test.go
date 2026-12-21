package scanmeaning

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What the test reads, each path whole, so the test selector knows which
// changes select this package: the Agent's reader of saved reports (the
// package that 350.13 keeps free of status decisions), the scanner, and the
// architecture page that names the owners.
const (
	agentReader   = "../../agent/internal/codescan"
	scannerTree   = "../../scan"
	decisionsPage = "../../.zazz/architecture/decisions.md"
)

// gatedWords are the words whose meaning this package owns: the eight final
// statuses, the three check answers and the two saved protection words that
// a model writes.
func gatedWords() []string {
	return append(FinalStatuses(), answerProtects, answerDoesNotProtect, answerNotJudged, "sufficient", "insufficient")
}

// owners lists each function that decisions.md names as the owner of a
// meaning ("One owner for each meaning") with the trees that must call it:
// the Agent's reader (agent/internal/codescan) and the scanner (scan/). A
// tree that has no use for a meaning says why.
var owners = map[string]struct {
	agent, scan bool
	why         string
}{
	"ProtectionAnswer":     {true, true, ""},
	"AnswerWords":          {true, false, "no view of the scanner shows a check answer; the Agent's rows do"},
	"OutcomeOf":            {true, true, ""},
	"Words":                {false, true, "the Agent's reader keeps keys; its owner report (agent/internal/review) prints the words"},
	"Key":                  {true, true, ""},
	"FinalStatus":          {true, true, ""},
	"ValidRecord":          {true, true, ""},
	"StatusFromAssessment": {true, true, ""},
	"AssessmentStatus":     {true, true, ""},
	"FinalSupport":         {true, true, ""},
	"ProtectedClaimHolds":  {true, true, ""},
	"PracticeRuleStatus":   {true, true, ""},
	"AnsweredPathGroup":    {true, true, ""},
	"PrimaryType":          {true, true, ""},
	"ProblemKey":           {true, true, ""},
	"Located":              {true, true, ""},
	"SettingHomeOf":        {true, true, ""},
	"SettingGroupKey":      {true, true, ""},
	"SettingRecordName":    {true, true, ""},
	"SelectStrategy":       {true, true, ""},
	"StrategySelectors":    {false, true, "the strategy catalog of the scanner lists the table; the Agent selects only"},
	"KindDefaultStrategy":  {false, true, "the strategy catalog of the scanner names the default of a kind; the Agent selects only"},
	"StrategyNamed":        {true, true, ""},
	"StrategyCodesFrom":    {true, true, ""},
	"ClosedStrategyCodes":  {false, false, "the closed list of codes; only the test of the selector table reads it"},
}

// TestMeaningOwners is 350.13. No file of the Agent's reader holds a status,
// answer or protection word as a string literal, outside struct tags, the
// key tables of wire_native.go and the paired proof check of a protection
// (supportedProtection). Every function that decisions.md names as an owner
// exists here and is called where it says.
func TestMeaningOwners(t *testing.T) {
	t.Run("agent reader holds no meaning", func(t *testing.T) {
		gated := gatedWords()
		files, err := filepath.Glob(filepath.Join(agentReader, "*.go"))
		if err != nil || len(files) < 20 {
			t.Fatalf("agent reader files: %d %v", len(files), err)
		}
		for _, name := range files {
			base := filepath.Base(name)
			if strings.HasSuffix(base, "_test.go") || base == "wire_native.go" {
				continue
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			tags := map[*ast.BasicLit]bool{}
			ast.Inspect(f, func(n ast.Node) bool {
				if field, ok := n.(*ast.Field); ok && field.Tag != nil {
					tags[field.Tag] = true
				}
				return true
			})
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.FuncDecl:
					return !(n.Recv == nil && n.Name.Name == "supportedProtection")
				case *ast.BasicLit:
					if n.Kind != token.STRING || tags[n] {
						return true
					}
					if word, err := strconv.Unquote(n.Value); err == nil && slices.Contains(gated, word) {
						t.Errorf("%s: literal %q decides a meaning that internal/scanmeaning owns", fset.Position(n.Pos()), word)
					}
				}
				return true
			})
		}
	})

	t.Run("priorities are compared only here", func(t *testing.T) {
		// Which outcomes share a place is a meaning (Highest, Also, Worst).
		compare := regexp.MustCompile(`\.Priority\(\)\s*(==|!=|<|>)|(==|!=|<|>)\s*[A-Za-z_.]+\.Priority\(\)`)
		for _, tree := range []string{"../../agent", scannerTree} {
			for _, line := range strings.Split(sources(t, tree), "\n") {
				if compare.MatchString(line) {
					t.Errorf("%s compares priorities outside internal/scanmeaning: %s", tree, strings.TrimSpace(line))
				}
			}
		}
	})

	t.Run("decisions.md names the owners", func(t *testing.T) {
		named := ownersInDecisions(t)
		for _, name := range named {
			if _, ok := owners[name]; !ok {
				t.Errorf("decisions.md names %s; add it to owners with its callers", name)
			}
		}
		for name := range owners {
			if !slices.Contains(named, name) {
				t.Errorf("owners lists %s, which decisions.md does not name", name)
			}
		}
	})

	t.Run("each owner is defined and called", func(t *testing.T) {
		funcs, methods := declared(t)
		agent, scan := sources(t, agentReader), sources(t, scannerTree)
		for name, o := range owners {
			call := "scanmeaning." + name + "("
			switch {
			case methods[name]:
				call = "." + name + "()"
			case !funcs[name]:
				t.Errorf("%s is no function or method of internal/scanmeaning", name)
				continue
			}
			if (!o.agent || !o.scan) && o.why == "" {
				t.Errorf("%s: a tree that does not call it needs a reason", name)
			}
			if got := strings.Contains(agent, call); got != o.agent {
				t.Errorf("%s: called by the Agent's reader %v, want %v", name, got, o.agent)
			}
			if got := strings.Contains(scan, call); got != o.scan {
				t.Errorf("%s: called by the scanner %v, want %v", name, got, o.scan)
			}
		}
	})
}

// ownersInDecisions lists the functions in the Function column of the table
// under "One owner for each meaning" in .zazz/architecture/decisions.md.
func ownersInDecisions(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(decisionsPage)
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(raw), "### One owner for each meaning\n")
	if !ok {
		t.Fatal("decisions.md: no section One owner for each meaning")
	}
	ident := regexp.MustCompile("`([A-Z][A-Za-z]*)`")
	var names []string
	rows := 0
	for line := range strings.Lines(section) {
		if strings.HasPrefix(line, "#") {
			break
		}
		cells := strings.Split(strings.TrimSpace(line), "|")
		if len(cells) < 4 || strings.HasPrefix(cells[1], " ---") || strings.TrimSpace(cells[1]) == "Meaning" {
			continue
		}
		rows++
		for _, m := range ident.FindAllStringSubmatch(cells[len(cells)-2], -1) {
			if !slices.Contains(names, m[1]) {
				names = append(names, m[1])
			}
		}
	}
	if rows < 5 {
		t.Fatalf("decisions.md: %d rows in the owner table", rows)
	}
	return names
}

// declared lists the exported functions and methods of this package.
func declared(t *testing.T) (funcs, methods map[string]bool) {
	t.Helper()
	funcs, methods = map[string]bool{}, map[string]bool{}
	files, _ := filepath.Glob("*.go")
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.IsExported() {
				if fn.Recv == nil {
					funcs[fn.Name.Name] = true
				} else {
					methods[fn.Name.Name] = true
				}
			}
		}
	}
	return funcs, methods
}

// sources is the text of every non-test Go file below dir, testdata left out.
func sources(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		b.Write(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}
