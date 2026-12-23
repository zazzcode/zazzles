package parse

import (
	"io/fs"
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
}

// NewPageTemplates returns a finder over the files that texts can read.
func NewPageTemplates(texts *TextSources, inputs *analysis.InputRecorder) *PageTemplates {
	return &PageTemplates{texts: texts, inputs: inputs}
}

const (
	maxPageFiles       = 50000
	maxPageTemplate    = 256 << 10 // a larger file is no page that a person wrote
	maxWholeTemplate   = 12 << 10  // a longer template is shown around the names that it uses
	maxIncludedParts   = 4
	templateNameWindow = 4 // lines shown before and after a use of a name
)

// list reads the names of the files once. A program is no template.
func (p *PageTemplates) list() []string {
	if p.listed {
		return p.files
	}
	p.listed = true
	p.inputs.Limit("directory_inventory_unrecorded")
	root, seen := p.texts.Root(), 0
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
		if seen++; seen > maxPageFiles {
			return fs.ErrInvalid
		}
		if language, code := lang.Detect(file); !d.Type().IsRegular() || code && language != lang.PHP || notPages[strings.ToLower(filepath.Ext(file))] {
			return nil
		}
		if rel, err := filepath.Rel(root, file); err == nil {
			p.files = append(p.files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		p.files = nil // an incomplete list could name one of two templates as the only one
	}
	return p.files
}

// notPages are the extensions of files that no engine renders as a page.
var notPages = func() map[string]bool {
	out := map[string]bool{}
	for _, ext := range strings.Fields(".css .scss .sass .less .json .yaml .yml .toml .lock .map .md .rst .csv .sql .sh .log .snap .pdf .zip .gz .png .jpg .jpeg .gif .webp .ico .bmp .avif .svg .mp4 .webm .mp3 .woff .woff2 .ttf .eot .otf") {
		out[ext] = true
	}
	return out
}()

// Near returns the template that name means for the code of file, and the folder that holds
// both: the nearest folder above the file, up to top, with a template of that name. Two
// applications of one repository can each have a page of the same name.
func (p *PageTemplates) Near(file, top, name string) (analysis.Evidence, string, bool) {
	for dir := path.Dir(file); ; dir = path.Dir(dir) {
		if len(p.match(dir, name)) > 0 {
			e, ok := p.Find(dir, name)
			return e, dir, ok
		}
		if dir == top || dir == "." || dir == "/" {
			return analysis.Evidence{}, "", false
		}
	}
}

// Find returns the one template under dir that name can mean: the file at the end of whose
// path the name stands, with or without its extension. Two such files give nothing, because
// the source of the wrong page would answer the question about this one.
func (p *PageTemplates) Find(dir, name string) (analysis.Evidence, bool) {
	found := p.match(dir, name)
	if len(found) != 1 {
		return analysis.Evidence{}, false
	}
	return p.texts.ReadBounded(found[0], maxPageTemplate)
}

func (p *PageTemplates) match(dir, name string) (found []string) {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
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
var includedName = regexp.MustCompile(`\b(?:include(?:_once|If|When)?|extends?|import|from|partial|render|layout|embed|component|template|insert)(?:\s+(?:file|page|src|name)\s*=)?[\s(\[]*['"]([\w./-]+)['"]|(?:^\{\{?\{?~?[>+<]\s*['"]?|^\s*(?:include|extends)\s+)([\w./-]+)`)

// PageFolder is the folder in which name names this file: the folder of the pages.
func PageFolder(file, name string) string {
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	for _, f := range []string{file, strings.TrimSuffix(file, path.Ext(file))} {
		if named(f, name) {
			return path.Clean("./" + strings.TrimSuffix(strings.TrimSuffix(f, name), "/"))
		}
	}
	return path.Dir(file)
}

// Source returns the source of a template, and of the templates that it includes or extends, as
// evidence. They are searched from the folder dir up to top, as Near does. names are the names under which the page gets request values: only the
// parts around them are shown of a long template. Comments are masked for the model.
func (p *PageTemplates) Source(dir, top string, page analysis.Evidence, names []string) []analysis.Evidence {
	out := excerpts(page, names)
	seen := []string{page.Span.File}
	for _, tag := range templateTag.FindAllString(maskTemplateComments(page.Text), -1) {
		for _, m := range includedName.FindAllStringSubmatch(tag, -1) {
			part, _, ok := p.Near(dir+"/-", top, m[1]+m[2])
			if !ok || slices.Contains(seen, part.Span.File) || len(seen) > maxIncludedParts {
				continue
			}
			seen = append(seen, part.Span.File)
			out = append(out, excerpts(part, names)...)
		}
	}
	return out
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
var templateComment = regexp.MustCompile(`(?s)<%\s*#.*?%>|<%--.*?--%>|<#--.*?-->|<%\s*/\*.*?\*/\s*%>|<%\s*//[^\n]*?%>|<%doc>.*?</%doc>|\{\{!--.*?--\}\}|\{\{![^{}]*\}\}|\{\{--.*?--\}\}|\{%-?\s*comment\b.*?%\}.*?\{%-?\s*endcomment\s*-?%\}|\{#.*?#\}|\{\*.*?\*\}|\{!.*?!\}`)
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

// TestFile reports a file of the tests of a project by its name. What it sets up says nothing
// about the application.
func TestFile(file string) bool { return testFile.MatchString(file) }

var testFile = regexp.MustCompile(`(?i)(?:^|/)(?:tests?|__tests__|specs?|__mocks__|e2e)/|(?:^|/)(?:test_|conftest\.)[^/]*$|[._-](?:test|tests|spec)\.\w+$`)
