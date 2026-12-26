package langpy

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// A call that names a template file of the project and hands values over renders that
// file with them. Flask, Django, FastAPI and Jinja loaders all keep templates in a folder
// named templates beside the code, so the file is looked up there by its name; no
// framework is named. render(request, 'polls/x.html', {'q': q}) and
// templates.TemplateResponse('x.html', {'request': request, 'q': q}) are both read so.

// templateFileExt lists the endings of template files whose outputs are HTML.
var templateFileExt = map[string]bool{".html": true, ".htm": true, ".xhtml": true, ".xml": true, ".svg": true, ".jinja": true, ".jinja2": true, ".j2": true}

// namedTemplate returns the templates that the call names, read from the project, and their names. A name
// from a lookup in a table of constants is any of its values: every one is read, or none.
// guessed reports a name that a function gives which another import can replace.
func (f *pythonFlow) namedTemplate(n *sitter.Node) (files []analysis.Evidence, names []string, guessed, named bool) {
	try := func(a *sitter.Node) ([]analysis.Evidence, []string, bool) {
		name, ok := pyLiteral(f.module, a)
		names := []string{name}
		if v, bound := f.env[pyText(f.module, a)]; !ok && a.Kind() == "identifier" && bound && v.constant && len(v.deps) == 0 {
			// a name that a function of the project got, or one of a table
			names, ok, guessed = []string{v.literal}, true, v.guessed
			if len(v.choices) > 0 {
				names = v.choices
			}
		}
		if !ok {
			names, ok = f.lookupTexts(a)
		}
		if !ok {
			return nil, nil, false
		}
		files := []analysis.Evidence{}
		for _, name := range names {
			if !templateFileExt[strings.ToLower(path.Ext(name))] || strings.ContainsAny(name, "\n{") {
				return nil, nil, false
			}
			file, found := f.set.templateFile(name)
			if !found {
				return nil, nil, false
			}
			files = append(files, file)
		}
		return files, names, true
	}
	for _, a := range pyArgs(n) {
		if e, names, ok := try(a); ok {
			return e, names, guessed, true
		}
	}
	for _, key := range []string{"template_name", "name", "template"} {
		if a := pyKeywordIn(f.module, n, key); a != nil {
			if e, names, ok := try(a); ok {
				return e, names, guessed, true
			}
		}
	}
	return nil, nil, false, false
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

// renderNamed reads the template that the call names, with the values the call hands over
// (handedOver). It reports whether the call names one; when it does not, or when a value
// cannot be read into the template's names, the call keeps its data on its way. The last results
// are the names of the template and the values that it gets.
func (f *pythonFlow) renderNamed(n *sitter.Node) (bool, pythonValue, []string, []pageHanded) {
	files, names, guessed, ok := f.namedTemplate(n)
	if fn := n.ChildByFieldName("function"); !ok || fn == nil || f.projectCallee(fn, pyText(f.module, fn)) {
		return false, pythonValue{}, nil, nil
	}
	locals, rest, mapped, ok := f.handedOver(n)
	if !ok || len(locals) == 0 {
		// get_template('a.html') hands no values over: the call that renders comes later.
		return false, pythonValue{}, nil, nil
	}
	f.settledQuiet = !guessed
	f.templateUsed = map[string]bool{}
	for _, file := range files {
		auto := true
		switch strings.ToLower(path.Ext(file.Span.File)) {
		case ".jinja", ".jinja2", ".j2":
			auto = false // autoescape of a Jinja environment is set in code that is not read here
		}
		f.templateOutputs(n, file, locals, auto)
	}
	f.settledQuiet = false
	whole := true
	for _, file := range files {
		whole = whole && f.templateWhole(file.Text, locals, 0)
	}
	for _, k := range slices.Sorted(maps.Keys(locals)) {
		if v := locals[k]; len(v.deps) > 0 && (!whole || !f.templateUsed[k] && !mapped[k]) { // a mapping handed over gives its fields
			rest = pyCombine(rest, v)
		}
	}
	handed := f.localValues(locals, mapped)
	f.templateUsed = nil
	if len(names) > 1 {
		names = nil // a table of pages: nobody says which one it is
	}
	return true, rest, names, handed
}

// localValues are the values that a template gets. mapped
// are names of whole dictionaries, whose fields have names of their own.
func (f *pythonFlow) localValues(locals map[string]pythonValue, mapped map[string]bool) (out []pageHanded) {
	for _, k := range slices.Sorted(maps.Keys(locals)) {
		if !mapped[k] {
			out = append(out, pageHanded{Name: k, Value: locals[k], Read: f.templateUsed[k]})
		}
	}
	return out
}

// handedOver is what a call that names a template gives the template: each keyword under
// its name, and the fields of each dictionary handed over, by position or by keyword
// (render(request, 'x.html', {'q': q}), render(request, 'x.html', context={'q': q})), where
// no keyword has the name. Only names, literals and dictionaries are read so; ok is false
// when a value is anything else (a call, dict(...), a splat, a name whose value is not
// known): its fields are not known, and the template is not read by name.
func (f *pythonFlow) handedOver(n *sitter.Node) (map[string]pythonValue, pythonValue, map[string]bool, bool) {
	m := f.module
	type handed struct {
		key   string
		value *sitter.Node
	}
	values := []handed{}
	args := n.ChildByFieldName("arguments")
	for i := uint(0); args != nil && i < args.NamedChildCount(); i++ {
		a, key := args.NamedChild(i), ""
		if a.Kind() == "comment" {
			continue
		}
		if a.Kind() == "keyword_argument" {
			key, a = pyText(m, a.ChildByFieldName("name")), a.ChildByFieldName("value")
		}
		if a == nil {
			return nil, pythonValue{}, nil, false
		}
		if _, table := f.lookupTexts(a); table {
			continue // the name of the template
		}
		switch a.Kind() {
		case "string", "concatenated_string", "integer", "float", "true", "false", "none":
		case "dictionary":
			for j := uint(0); j < a.NamedChildCount(); j++ {
				if a.NamedChild(j).Kind() == "dictionary_splat" {
					return nil, pythonValue{}, nil, false
				}
			}
		case "identifier", "attribute":
			if f.eval(a).unknown {
				return nil, pythonValue{}, nil, false
			}
		default:
			return nil, pythonValue{}, nil, false
		}
		values = append(values, handed{key, a})
	}
	locals := map[string]pythonValue{}
	mappings := []pythonValue{}
	var rest pythonValue
	mapped := map[string]bool{}
	for _, h := range values {
		v := f.eval(h.value)
		whole := h.key == "" && v.fields == nil
		if h.value.Kind() == "dictionary" {
			for j := uint(0); j < h.value.NamedChildCount(); j++ {
				if _, lit := pyLiteral(m, h.value.NamedChild(j).ChildByFieldName("key")); !lit {
					whole = true
				}
			}
		}
		if whole && len(v.deps) > 0 {
			rest = pyCombine(rest, v)
		}
		if h.key != "" {
			locals[h.key] = v
		}
		if v.fields != nil {
			mapped[h.key] = true
			mappings = append(mappings, v)
		}
	}
	for _, key := range []string{"template_name", "name", "template"} {
		delete(locals, key)
	}
	for _, v := range mappings {
		for k, field := range v.fields {
			if _, set := locals[k]; !set {
				locals[k] = field
			}
		}
	}
	return locals, rest, mapped, true
}

// parentContext is the HTML context of the output at the position at of a template that
// extends others (command is its extends tag). The output stands in a block; the parents,
// up to pyExtendsLevels of them, are read for the place of that block, and the context is
// that of the place followed by the text of the block before the output. A parent that
// cannot be read or that changes escaping, an output outside a block, a block that no
// parent places, or a chain that goes on, leaves the context unknown.
func (f *pythonFlow) parentContext(command, text string, at int) (string, bool) {
	block, from, ok := pyOuterBlock(text, at)
	if !ok {
		return "", false
	}
	prefix := text[from:at]
	for level := 0; level < pyExtendsLevels; level++ {
		name, ok := strings.CutPrefix(command, "extends ")
		if !ok {
			return "", false
		}
		name = strings.Trim(strings.TrimSpace(name), `"'`)
		parent, found := f.set.templateFile(name)
		if !found || strings.Contains(parent.Text, "autoescape") {
			return "", false
		}
		command = ""
		for _, tag := range pythonJinjaTag.FindAllStringSubmatch(parent.Text, -1) {
			if c := pyTagCommand(tag[1]); strings.HasPrefix(c, "extends ") {
				command = c
				break
			}
		}
		at, ok := pyBlockAt(parent.Text, block)
		switch {
		case ok && command == "":
			return parse.HTMLOutputContext(parent.Text[:at] + prefix), true
		case ok:
			// A block inside another block of a parent that extends one more is placed
			// with that block; a block at the top of it replaces the same block above.
			if outer, start, inside := pyOuterBlock(parent.Text, at); inside {
				block, prefix = outer, parent.Text[start:at]+prefix
			}
		case command == "":
			return "", false
		}
	}
	return "", false
}

// pyTagCommand is the command of a template tag without whitespace control.
func pyTagCommand(tag string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(tag), "-+"))
}

