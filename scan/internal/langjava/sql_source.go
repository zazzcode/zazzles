package langjava

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

func (f *invocation) attachSQLSource(m *method, u *analysis.CandidateUse) {
	s := m.class.src
	if s.sqlSource == nil {
		file := parse.SourceFile{Root: s.root, Bindings: &parse.Bindings{}, Src: s.raw, Hash: s.file.SHA256, Name: func(n *sitter.Node, parent, field string) bool {
			return n.Kind() == "identifier" && field != "name" && field != "field"
		}}.Indexed()
		s.sqlSource = &file
	}
	gaps := parse.AttachSQLTextSource(u, nil, parse.EntryRoute{}, func(name string) (parse.SourceFile, bool) { return *s.sqlSource, name == s.file.Span.File })
	c := u.Completeness
	c.Coverage = append(c.Coverage, gaps...)
	c.Judged = append(c.Judged, gaps...)
	for i := range u.Context {
		e := &u.Context[i]
		a, b := e.Span.StartByte, e.Span.EndByte
		if e.ModelText == "" && e.Span.File == s.file.Span.File && a >= 0 && b <= len(s.raw) && a < b && string(s.raw[a:b]) == e.Text {
			s.project(e)
		}
	}
}
