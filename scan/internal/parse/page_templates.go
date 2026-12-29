package parse

import (
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// PageTemplates finds the templates of a project by the name that a render call gives, and
// gives their source as evidence. It knows no template language, so a reader uses it for
// every engine that it does not read itself.
type PageTemplates struct {
	texts  *TextSources
	inputs *analysis.InputRecorder
	files  []string
	listed bool
	found  map[[2]string][]string // the files of a folder and a name
	pages  map[pageKey]pageFound  // the answers of Page
	plain  map[string]bool        // the answers of plainHTML
	called map[pageKey][]string   // the answers of calledFiles
	stems  map[string][]string    // the files by their last name, with each number of extensions
	markup map[string]pageLook    // the answers of look
	marks  map[string]bool        // the answers of hasMarks
	// declares has the folders that declare the packages of an application.
	declares map[string]bool
}

// NewPageTemplates returns a finder over the files that texts can read.
func NewPageTemplates(texts *TextSources, inputs *analysis.InputRecorder) *PageTemplates {
	return &PageTemplates{texts: texts, inputs: inputs}
}

const (
	maxPageTemplate    = 256 << 10 // a larger file is no page that a person wrote
	maxWholeTemplate   = 12 << 10  // a longer template is shown around the names that it uses
	maxIncludedParts   = 4
	maxPageCandidates  = 200 // more files of one name are not read to find the one page
	templateNameWindow = 4   // lines shown before and after a use of a name
)

// list has the names of the files. A program is no template. The walk of the scan has recorded every
// name already, and what it recorded is what the run record can prove. Without a walk the folders are
// read here, and the record says that their inventory is missing.
func (p *PageTemplates) list() []string {
	if p.listed {
		return p.files
	}
	p.listed, p.declares = true, map[string]bool{}
	if p.inputs != nil {
		if recorded := p.inputs.WalkPaths(); len(recorded) > 0 {
			for _, rel := range slices.Sorted(maps.Keys(recorded)) { // read already, so no limit
				p.addFile(rel, recorded[rel] == "file")
			}
			return p.files
		}
	}
	p.inputs.Limit("directory_inventory_unrecorded")
	root := p.texts.Root()
	err := filepath.WalkDir(root, func(file string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir():
			if file != root && slices.Contains(walk.DefaultSkipDirs, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		p.addFile(filepath.ToSlash(rel), d.Type().IsRegular())
		return nil
	})
	if err != nil {
		p.files = nil // an incomplete list could name one of two templates as the only one
	}
	return p.files
}

func (p *PageTemplates) addFile(rel string, regular bool) {
	if slices.Contains(packageFiles, path.Base(rel)) {
		p.declares[path.Dir(rel)] = true
	}
	if language, code := lang.Detect(rel); regular && (!code || language == lang.PHP || pageProgram(rel)) && !notPages[strings.ToLower(path.Ext(rel))] {
		p.files = append(p.files, rel)
	}
}

// notPages are the extensions of files that no engine renders as a page.
var notPages = func() map[string]bool {
	out := map[string]bool{}
	for _, ext := range strings.Fields(".css .scss .sass .less .json .yaml .yml .toml .lock .map .md .rst .csv .sql .sh .log .snap .pdf .zip .gz .png .jpg .jpeg .gif .webp .ico .bmp .avif .svg .mp4 .webm .mp3 .woff .woff2 .ttf .eot .otf") {
		out[ext] = true
	}
	return out
}()

// PageSearch says where the page of a render call can be.
type PageSearch struct {
	// From is the file of the call. Files of tests count only when it is one.
	From string
	// Top is the folder of the application, "." when no such folder is known.
	Top string
	// Root is the template folder that the reader tied to this route, if it did.
	Root string
}

// Page returns the one file that name means, and the template folder in which it has that name.
// The rule is the same for every language, and it shows no page rather than a guess:
//
//   - With an established Root, the file of that name in it, or none.
//   - Else every file of the application whose path ends with the name counts, except files of
//     tests, and one has to remain. The places of the files do not tell which one is the page:
//     views/index can stand beside views/users/index, and a start page above views/index.
//
// In both cases plain HTML without a sign of an engine is left out beside another file.
func (p *PageTemplates) Page(in PageSearch, name string) (analysis.Evidence, string, bool) {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	key := pageKey{in.Top, in.Root, name, TestFile(in.From)}
	known, ok := p.pages[key]
	if !ok {
		var files []string
		if in.Root != "" {
			files = p.exact(path.Clean(in.Root), name)
		} else {
			for _, file := range p.match(in.Top, name) {
				if key.tests || !TestFile(file) {
					files = append(files, file)
				}
			}
		}
		known.page, known.folder, known.ok = p.only(files, name)
		if p.pages == nil {
			p.pages = map[pageKey]pageFound{}
		}
		p.pages[key] = known
	}
	return known.page, known.folder, known.ok
}

type pageKey struct {
	top, root, name string
	tests           bool
}

type pageFound struct {
	page   analysis.Evidence
	folder string
	ok     bool
}

// InFolder reports that a folder has a file of this name.
func (p *PageTemplates) InFolder(folder, name string) bool {
	return len(p.exact(path.Clean(folder), strings.TrimPrefix(path.Clean("/"+name), "/"))) > 0
}

// exact lists the files that have this name in one folder.
func (p *PageTemplates) exact(folder, name string) (out []string) {
	for _, file := range p.match(folder, name) {
		if PageFolder(file, name) == folder {
			out = append(out, file)
		}
	}
	return out
}

func (p *PageTemplates) only(files []string, name string) (analysis.Evidence, string, bool) {
	file := p.single(files)
	if file == "" {
		return analysis.Evidence{}, "", false
	}
	e, ok := p.texts.ReadBounded(file, maxPageTemplate)
	return e, PageFolder(file, name), ok
}

// single returns the one file that counts, or "".
func (p *PageTemplates) single(files []string) string {
	if len(files) > maxPageCandidates {
		return ""
	}
	if len(files) > 1 {
		// Only HTML can be plain, so no other file is read here, and two that count are enough.
		var html, counted []string
		for _, file := range files {
			if ext := strings.ToLower(path.Ext(file)); ext == ".html" || ext == ".htm" {
				html = append(html, file)
			} else {
				counted = append(counted, file)
			}
		}
		for i := 0; i < len(html) && len(counted) < 2; i++ {
			if !p.plainHTML(html[i]) {
				counted = append(counted, html[i])
			}
		}
		files = counted
	}
	if len(files) != 1 || pageProgram(files[0]) {
		return ""
	}
	return files[0]
}

// plainHTML reports a file without a sign of an engine. It is read once and not kept.
func (p *PageTemplates) plainHTML(file string) bool {
	plain, known := p.plain[file]
	if !known {
		e, ok := p.texts.peekBounded(file, maxPageTemplate)
		plain = ok && !possibleCode.MatchString(e.Text)
		if p.plain == nil {
			p.plain = map[string]bool{}
		}
		p.plain[file] = plain
	}
	return plain
}

// pageProgram reports a page that is a program. It is never shown, and it keeps another file of
// its name from being taken for it.
func pageProgram(file string) bool {
	ext := strings.ToLower(path.Ext(file))
	return ext == ".jsx" || ext == ".tsx"
}

// Application returns the folder of the application that a file belongs to: the nearest one above
// it that declares its packages, or "." when none does.
func (p *PageTemplates) Application(file string) string {
	p.list()
	for dir := path.Dir(file); ; dir = path.Dir(dir) {
		if p.declares[dir] || dir == "." || dir == "/" {
			return dir
		}
	}
}

// packageFiles declare the packages of an application, for the languages of today and for Java
// and Go.
var packageFiles = strings.Fields("package.json requirements.txt pyproject.toml setup.py setup.cfg Pipfile manage.py composer.json pom.xml build.gradle build.gradle.kts go.mod")

// match lists the files under dir at the end of whose path the name stands, with or without the
// extension.
func (p *PageTemplates) match(dir, name string) (found []string) {
	key := [2]string{dir, name}
	if known, ok := p.found[key]; ok || name == "" {
		return known
	}
	defer func() {
		if p.found == nil {
			p.found = map[[2]string][]string{}
		}
		p.found[key] = found
	}()
	for _, file := range p.list() {
		if dir != "" && dir != "." && !strings.HasPrefix(file, dir+"/") {
			continue
		}
		if named(file, name) || named(strings.TrimSuffix(file, path.Ext(file)), name) {
			found = append(found, file)
		}
	}
	return found
}

func named(file, name string) bool { return file == name || strings.HasSuffix(file, "/"+name) }

// templateTag is a tag, or a line that names a part. includedName is the part that a tag names:
// the name after a word that includes, or after the sign of a partial. Any other word in quotes
// is a value.
var templateTag = regexp.MustCompile(`(?s)<%.*?%>|\{\{.*?\}\}|\{%.*?%\}|\{[>+<][^{}]*\}|(?m)^[ \t]*(?:include|extends)\b[^\n]*|@\w+\([^)\n]*\)`)
var includedName = regexp.MustCompile(`\b(?:include(?:_once|If|When)?|extends?|import|from|partial|render|layout|embed|component|template|insert)(?:\s+(?:file|page|src|name)\s*=)?[\s(\[]*['"]([\w./-]+)['"]|(?:^\{\{?\{?~?#?[>+<]\s*['"]?|^\s*(?:include|extends)\s+|^<%[-_]?\s*include\s+)([\w./-]+)`)

// PageFolder is the folder in which name names this file: the folder of the pages.
func PageFolder(file, name string) string {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	if f := pageStem(file, name); f != "" {
		return path.Clean("./" + strings.TrimSuffix(strings.TrimSuffix(f, name), "/"))
	}
	return path.Dir(file)
}

// Source returns the source of a template, and of the templates that it includes or extends, as
// evidence. folder is the template folder of the page: a part has its name there, or beside the file
// that names it, or it is searched like a page. names are the names under which the page gets
// request values: only the parts around them are shown of a long template. Comments are masked
// for the model.
func (p *PageTemplates) Source(in PageSearch, folder string, page analysis.Evidence, names []string) []analysis.Evidence {
	out := excerpts(page, names)
	seen := []string{page.Span.File}
	for _, tag := range templateTag.FindAllString(maskTemplateComments(page.Text), -1) {
		for _, m := range includedName.FindAllStringSubmatch(tag, -1) {
			part, ok := p.part(in, folder, path.Dir(page.Span.File), m[1]+m[2])
			if !ok || slices.Contains(seen, part.Span.File) || len(seen) > maxIncludedParts {
				continue
			}
			seen = append(seen, part.Span.File)
			out = append(out, excerpts(part, names)...)
		}
	}
	return out
}

// part finds a template that another one names: in the template folder, or beside the other one.
// Engines differ in this, so a file in each of the two places gives none.
func (p *PageTemplates) part(in PageSearch, folder, beside, name string) (analysis.Evidence, bool) {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	files := p.exact(folder, name)
	if beside != folder {
		files = append(slices.Clone(files), p.exact(beside, name)...)
	}
	if len(files) == 0 {
		in.Root = ""
		e, _, ok := p.Page(in, name)
		if !ok && !strings.Contains(name, "/") {
			// layouts.main is layouts/main.blade.php: folders by dots, and two extensions.
			var found CalledPage
			if found, ok = p.Called(in, CallNames{Texts: []string{name}}, nil); ok {
				e = found.Page
			}
		}
		return e, ok
	}
	e, _, ok := p.only(files, name)
	return e, ok
}

// valueTag is an output or a call inside a page that templateTag does not cover: #{x}, !{x} and
// the lines of an indented template that end in an expression.
var valueTag = regexp.MustCompile(`[#!]\{[^{}]*\}|(?m)^[^<\n]*?!?=[ \t].*$`)
var templateName = regexp.MustCompile(`[A-Za-z_]\w*`)

// NamesUsed returns the names in the tags of these templates, sorted. A reader looks up which
// of them are helpers or filters of the project.
func NamesUsed(templates []analysis.Evidence) []string {
	var out []string
	for _, t := range templates {
		if t.Kind != analysis.TemplateSource {
			continue
		}
		for _, tag := range append(templateTag.FindAllString(t.ModelText, -1), valueTag.FindAllString(t.ModelText, -1)...) {
			out = append(out, templateName.FindAllString(tag, -1)...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func excerpts(file analysis.Evidence, names []string) []analysis.Evidence {
	masked := maskTemplateComments(file.Text)
	cut := func(start, end int) analysis.Evidence {
		e := TextRange(file, start, end, analysis.TemplateSource)
		e.ModelText = masked[start:end]
		return e
	}
	if len(file.Text) <= maxWholeTemplate {
		return []analysis.Evidence{cut(0, len(file.Text))}
	}
	var out []analysis.Evidence
	lines := strings.SplitAfter(masked, "\n")
	from, to, at := -1, -1, 0
	flush := func() {
		if from >= 0 {
			out = append(out, cut(from, to))
		}
		from = -1
	}
	offsets := make([]int, len(lines)+1)
	for i, l := range lines {
		at += len(l)
		offsets[i+1] = at
	}
	for i, l := range lines {
		// Without names, every line with a tag can write the value.
		if len(names) == 0 && !templateTag.MatchString(l) && !valueTag.MatchString(l) ||
			len(names) > 0 && !slices.ContainsFunc(names, func(n string) bool { return hasWord(l, n) }) {
			continue
		}
		start, end := offsets[max(i-templateNameWindow, 0)], offsets[min(i+templateNameWindow+1, len(lines))]
		if from >= 0 && start > to {
			flush()
		}
		if from < 0 {
			from = start
		}
		to = end
	}
	flush()
	return out
}

func hasWord(text, word string) bool {
	letter := func(b byte) bool {
		return b == '_' || b == '$' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
	}
	for i := 0; word != "" && i < len(text); {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(word)
		if (start == 0 || !letter(text[start-1])) && (end == len(text) || !letter(text[end])) {
			return true
		}
		i = start + 1
	}
	return false
}

// templateComment is a comment that an engine drops, and pageComment one of the page itself.
var templateComment = regexp.MustCompile(`(?s)<%\s*#.*?%>|<%--.*?--%>|<#--.*?-->|<%\s*/\*(?:[^*]|\*+[^*/])*\*+/\s*%>|<%\s*//[^\n]*?%>|<%doc>.*?</%doc>|\{\{!--.*?--\}\}|\{\{![^{}]*\}\}|\{\{--.*?--\}\}|\{%-?\s*comment\b.*?%\}.*?\{%-?\s*endcomment\s*-?%\}|\{#.*?#\}|\{\*.*?\*\}|\{!.*?!\}`)
var pageComment = regexp.MustCompile(`(?s)<!--.*?-->|(?:^|[\s;{}(),>])/\*.*?\*/|(?m)(?:^|[ \t;{})>])//[^\n]*`)

// possibleCode is a sign that text can hold an output of an engine, or a script that runs.
var possibleCode = regexp.MustCompile(`<%|%>|\{\{|\}\}|\{%|%\}|[#!$@]\{|\{[$!#=]|\[\[|\]\]|<\?|\?>|//-->`)

// maskTemplateComments blanks comments and keeps every position: a comment can claim that a
// value is safe. It does not know the engine, and code that is hidden is worse than a claim
// that is shown, because the question says that a comment establishes nothing. So a comment of
// the page with a possible output in it stays as it is.
func maskTemplateComments(text string) string {
	text = templateComment.ReplaceAllStringFunc(text, func(c string) string {
		if strings.HasPrefix(c, "{!!") {
			return c // an output of some engines
		}
		return blank(c)
	})
	return pageComment.ReplaceAllStringFunc(text, func(c string) string {
		if possibleCode.MatchString(c) {
			return c
		}
		return blank(c)
	})
}

func blank(text string) string {
	b := []byte(text)
	for i := range b {
		if b[i] != '\n' && b[i] != '\r' {
			b[i] = ' '
		}
	}
	return string(b)
}

// TestFile reports a file of the tests of a project by its name, for the search of pages and of
// what sets them up: what a test sets up says nothing about the application. It is narrower than
// lang.TestFile, which decides for the mentions of a function: a page of the application that is
// left out here loses its record.
func TestFile(file string) bool { return lang.CommonTestFile(file) }