// pyOuterBlock is the outermost block open at the position at of a template: its name and
// where its text starts.
func pyOuterBlock(text string, at int) (string, int, bool) {
	type open struct {
		name string
		from int
	}
	stack := []open{}
	for _, m := range pythonJinjaTag.FindAllStringSubmatchIndex(text[:at], -1) {
		fields := strings.Fields(pyTagCommand(text[m[2]:m[3]]))
		switch {
		case len(fields) >= 2 && fields[0] == "block":
			stack = append(stack, open{fields[1], m[1]})
		case len(fields) >= 1 && fields[0] == "endblock" && len(stack) > 0:
			stack = stack[:len(stack)-1]
		}
	}
	if len(stack) == 0 {
		return "", 0, false
	}
	return stack[0].name, stack[0].from, true
}

// pyBlockAt is the position of the tag that opens the block name in a template.
func pyBlockAt(text, name string) (int, bool) {
	for _, m := range pythonJinjaTag.FindAllStringSubmatchIndex(text, -1) {
		if fields := strings.Fields(pyTagCommand(text[m[2]:m[3]])); len(fields) >= 2 && fields[0] == "block" && fields[1] == name {
			return m[0], true
		}
	}
	return 0, false
}

// pyExtendsLevels is how many templates up an extends chain is read.
const pyExtendsLevels = 4

