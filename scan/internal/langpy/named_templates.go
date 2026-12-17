package langpy

import (
	"path"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A call that names a template file of the project and hands values over renders that
// file with them. Flask, Django, FastAPI and Jinja loaders all keep templates in a folder
// named templates beside the code, so the file is looked up there by its name; no
// framework is named. render(request, 'polls/x.html', {'q': q}) and
// templates.TemplateResponse('x.html', {'request': request, 'q': q}) are both read so.

// templateFileExt lists the endings of template files whose outputs are HTML.
var templateFileExt = map[string]bool{".html": true, ".htm": true, ".xhtml": true, ".xml": true, ".svg": true, ".jinja": true, ".jinja2": true, ".j2": true}

// namedTemplate returns the template that the call names, read from the project.
func (f *pythonFlow) namedTemplate(n *sitter.Node) (analysis.Evidence, bool) {
	try := func(a *sitter.Node) (analysis.Evidence, bool) {
		name, ok := pyLiteral(f.module, a)
		if v, bound := f.env[pyText(f.module, a)]; !ok && a.Kind() == "identifier" && bound && v.constant && len(v.deps) == 0 {
			name, ok = v.literal, true // a name that a function of the project got
		}
		if !ok || !templateFileExt[strings.ToLower(path.Ext(name))] || strings.ContainsAny(name, "\n{") {
			return analysis.Evidence{}, false
		}
		return f.set.templateFile(name)
	}
	for _, a := range pyArgs(n) {
		if e, ok := try(a); ok {
			return e, true
		}
	}
	for _, key := range []string{"template_name", "name", "template"} {
		if a := pyKeywordIn(f.module, n, key); a != nil {
			if e, ok := try(a); ok {
				return e, true
			}
		}
	}
	return analysis.Evidence{}, false
}

// templateFile finds name in a folder named templates: beside a module of the project or
// above it, then at the root. The first in path order wins, so the result is stable.
func (s *pythonSet) templateFile(name string) (analysis.Evidence, bool) {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	dirs := map[string]bool{".": true}
	for file := range s.modules {
		for d := path.Dir(file); ; d = path.Dir(d) {
			dirs[d] = true
			if d == "." || d == "/" {
				break
			}
		}
	}
	list := make([]string, 0, len(dirs))
	for d := range dirs {
		list = append(list, d)
	}
	sort.Strings(list)
	for _, d := range list {
		if e, ok := s.text.Read(path.Join(d, "templates", name)); ok {
			return e, true
		}
	}
	return analysis.Evidence{}, false
}

// projectCallee reports that the call goes to a function of the project. That function is
// followed, with the template name it gets, and not read as a call that renders.
func (f *pythonFlow) projectCallee(fn *sitter.Node, name string) bool {
	if v, ok := f.env[name]; ok && (v.callable != nil || len(v.others) > 0) {
		return true
	}
	root := strings.Split(name, ".")[0]
	if v, shadow := f.env[root]; shadow {
		if fn.Kind() == "attribute" && pyText(f.module, fn.ChildByFieldName("object")) == root {
			return v.methods[pyText(f.module, fn.ChildByFieldName("attribute"))] != nil
		}
		return false
	}
	target, key := f.set.resolve(f.module, name, 0)
	return target != nil && target.funcs[key] != nil
}

// renderNamed reads the template that the call names, with the keywords and the fields of
// the dictionaries the call hands over. It reports whether the call names one.
func (f *pythonFlow) renderNamed(n *sitter.Node) bool {
	file, ok := f.namedTemplate(n)
	if fn := n.ChildByFieldName("function"); !ok || fn == nil || f.projectCallee(fn, pyText(f.module, fn)) {
		return false
	}
	locals := f.templateLocals(n)
	for _, key := range []string{"template_name", "name", "template"} {
		delete(locals, key)
	}
	for _, a := range pyArgs(n) {
		if a.Kind() != "dictionary" && a.Kind() != "identifier" {
			continue
		}
		v := f.eval(a)
		for k, field := range v.fields {
			if _, set := locals[k]; !set {
				locals[k] = field
			}
		}
	}
	if len(locals) == 0 {
		// get_template('a.html') hands no values over: the call that renders comes later.
		return false
	}
	auto := true
	switch strings.ToLower(path.Ext(file.Span.File)) {
	case ".jinja", ".jinja2", ".j2":
		auto = false // autoescape of a Jinja environment is set in code that is not read here
	}
	f.settledQuiet = true
	f.templateOutputs(n, file, locals, auto)
	f.settledQuiet = false
	return true
}

// parentEscapes reports that the templates the text extends, up to pyExtendsLevels of
// them, can be read and do not change escaping, so its outputs keep the escaping of the
// child. A parent that cannot be read, or a chain that goes on, leaves escaping unknown.
func (f *pythonFlow) parentEscapes(command string) bool {
	for level := 0; level < pyExtendsLevels; level++ {
		name, ok := strings.CutPrefix(command, "extends ")
		if !ok {
			return false
		}
		name = strings.Trim(strings.TrimSpace(name), `"'`)
		parent, found := f.set.templateFile(name)
		if !found || strings.Contains(parent.Text, "autoescape") {
			return false
		}
		command = ""
		for _, tag := range pythonJinjaTag.FindAllStringSubmatch(parent.Text, -1) {
			if c := strings.TrimSpace(tag[1]); strings.HasPrefix(c, "extends ") {
				command = c
				break
			}
		}
		if command == "" {
			return true
		}
	}
	return false
}

// pyExtendsLevels is how many templates up an extends chain is read.
const pyExtendsLevels = 4
