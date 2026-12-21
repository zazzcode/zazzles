package scanmeaning

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	pathpkg "path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What the test reads, each path whole, so the test selector knows which
// changes select this package: the Agent's reader of saved reports (the
// package that 350.13 keeps free of status decisions), the scanner, and the
// architecture page that names the owners. Other packages of the module are
// read only for the types that the two trees take from them.
const (
	agentReader   = "../../agent/internal/codescan"
	agentTree     = "../../agent"
	scannerTree   = "../../scan"
	decisionsPage = "../../.zazz/architecture/decisions.md"
)

// gatedWords are the words that no code of the Agent's reader may spell: the
// eight final statuses, the three check answers, and "sufficient" and
// "insufficient", the two saved protection words that mean nothing else.
//
// Not gated, because each is also a lawful word of something else, so a
// literal says nothing about a meaning: "protected" and "vulnerable", the
// other two saved protection words that ProtectionAnswer reads ("protected"
// is also a remediation state and the answer of several questions), and the
// count keys "vulnerable", "exposed", "review" and "protected" (Outcome.Key).
// ProtectionAnswer stays their one reader by review, and
// TestProtectionWordsHaveMeaning (scan/internal/judge) holds every written
// protection word to a meaning.
func gatedWords() []string {
	return append(FinalStatuses(), answerProtects, answerDoesNotProtect, answerNotJudged, "sufficient", "insufficient")
}

// allowed is every place of the Agent's reader that may spell a gated word
// outside a struct tag: one declaration of one file, inside the element with
// the given key when key is set, and only the listed words. Each entry is
// used, or the test fails. A tilde or a question mark in front of a word is a
// mark of the shape tables (wire_shape.go) and hides nothing from the gate.
var allowed = []struct {
	file, decl, key string
	words           []string
	why             string
}{
	{"wire_shape.go", "manifestObjectShapes", `"coverageEvidenceCountsFindingsByStatus"`, FinalStatuses(),
		"the closed key list of the run manifest's findings_by_status object, a shape check; nothing is decided by a key"},
	{"wire_native.go", "nativeRequiredFields", "reflect.TypeFor[savedSharedCounts]()", []string{statusPoorPractice, statusNotApplicable},
		"the required count keys of a shared place (Outcome.Key); two of the six are spelled like a status"},
	{"wire_protection.go", "supportedProtection", "", []string{statusProtected, "sufficient", statusNotApplicable},
		"the reader's own paired proof of a protection, which the contract excludes: it is a proof, not a meaning table. " +
			"Its not_applicable is the answer of the redaction question, no status"},
}

// owners lists each function that decisions.md names as the owner of a
// meaning ("One owner for each meaning") with the trees that must use it:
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
	"OutcomeByKey":         {true, false, "only the Agent reads a saved outcome key back (the rows of its saved pages); the scanner writes keys and reads statuses"},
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
	"Column":               {false, true, "the Agent's reader keeps keys; only pages and lists of the scanner have columns"},
	"Repair":               {true, true, ""},
	"RepairStatus":         {true, true, ""},
	"Active":               {true, true, ""},
	"Priority":             {true, true, ""},
	"Highest":              {false, false, "the Agent's owner report (agent/internal/review) asks it about a status of its log; the reader and the scanner order by priority and never ask for the first"},
	"CompareOutcomes":      {false, true, "the Agent's reader ranks its items with RankRepairHomes and reduces outcomes with Worst; it sorts no outcomes"},
	"Worst":                {true, true, ""},
	"Also":                 {false, true, "only the scanner names a second outcome beside the worst of a problem"},
	"SettingTarget":        {true, true, ""},
	"TierOf":               {false, true, "the Agent's reader takes the tier through CompareRepairHomes; the scanner's page asks for it to word an item"},
	"ImpactEntries":        {true, true, ""},
	"Affects":              {false, true, "the Agent's reader counts with ImpactEntries; the scanner also names the counted entries"},
	"CheckImpact":          {true, false, "impact_entries is a field of the Agent's responses, which its writer and the reader of its saved pages check; the scanner computes the number and reads none back"},
	"CompareRepairHomes":   {true, false, "the scanner takes its order from RankRepairHomes; the Agent also checks the order of a saved page"},
	"RankRepairHomes":      {true, true, ""},
}

