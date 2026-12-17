package langphp

import (
	"slices"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// enclosedValues returns what a closure that is read as an entry captures from the
// parameters of a function around it that the project does not call:
//
//	return function (App $app, array $settings) {
//	    $bin = $settings['convert_bin'];
//	    $app->get('/thumb', function ($request, $response) use ($bin) { exec($bin . ' a.png'); });
//	};
//
// Code outside the project gives that function its parameters, so what comes from them is
// data from outside in the closure too, with the limit of a function whose caller was not
// read. The outermost such function is read once, with a state of its own, only for what
// its closures capture.
func (s *phpSet) enclosedValues(h phpFunction) map[string]phpValue {
	if !phpIsClosure(h.fn) {
		return nil
	}
	var outer *sitter.Node
	for p := h.fn.Parent(); p != nil; p = p.Parent() {
		if phpIsFunction(p) && len(phpParameters(p)) > 0 && len(s.functionUses().of(phpFunctionPlace(h.module, p)).calls) == 0 {
			outer = p
		}
	}
	if outer == nil {
		return nil
	}
	key := phpFunctionPlace(h.module, outer)
	if s.enclosed == nil {
		s.enclosed = map[string]map[string]map[string]phpValue{}
	}
	captures, ok := s.enclosed[key]
	if !ok {
		captures = s.readEnclosing(phpFunction{module: h.module, fn: outer, class: s.classAt(h.module, outer)})
		s.enclosed[key] = captures
	}
	limit := analysis.FunctionOrigin(parse.Span(h.module.file, outer))
	out := map[string]phpValue{}
	for name, v := range captures[h.key()] {
		if name != "this" && len(v.deps) > 0 {
			v.gaps = append(slices.Clip(v.gaps), limit)
			out[name] = v
		}
	}
	return out
}

// readEnclosing reads a function with outside data in its parameters and returns what its
// closures capture. Its records are not kept, and a failure leaves nothing.
func (s *phpSet) readEnclosing(h phpFunction) (captures map[string]map[string]phpValue) {
	defer func() {
		if recover() != nil {
			captures = nil
		}
	}()
	r, work, m := s.forRoots(), 0, h.module
	f := &phpFlow{
		configuredLogs: &parse.ConfiguredLogging{}, set: r, module: m, entry: analysis.EntryPoint{ID: "enclosing"},
		report: &analysis.AnalysisReport{Entries: []analysis.EntryPoint{}, Uses: []analysis.CandidateUse{}, Gaps: []analysis.Gap{}},
		env:    map[string]phpValue{}, globals: map[string]phpValue{}, work: &work, stack: map[string]bool{}, constants: map[string]string{},
		entryModule: m, entryModuleRoot: h.fn, class: h.class, symfony: s.symfonyProjectOf(m.file), services: map[string]phpValue{}, general: true,
		capture: map[string]map[string]phpValue{},
	}
	for _, p := range phpParameters(h.fn) {
		f.env[phpVarName(m, phpField(p, "name"))] = f.outsideParameter(p, "", "parameter")
	}
	if body := phpField(h.fn, "body"); h.fn.Kind() == "arrow_function" {
		f.eval(body)
	} else {
		f.block(body)
	}
	return f.capture
}
