package langjava

import (
	"bytes"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// Only source facts survive the file's tree. A private method can be called
// from within its top-level class, including the classes nested inside it.
type registrationCollector struct {
	uses    parse.ValueUses
	names   map[analysis.Span]string
	calls   map[analysis.Span]callExtent
	digests map[string]string
}

type callExtent struct {
	first, last int
}

func (r *registrationCollector) collect(s *source, root *sitter.Node, methods map[int]analysis.Callable) {
	// Java processes Unicode escapes before tokenization. The syntax tree
	// alone cannot rule out a hidden declaration or invocation in that case.
	if bytes.Contains(s.raw, []byte(`\u`)) {
		r.unread(s.file.Span.File, parse.UnreadFailed)
		return
	}
	file := registrationFile{src: s, classes: make(map[string]bool), methods: methods}
	top := parse.Children(root)
	for _, node := range top {
		switch node.Kind() {
		case "class_declaration", "interface_declaration", "annotation_type_declaration", "enum_declaration", "record_declaration":
			name := s.text(node.ChildByFieldName("name"))
			_, duplicate := file.classes[name]
			file.classes[name] = !duplicate && node.Kind() == "class_declaration"
		case "import_declaration":
			for _, path := range parse.Children(node) {
				if path.Kind() == "scoped_identifier" {
					file.classes[s.text(path.ChildByFieldName("name"))] = false
				}
			}
		}
	}
	before := len(r.uses.Uses)
	for _, node := range top {
		if node.Kind() == "class_declaration" && file.classes[s.text(node.ChildByFieldName("name"))] {
			file.readClass(r, node)
		}
	}
	if len(r.uses.Uses) > before {
		if r.digests == nil {
			r.digests = make(map[string]string)
		}
		r.digests[s.file.Span.File] = s.file.SHA256
	}
}

// Java annotations lie within their definitions, or on the class for a servlet.
// Give the shared collector both marks for every handler. Its folder can contribute to a candidate in
// a different file even if this controller has no handoffs of its own.
func (r *registrationCollector) handler(m *method, h handler) {
	c := m.class
	at := m.callable.Definition.Span
	r.uses.Add(parse.ValueUse{Definition: at, DefinitionKind: parse.ValueMethod, Site: parse.SiteMark, HandedTo: parse.HandedMark, Line: h.registration.Span})
	r.uses.Add(parse.ValueUse{Definition: parse.Span(at.File, c.node), DefinitionKind: parse.ValueClass, Site: parse.SiteMark, HandedTo: parse.HandedMark, Line: parse.Span(at.File, c.mark)})
}

func (r *registrationCollector) unread(file, reason string) {
	r.uses.Unread(file, reason)
}

func (r *registrationCollector) save(out *analysis.AnalysisReport) parse.Registrations {
	if len(r.digests) == 0 { // No file supplied a handoff. Controller marks alone give no rows.
		return parse.Registrations{}
	}
	r.uses.Sort()
	facts := parse.RegistrationFacts{
		Called: func(def, line analysis.Span) bool {
			c, ok := r.calls[def]
			return ok && (c.first < line.StartByte || c.last > line.EndByte)
		},
		Name: func(def analysis.Span) *string {
			if name, ok := r.names[def]; ok {
				return &name
			}
			return nil
		},
		Digest: func(file string) (string, bool) {
			sha, ok := r.digests[file]
			return sha, ok
		},
	}
	g := parse.CollectRegistrations(out, &r.uses, facts)
	parse.SavedRegistrations(out, g, facts)
	return g
}