// priorityPlace is a function outside this package that may use the number
// of Outcome.Priority other than as an argument of cmp.Compare.
type priorityPlace struct{ file, fn, why string }

// priorityPlaces is every such function, each with the reason. Each entry is
// used, or the test fails.
var priorityPlaces = []priorityPlace{
	{"scan/internal/report/html.go", "itemRank",
		"the sort rank of a route's records: it returns the priority of the record's outcome, or of the outcome whose place a group of outcomes takes; its callers only order by it"},
}

// notMeanings is every other exported function of this package, with the
// reason it owns no meaning of its own. An exported function is in owners,
// with a row in decisions.md, or here.
var notMeanings = map[string]string{
	"Outcomes":           "the six outcomes in column order, for a loop; what one means is asked of the outcome",
	"FinalStatuses":      "the closed list that FinalStatus reads, for a loop",
	"AssessmentStatuses": "the closed list that AssessmentStatus reads, for a loop",
}

// TestMeaningOwners is 350.13. No file of the Agent's reader spells a gated
// word (gatedWords) as a string literal, outside struct tags and the places
// that allowed names. Every exported function of this package is an owner
// that decisions.md names, or is listed as no meaning with the reason; and
// every owner is used by the trees its entry says. The file holds this one
// test, which the documentation lane of the test selector runs by name when
// decisions.md changes alone.
func TestMeaningOwners(t *testing.T) {
	t.Run("agent reader holds no meaning", func(t *testing.T) {
		gated := gatedWords()
		files, err := filepath.Glob(filepath.Join(agentReader, "*.go"))
		if err != nil || len(files) < 20 {
			t.Fatalf("agent reader files: %d %v", len(files), err)
		}
		hits := map[string]bool{}
		for _, name := range files {
			base := filepath.Base(name)
			if strings.HasSuffix(base, "_test.go") {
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
			for _, d := range f.Decls {
				var names []string
				switch d := d.(type) {
				case *ast.FuncDecl:
					names = []string{d.Name.Name}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						if v, ok := spec.(*ast.ValueSpec); ok {
							for _, id := range v.Names {
								names = append(names, id.Name)
							}
						}
					}
				}
				var keys []string // of the enclosing keyed elements, innermost last
				var stack []ast.Node
				ast.Inspect(d, func(n ast.Node) bool {
					if n == nil {
						if _, ok := stack[len(stack)-1].(*ast.KeyValueExpr); ok {
							keys = keys[:len(keys)-1]
						}
						stack = stack[:len(stack)-1]
						return true
					}
					stack = append(stack, n)
					if kv, ok := n.(*ast.KeyValueExpr); ok {
						keys = append(keys, types.ExprString(kv.Key))
					}
					lit, ok := n.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING || tags[lit] {
						return true
					}
					raw, err := strconv.Unquote(lit.Value)
					word := strings.TrimLeft(raw, "~?")
					if err != nil || !slices.Contains(gated, word) {
						return true
					}
					for i, a := range allowed {
						if a.file == base && slices.Contains(names, a.decl) && (a.key == "" || slices.Contains(keys, a.key)) && slices.Contains(a.words, word) {
							hits[fmt.Sprint(i, " ", word)] = true
							return true
						}
					}
					t.Errorf("%s: literal %q decides a meaning that internal/scanmeaning owns", fset.Position(lit.Pos()), raw)
					return true
				})
			}
		}
		for i, a := range allowed {
			if a.why == "" {
				t.Errorf("allowed %s %s: no reason", a.file, a.decl)
			}
			for _, word := range a.words {
				if !hits[fmt.Sprint(i, " ", word)] {
					t.Errorf("allowed %s %s %s: %q is not there any more; remove it from the entry", a.file, a.decl, a.key, word)
				}
			}
		}
	})

	t.Run("priorities are compared only here", func(t *testing.T) {
		// Which outcomes share a place is a meaning (Highest, Also, Worst).
		// One rule, not a list of the forms of a comparison: outside this
		// package the number of Priority goes straight into cmp.Compare, as
		// a sort key, and nowhere else. A comparison, a switch on it and a
		// variable that holds it all fail alike.
		used := map[int]bool{}
		for _, tree := range []string{agentTree, scannerTree} {
			for _, at := range priorityUses(t, tree) {
				if at.sortKey {
					continue
				}
				i := slices.IndexFunc(priorityPlaces, func(p priorityPlace) bool { return p.file == at.file && p.fn == at.fn })
				if i < 0 {
					t.Errorf("%s (%s): the priority of an outcome is used outside cmp.Compare; ask internal/scanmeaning (Highest, Worst, Also, CompareOutcomes)", at.pos, at.fn)
					continue
				}
				used[i] = true
			}
		}
		for i, p := range priorityPlaces {
			if p.why == "" {
				t.Errorf("priorityPlaces %s %s: no reason", p.file, p.fn)
			}
			if !used[i] {
				t.Errorf("priorityPlaces %s %s: no priority is used there any more; remove the entry", p.file, p.fn)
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

	t.Run("each exported function is an owner or says why not", func(t *testing.T) {
		exported := declared(t)
		for name := range exported {
			_, owner := owners[name]
			why, not := notMeanings[name]
			switch {
			case owner && not:
				t.Errorf("%s is in owners and in notMeanings", name)
			case !owner && !not:
				t.Errorf("%s is exported: add it to owners with a row in decisions.md, or to notMeanings with the reason", name)
			case not && why == "":
				t.Errorf("%s: notMeanings needs a reason", name)
			}
		}
		for name := range owners {
			if !exported[name] {
				t.Errorf("owners lists %s, which is no exported function or method of internal/scanmeaning", name)
			}
		}
		for name := range notMeanings {
			if !exported[name] {
				t.Errorf("notMeanings lists %s, which is no exported function or method of internal/scanmeaning", name)
			}
		}
	})

	t.Run("a package is checked once", func(t *testing.T) {
		// Four correct packages without a stand-in, in the order of the
		// walk: a imports d, d imports b, and c hands a value of a type of b
		// to a function of d. So b and d are loaded as imports before the
		// walk reaches them. Were b checked again there, c would see a second
		// b.T beside the b.T of d and fail, although it is correct.
		root := t.TempDir()
		for name, src := range map[string]string{
			"a": `package a; import "example.test/m/d"; var _ = d.Take`,
			"b": `package b; type T struct{}; func New() T { return T{} }`,
			"c": `package c; import ("example.test/m/b"; "example.test/m/d"); var _ = d.Take(b.New())`,
			"d": `package d; import "example.test/m/b"; func Take(t b.T) b.T { return t }`,
		} {
			if err := os.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, name, name+".go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		l := &loader{fset: token.NewFileSet(), module: "example.test/m", root: root, pkgs: map[string]*types.Package{}}
		for _, name := range []string{"a", "b", "c", "d"} {
			info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
			files, err := l.check("example.test/m/"+name, filepath.Join(root, name), info)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			// The walk gets the files of the one check, and the uses are
			// of names in those files.
			inFiles := 0
			for id := range info.Uses {
				if len(files) == 1 && files[0].Pos() <= id.Pos() && id.Pos() < files[0].End() {
					inFiles++
				}
			}
			if l.pkgs["example.test/m/"+name] == nil || inFiles == 0 || inFiles != len(info.Uses) {
				t.Errorf("%s: %d files, %d uses, %d of them in the files", name, len(files), len(info.Uses), inFiles)
			}
		}
	})

	t.Run("each owner is used where its entry says", func(t *testing.T) {
		agent, scan := usedBy(t, agentReader), usedBy(t, scannerTree)
		for name, o := range owners {
			if (!o.agent || !o.scan) && o.why == "" {
				t.Errorf("%s: a tree that does not use it needs a reason", name)
			}
			if got := agent[name] != ""; got != o.agent {
				t.Errorf("%s: used by the Agent's reader %v (%s), want %v", name, got, agent[name], o.agent)
			}
			if got := scan[name] != ""; got != o.scan {
				t.Errorf("%s: used by the scanner %v (%s), want %v", name, got, scan[name], o.scan)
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

// declared lists the exported functions and methods of this package by name.
// One name is one function: a function and a method that share a name fail.
func declared(t *testing.T) map[string]bool {
	t.Helper()
	names := map[string]bool{}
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
				if names[fn.Name.Name] {
					t.Errorf("%s is declared twice; owners names a function by its bare name", fn.Name.Name)
				}
				names[fn.Name.Name] = true
			}
		}
	}
	return names
}

// usedBy type-checks every package below dir, test files and testdata left
// out, and returns each exported function or method of this package that
// their code names, with the first place. A name in a comment, and a method
// of the same name on another type, is no use: the type checker resolves each
// name to its declaration.
func usedBy(t *testing.T, dir string) map[string]string {
	t.Helper()
	used := map[string]string{}
	eachPackage(t, dir, func(fset *token.FileSet, _ []*ast.File, info *types.Info) {
		for id, obj := range info.Uses {
			if !ownFunc(obj) {
				continue
			}
			if at := fset.Position(id.Pos()).String(); used[obj.Name()] == "" || at < used[obj.Name()] {
				used[obj.Name()] = at
			}
		}
	})
	return used
}

// priorityUse is one call of Outcome.Priority: the file from the root of the
// module, the function it is in, and whether the call is itself an argument
// of cmp.Compare.
type priorityUse struct {
	pos, file, fn string
	sortKey       bool
}

// priorityUses lists every call of Outcome.Priority below dir, test files
// left out. The type checker names the method and cmp.Compare, so another
// Priority and another Compare are neither.
func priorityUses(t *testing.T, dir string) []priorityUse {
	t.Helper()
	root, err := filepath.Abs(filepath.Dir(scannerTree))
	if err != nil {
		t.Fatal(err)
	}
	var uses []priorityUse
	eachPackage(t, dir, func(fset *token.FileSet, files []*ast.File, info *types.Info) {
		for _, f := range files {
			var stack []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					stack = stack[:len(stack)-1]
					return true
				}
				stack = append(stack, n)
				sel, ok := n.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Priority" || !ownFunc(info.Uses[sel.Sel]) {
					return true
				}
				// stack: ..., the user of the number, the call, sel. A
				// method value (no call) is a use outside cmp.Compare.
				use := priorityUse{pos: fset.Position(sel.Pos()).String()}
				if abs, err := filepath.Abs(fset.Position(sel.Pos()).Filename); err == nil {
					if rel, err := filepath.Rel(root, abs); err == nil {
						use.file = filepath.ToSlash(rel)
					}
				}
				for _, outer := range stack {
					if fn, ok := outer.(*ast.FuncDecl); ok {
						use.fn = fn.Name.Name
					}
				}
				if len(stack) >= 3 {
					call, isCall := stack[len(stack)-2].(*ast.CallExpr)
					user, isUser := stack[len(stack)-3].(*ast.CallExpr)
					if isCall && call.Fun == sel && isUser && slices.Contains(user.Args, ast.Expr(call)) {
						if fun, ok := user.Fun.(*ast.SelectorExpr); ok {
							obj, _ := info.Uses[fun.Sel].(*types.Func)
							use.sortKey = obj != nil && obj.Pkg() != nil && obj.Pkg().Path() == "cmp" && obj.Name() == "Compare"
						}
					}
				}
				uses = append(uses, use)
				return true
			})
		}
	})
	return uses
}

// ownFunc reports an exported function or method of this package.
func ownFunc(obj types.Object) bool {
	fn, ok := obj.(*types.Func)
	return ok && fn.Exported() && fn.Pkg() != nil && fn.Pkg().Path() == reflect.TypeFor[Outcome]().PkgPath()
}

// eachPackage type-checks every package below dir, test files and testdata
// left out, and hands each to visit with its files and the uses of its names.
func eachPackage(t *testing.T, dir string, visit func(*token.FileSet, []*ast.File, *types.Info)) {
	t.Helper()
	self := reflect.TypeFor[Outcome]().PkgPath()
	module, ok := strings.CutSuffix(self, "/internal/scanmeaning")
	if !ok {
		t.Fatalf("package path %s", self)
	}
	fset := token.NewFileSet()
	l := &loader{fset: fset, module: module, root: filepath.Dir(scannerTree), std: importer.ForCompiler(fset, "source", nil), pkgs: map[string]*types.Package{}}
	packages := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if d.Name() == "testdata" {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(l.root, path)
		if err != nil {
			return err
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
		files, err := l.check(module+"/"+filepath.ToSlash(rel), path, info)
		if err != nil {
			var none *build.NoGoError
			if errors.As(err, &none) {
				return nil
			}
			return err
		}
		packages++
		visit(fset, files, info)
		return nil
	})
	if err != nil || packages == 0 {
		t.Fatalf("%s: %d packages, %v", dir, packages, err)
	}
}

// loader type-checks packages of this module from their source. The standard
// library is imported from source too; a package outside both is an empty
// stand-in, and what cannot be resolved because of it is no use of this
// package. So that "not used" never means "not resolved", a type error is
// passed over only in a package that imports a stand-in, itself or through
// another package of the module, and never in a strict package. Any other
// type error fails, as does a standard-library package that cannot be
// imported.
type loader struct {
	fset         *token.FileSet
	module, root string
	std          types.Importer
	pkgs         map[string]*types.Package
	soft         map[string]bool        // stand-ins, and the packages checked with one
	softImports  int                    // imports of a soft package so far
	failed       []string               // what makes the check untrustworthy
	infos        map[string]*types.Info // of each package of the module, from its one check
	files        map[string][]*ast.File // and its files, whose names the info is about
}

// strict is the packages that must type-check whole, from the root of the
// module: the reader that the test is about, and the owner itself.
var strict = []string{"agent/internal/codescan", "internal/scanmeaning"}

func (l *loader) Import(path string) (*types.Package, error) {
	if p := l.pkgs[path]; p != nil {
		if l.soft[path] {
			l.softImports++
		}
		return p, nil
	}
	if rel, ok := strings.CutPrefix(path, l.module+"/"); ok {
		if _, err := l.check(path, filepath.Join(l.root, filepath.FromSlash(rel)), nil); err != nil {
			return nil, err
		}
		return l.pkgs[path], nil
	}
	if first, _, _ := strings.Cut(path, "/"); !strings.Contains(first, ".") {
		p, err := l.std.Import(path)
		if err == nil {
			l.pkgs[path] = p
			return p, nil
		}
		l.failed = append(l.failed, fmt.Sprintf("standard-library package %s is not imported: %v", path, err))
	}
	p := types.NewPackage(path, pathpkg.Base(path))
	p.MarkComplete()
	l.pkgs[path] = p
	if l.soft == nil {
		l.soft = map[string]bool{}
	}
	l.soft[path] = true
	l.softImports++
	return p, nil
}

// check type-checks the package in dir and returns its files. A type error
// fails the check, unless the package imports a stand-in and is not strict
// (see loader); the first failure is returned by every later check.
func (l *loader) check(path, dir string, info *types.Info) ([]*ast.File, error) {
	// Each package is checked once. A second check would make a second
	// types.Package, and a package checked before would hold the first: one
	// type would then be two. A package that the walk reaches after another
	// imported it gets the files and the uses of that first check.
	if first := l.infos[path]; first != nil {
		if info != nil {
			*info = *first
		}
		return l.files[path], nil
	}
	if info == nil {
		info = &types.Info{Uses: map[*ast.Ident]types.Object{}}
	}
	bp, err := build.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, name := range append(bp.GoFiles, bp.CgoFiles...) {
		f, err := parser.ParseFile(l.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	var typeErrors []string
	before := l.softImports
	conf := types.Config{Importer: l, FakeImportC: true, Error: func(err error) { typeErrors = append(typeErrors, err.Error()) }}
	p, _ := conf.Check(path, l.fset, files, info)
	withSoft := l.softImports > before
	if withSoft {
		l.soft[path] = true
	}
	if rel := strings.TrimPrefix(path, l.module+"/"); len(typeErrors) > 0 && (!withSoft || slices.Contains(strict, rel)) {
		l.failed = append(l.failed, fmt.Sprintf("%s does not type-check: %s", rel, typeErrors[0]))
	}
	if l.infos == nil {
		l.infos, l.files = map[string]*types.Info{}, map[string][]*ast.File{}
	}
	l.infos[path], l.files[path] = info, files
	if len(l.failed) > 0 {
		l.pkgs[path] = p // checked once, whatever comes of it
		return nil, errors.New(strings.Join(l.failed, "; "))
	}
	l.pkgs[path] = p
	return files, nil
}
