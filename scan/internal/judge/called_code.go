package judge

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// calledCode returns the code that a call in file runs, only when the source establishes it:
//
//   - check(x): the one function check of this file or of the file it is imported from;
//   - links.check(x), where links is an imported file: its one function check;
//   - ledger.touch(x), where the one assignment of ledger in the function around the call, or
//     else in this file, constructs a class of the project: that class, when it defines touch
//     itself;
//   - Ledger(y).touch(x): the same for the class constructed in the call.
//
// Everything else gives nothing. A function that only shares its name with the called one, as
// one of a package does, must never be shown as its code. How an import, an assignment and a
// class look is language knowledge; a language that is not here resolves nothing.
func (s *snapshot) calledCode(callee, file string, at int) (analysis.Evidence, bool) {
	language := filepath.Ext(file)
	src, ok := s.source(file)
	if !ok || !definitionLanguages[language] {
		return analysis.Evidence{}, false
	}
	callee = strings.ReplaceAll(strings.TrimPrefix(callee, "await "), "->", ".")
	callee = bracketedReceiver.ReplaceAllString(callee, "$1$2")
	if m := constructedReceiver.FindStringSubmatch(callee); m != nil && (language == ".py" || m[1] != "") && balanced(m[3]) {
		return s.method(m[2], m[4], file, src)
	}
	receiver, name, member := strings.Cut(callee, ".")
	if !member {
		if !bareName.MatchString(callee) {
			return analysis.Evidence{}, false
		}
		return s.oneOf(s.definitions("helper_body", callee, language), callee, file, src)
	}
	if !bareName.MatchString(receiver) || !bareName.MatchString(name) {
		return analysis.Evidence{}, false
	}
	if module, imported := importOf(src, receiver, language); imported {
		var in []analysis.Evidence
		for _, d := range s.definitions("helper_body", name, language) {
			if moduleIs(module, d.Span.File) || moduleIs(module+"/"+receiver, d.Span.File) {
				in = append(in, d)
			}
		}
		return one(in)
	}
	class := constructedClass(functionAround(src, at, language), receiver, language)
	if class == "" {
		class = constructedClass(src, receiver, language)
	}
	if class == "" {
		return analysis.Evidence{}, false
	}
	return s.method(class, name, file, src)
}

// method returns the class that a name means in file, when the class defines the method itself.
func (s *snapshot) method(class, name, file, src string) (analysis.Evidence, bool) {
	language := filepath.Ext(file)
	def, ok := s.oneOf(s.classes(class, language), class, file, src)
	if !ok || len(methodPattern(name, language).FindAllString(def.Text, -1)) != 1 {
		return analysis.Evidence{}, false
	}
	return def, true
}

// constructedReceiver is Name(...).method, with new where the language has it.
// bracketedReceiver is (new Name(...)).method.
var constructedReceiver = regexp.MustCompile(`^(new\s+)?([A-Za-z_$][\w$]*)\((.*)\)\s*\.\s*([A-Za-z_$][\w$]*)$`)

var bracketedReceiver = regexp.MustCompile(`^\(\s*(new\s.*\))\s*\)(\s*\.\s*[\w$]+)$`)

// balanced reports arguments that close every bracket they open, and no other one.
func balanced(text string) bool {
	depth := 0
	for _, c := range text {
		switch c {
		case '(':
			depth++
		case ')':
			if depth--; depth < 0 {
				return false
			}
		}
	}
	return depth == 0
}

// functionAround returns the source from the last line before at that starts a function to the
// next one that does: the function around the call, or less of it. Two handlers of one file
// can use the same name for different objects.
func functionAround(src string, at int, language string) string {
	starts := functionStart
	if language == ".py" {
		starts = pyFunctionStart
	}
	from, to := 0, len(src)
	for _, loc := range starts.FindAllStringIndex(src, -1) {
		if loc[0] <= at {
			from = loc[0]
		} else {
			to = loc[0]
			break
		}
	}
	return src[from:to]
}

var (
	pyFunctionStart = regexp.MustCompile(`(?m)^[ \t]*(?:async[ \t]+)?def[ \t]`)
	functionStart   = regexp.MustCompile(`(?m)^.*(?:\b(?:function|fn)\b|=>).*$`)
)

var bareName = regexp.MustCompile(`^[A-Za-z_$][\w$]*$`)

func one(items []analysis.Evidence) (analysis.Evidence, bool) {
	if len(items) != 1 {
		return analysis.Evidence{}, false
	}
	return items[0], true
}

// oneOf returns the one definition that name means in file.
func (s *snapshot) oneOf(defs []analysis.Evidence, name, file, src string) (analysis.Evidence, bool) {
	language := filepath.Ext(file)
	module, imported := importOf(src, name, language)
	var out []analysis.Evidence
	for _, d := range defs {
		switch {
		case importLine.MatchString(d.Text): // names a module, defines nothing
		case imported && !moduleIs(module, d.Span.File):
		case !imported && d.Span.File != file && language != ".php": // PHP includes files without naming what they define
		default:
			out = append(out, d)
		}
	}
	return one(out)
}

var importLine = regexp.MustCompile(`^\s*(?:export\s+)?(?:const|let|var)\s+[\w$]+\s*=\s*(?:await\s+)?(?:require|import)\s*\(`)

func (s *snapshot) source(file string) (string, bool) {
	for _, f := range s.files {
		if f.path == file {
			return string(f.src), true
		}
	}
	return "", false
}

