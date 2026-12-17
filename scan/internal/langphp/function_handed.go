package langphp

import (
	"regexp"
	"slices"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// These lines tell the reader and the model who can call a function that the project does
// not call: what hands it over, what ties its class to other code, and the imports of the
// packages that these lines name.

// noteObject keeps a line that makes an object which takes values, so that other code can
// run its methods later: $bus->dispatch(new Job($d)), or Job::dispatch($d) with a method
// that the project does not have.
func (s *phpSet) noteObject(u *phpFunctionUses, m *phpModule, n *sitter.Node) {
	var d *phpClassDecl
	switch n.Kind() {
	case "object_creation_expression":
		d = s.classOf(m, n, 0)
		if p := phpPartOf(n); p.Kind() == "argument" && p.Parent() != nil && p.Parent().Parent() != nil && s.calledFunction(m, p.Parent().Parent()) != nil {
			return // the project's own code gets the object
		}
		n = phpHandingCall(n)
	case "scoped_call_expression":
		if scope := phpField(n, "scope"); scope != nil {
			d = s.classNamed(m, phpText(m, scope), scope, false)
		}
	}
	if d == nil {
		return
	}
	if ctor := s.methodOf(d, "__construct"); ctor != nil && len(phpParameters(ctor.fn)) > 0 {
		u.objects[d] = append(u.objects[d], m.lineEvidence("function_handed_over", n))
	}
}

// classMarks returns the lines that tie a class to other code. They do not make a method
// an entry when the project calls it.
func (s *phpSet) classMarks(d *phpClassDecl) []analysis.Evidence {
	if d == nil {
		return nil
	}
	var out []analysis.Evidence
	if attributes := phpField(d.node, "attributes"); attributes != nil {
		out = append(out, d.module.evidence("function_mark", attributes))
	}
	for _, kind := range []string{"base_clause", "class_interface_clause"} {
		if n := firstChildOfKind(d.node, kind); n != nil {
			out = append(out, d.module.evidence("function_mark", n))
		}
	}
	return append(out, s.functionUses().objects[d]...)
}

// The entry holds 8 lines (analysis.NewFunctionEntry). The imports get a part of them.
const (
	phpHandedLines = 5
	phpImportLines = 3
)

var (
	phpWord     = regexp.MustCompile(`[A-Za-z_]\w*`)
	phpReceiver = regexp.MustCompile(`\$(?:this->)?(\w+)`)
)

// withImports adds the import lines of the names in the lines, and of the type of the
// object that gets the function: "use Psr\...\MessageBusInterface" for $this->bus->on(f).
func (s *phpSet) withImports(handed []analysis.Evidence) []analysis.Evidence {
	handed = slices.Clone(handed[:min(len(handed), phpHandedLines)])
	imports := 0
	seen := map[uintptr]bool{}
	for _, e := range slices.Clone(handed) {
		m := s.modules[e.Span.File]
		if m == nil || len(s.functionUses().imports[e.Span.File]) == 0 {
			continue
		}
		names := phpWord.FindAllString(e.Text, -1)
		if r := phpReceiver.FindStringSubmatch(e.Text); r != nil {
			variable := regexp.QuoteMeta(r[1])
			typed := regexp.MustCompile(`([\w\\]+)\s+\$` + variable + `\b|\$` + variable + `\s*=\s*(?:new\s+)?([\w\\]+)`)
			for _, t := range typed.FindAllSubmatch(m.src, -1) {
				names = append(names, phpWord.FindAllString(string(t[1])+" "+string(t[2]), -1)...)
			}
		}
		for _, n := range s.functionUses().imports[e.Span.File] {
			if imports < phpImportLines && !seen[n.Id()] && phpImports(phpText(m, n), names) {
				seen[n.Id()] = true
				imports++
				handed = append(handed, m.evidence("function_import", n))
			}
		}
	}
	return handed
}

// phpImports reports an import line that gives one of the names: use A\B; use A\C as B;
// use A\{B, C}; use function A\b.
func phpImports(line string, names []string) bool {
	for _, part := range strings.FieldsFunc(strings.TrimSuffix(strings.TrimSpace(line), ";"), func(c rune) bool { return c == ',' || c == '{' || c == '}' }) {
		words := strings.FieldsFunc(part, func(c rune) bool { return c == '\\' || c == ' ' || c == '\n' || c == '\t' })
		if len(words) > 0 && slices.Contains(names, words[len(words)-1]) {
			return true
		}
	}
	return false
}