// pyWholeTags are the tags that pull in no other text and write no value.
var pyWholeTags = map[string]bool{"block": true, "endblock": true, "extends": true, "autoescape": true, "endautoescape": true,
	"comment": true, "endcomment": true, "load": true, "csrf_token": true, "if": true, "elif": true, "else": true, "endif": true}

// pyTemplateComment is a {# … #} comment of Jinja or Django.
var pyTemplateComment = regexp.MustCompile(`(?s)\{#.*?#\}`)

// pyPlainOutput is an output that the reader reads: a field and filters with literal arguments.
var pyPlainOutput = regexp.MustCompile(`^[A-Za-z_]\w*(?:\.\w+)*(?:\s*\|\s*\w+(?::\s*(?:"[^"]*"|'[^']*'|[\d.]+))?)*$`)

// templateWhole reports a template read whole: each tag is one of pyWholeTags, each
// output is plain, and each parent is read whole and writes no value handed over.
func (f *pythonFlow) templateWhole(text string, locals map[string]pythonValue, level int) bool {
	for _, c := range pyTemplateComment.FindAllString(text, -1) {
		if strings.Contains(c[2:], "{%") || strings.Contains(c[2:], "{{") {
			return false // a tag or an output inside a comment may hide where the next one starts
		}
	}
	extended := false
	for _, tag := range pythonJinjaTag.FindAllStringSubmatch(text, -1) {
		c := pyTagCommand(tag[1])
		fields := strings.Fields(c)
		if len(fields) == 0 {
			continue
		}
		if !pyWholeTags[fields[0]] {
			return false
		}
		if fields[0] == "extends" {
			if extended {
				return false // a second extends: not read, and each would read its parents again
			}
			extended = true
			name := strings.TrimSpace(strings.TrimPrefix(c, "extends"))
			if level >= pyExtendsLevels || len(name) < 2 || !strings.ContainsAny(name[:1], `"'`) {
				return false
			}
			parent, found := f.set.templateFile(strings.Trim(name, `"'`))
			if !found || !f.templateWhole(parent.Text, locals, level+1) {
				return false
			}
		}
	}
	for _, o := range pythonJinjaOutput.FindAllStringSubmatch(text, -1) {
		expr := pyTagCommand(o[1])
		if !pyPlainOutput.MatchString(expr) {
			return false
		}
		key := strings.Split(strings.TrimSpace(strings.Split(expr, "|")[0]), ".")[0]
		if _, handed := locals[key]; handed && level > 0 {
			return false // a parent's own output is not read
		}
	}
	return true
}