var (
	pyImport = regexp.MustCompile(`(?m)^[ \t]*from[ \t]+([\w.]+)[ \t]+import[ \t]+(\([^)]*\)|[^\n]*)`)
	pyModule = regexp.MustCompile(`(?m)^[ \t]*import[ \t]+([\w.]+)(?:[ \t]+as[ \t]+(\w+))?`)
	jsImport = regexp.MustCompile(`import\s+(?:type\s+)?([^;'"()]*?)\s+from\s+['"]([^'"]+)['"]`)
	jsNeeds  = regexp.MustCompile(`(?:const|let|var)\s+(\{[^}]*\}|[\w$]+)\s*=\s*require\(\s*['"]([^'"]+)['"]\s*\)`)
	phpUse   = regexp.MustCompile(`(?m)^[ \t]*use[ \t]+(?:function[ \t]+)?([\w\\]+)[ \t]*;`)
	word     = regexp.MustCompile(`[\w$]+`)
)

// importOf returns the module that a file imports a name from. A renamed import gives a
// module too, whose file then defines no such name.
func importOf(src, name, language string) (string, bool) {
	names := func(list string) bool {
		for _, w := range word.FindAllString(list, -1) {
			if w == name {
				return true
			}
		}
		return false
	}
	switch language {
	case ".py":
		for _, m := range pyImport.FindAllStringSubmatch(src, -1) {
			if names(m[2]) {
				return strings.ReplaceAll(m[1], ".", "/"), true
			}
		}
		for _, m := range pyModule.FindAllStringSubmatch(src, -1) {
			if m[2] == name || m[2] == "" && m[1] == name {
				return strings.ReplaceAll(m[1], ".", "/"), true
			}
		}
	case ".php":
		for _, m := range phpUse.FindAllStringSubmatch(src, -1) {
			if p := strings.ReplaceAll(m[1], `\`, "/"); path.Base(p) == name {
				return p, true
			}
		}
	default:
		for _, re := range []*regexp.Regexp{jsImport, jsNeeds} {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				if names(m[1]) {
					return m[2], true
				}
			}
		}
	}
	return "", false
}

// moduleIs reports that an imported module is a file of the project: the names of the module
// are the end of the path of the file, without its extension. A package of another name, or
// a JavaScript package that is not a relative path, is no file.
func moduleIs(module, file string) bool {
	ext := filepath.Ext(file)
	if ext != ".py" && ext != ".php" && !strings.HasPrefix(module, ".") {
		return false
	}
	parts := []string{}
	for _, p := range strings.Split(module, "/") {
		if p != "" && p != "." && p != ".." {
			parts = append(parts, strings.TrimSuffix(p, ext))
		}
	}
	stem := strings.TrimSuffix(file, ext)
	if b := path.Base(stem); b == "index" || b == "__init__" {
		stem = path.Dir(stem)
	}
	return len(parts) > 0 && strings.HasSuffix("/"+stem, "/"+strings.Join(parts, "/"))
}

// constructedClass returns the class that the only assignment of a name in a file constructs.
// A name that is also a parameter, a loop variable or an alias can hold something else.
func constructedClass(src, name, language string) string {
	n := regexp.QuoteMeta(strings.TrimPrefix(name, "$"))
	if language == ".php" {
		n = `\$` + n
	} else {
		n = `\b` + n
	}
	if len(regexp.MustCompile(n+`\s*(?::[^=\n]*)?=[^=>]`).FindAllString(src, -1)) != 1 ||
		regexp.MustCompile(`(?:def|function|fn)\b[^\n{]*\([^\n)]*`+n+`\b|\([^\n()]*`+n+`\b[^\n()]*\)\s*(?:=>|\{)|`+n+`\s*=>|\b(?:for|as|of)\s+`+n+`\b`).MatchString(src) {
		return ""
	}
	build := `\s*(?::[^=\n]*)?=\s*new\s+([\w$]+)\s*[(;\n]`
	if language == ".py" {
		build = `\s*(?::[^=\n]*)?=\s*(\w+)\(`
	}
	if m := regexp.MustCompile(n + build).FindStringSubmatch(src); m != nil {
		return m[1]
	}
	return ""
}

// classes returns the classes of a name in files of the language.
func (s *snapshot) classes(name, language string) []analysis.Evidence {
	def := regexp.MustCompile(`(?m)^[ \t]*(?:(?:export|default|abstract|final|readonly)\s+)*class\s+` + regexp.QuoteMeta(name) + `\b`)
	var out []analysis.Evidence
	for _, f := range s.files {
		if sameLanguage(f.path, language) {
			for _, loc := range def.FindAllIndex(f.src, -1) {
				out = append(out, definitionEvidence(f, loc[0], language))
			}
		}
	}
	return out
}

func methodPattern(name, language string) *regexp.Regexp {
	q := regexp.QuoteMeta(name)
	switch language {
	case ".py":
		return regexp.MustCompile(`(?m)^[ \t]+(?:async\s+)?def\s+` + q + `\s*\(`)
	case ".php":
		return regexp.MustCompile(`(?m)\bfunction\s+&?` + q + `\s*\(`)
	}
	return regexp.MustCompile(`(?m)^[ \t]+(?:(?:public|private|protected|static|async)\s+)*` + q + `\s*(?:=\s*(?:async\s*)?)?\([^)\n]*\)[^;\n]*[{>]`)
}
