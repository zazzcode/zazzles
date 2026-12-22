package usage

import (
	"bytes"
	"path"
	"regexp"
	"slices"
	"strings"
)

// The reference categories for npm, pnpm and Yarn projects, matched lexically on comment-blanked
// text: no parser, so specifiers are string literals in the cases that matter.

var (
	// importPattern finds require, require.resolve, import(), import ... from, export ... from,
	// a side-effect import and import x = require(); group 2 is the specifier.
	importPattern = regexp.MustCompile("(?:\\brequire(?:\\.resolve)?\\s*\\(|\\bimport\\s*\\(|\\bfrom|\\bimport)\\s*(['\"`])([^'\"`\\n]*)['\"`]")
	// referencePattern is a TypeScript /// <reference types="N" /> directive.
	referencePattern = regexp.MustCompile(`(?m)^[ \t]*///[ \t]*<reference[ \t]+types[ \t]*=[ \t]*["']([^"']+)["']`)
	// modulesPattern is node_modules/N; the character after N decides it is a path.
	modulesPattern = regexp.MustCompile(`node_modules/((?:@[A-Za-z0-9._~-]+/)?[A-Za-z0-9._~-]+)`)
	// joinedPattern is the adjacent literals "node_modules", "N" of one call.
	joinedPattern = regexp.MustCompile(`(['"])node_modules['"]\s*,\s*['"]((?:@[A-Za-z0-9._~-]+/)?[A-Za-z0-9._~-]+)['"]`)
	// tildePattern is ~N/ or ~N followed by a quote.
	tildePattern = regexp.MustCompile(`~((?:@[A-Za-z0-9._-]+/)?[A-Za-z0-9._-]+)(/|['"])`)
	// calleePattern is an identifier followed by an opening parenthesis.
	calleePattern = regexp.MustCompile(`([A-Za-z_$][A-Za-z0-9_$]*)\s*\(`)
	// keyPattern is an identifier object key.
	keyPattern = regexp.MustCompile(`([A-Za-z_$][A-Za-z0-9_$-]*)\s*:`)
	// viewEnginePattern is app.set("view engine", "name").
	viewEnginePattern = regexp.MustCompile(`\.set\s*\(\s*['"]view engine['"]\s*,\s*['"]([^'"]+)['"]`)
)

// loaderKeys are the keys whose values and nested keys name loaded packages. use and
// testEnvironment are added to the specification's list: webpack rules and Jest name loaders
// there, and a wider list only errs toward referenced.
var loaderKeys = map[string]bool{"plugins": true, "presets": true, "extends": true, "reporters": true, "transform": true,
	"setupFiles": true, "setupFilesAfterEnv": true, "preset": true, "require": true, "loader": true, "loaders": true,
	"parser": true, "processor": true, "environment": true, "types": true, "typeRoots": true, "use": true, "testEnvironment": true}

// scanFile matches one file against every dependency, by its surface and syntax.
func (s *scanner) scanFile(name, surface string, data []byte) {
	if path.Base(name) == "package.json" {
		s.scanPackageJSON(name, data)
		return
	}
	if bytes.HasPrefix(data, []byte("#!")) {
		// A leading #! line names the program that runs the file, with its arguments.
		first, _, _ := bytes.Cut(data[2:], []byte("\n"))
		s.commandLine(string(first), name, 1, surface)
	}
	kind := syntaxOf(name, data)
	if ext := extension(name); ext == "vue" || ext == "svelte" || ext == "astro" {
		script, markup := splitSFC(data)
		s.scanMarkup(name, markup)
		data = script
	}
	lx := lex(kind, data)
	s.paths(name, surface, lx)
	jsLike := kind == syntaxJS && (surface == SurfaceCode || surface == SurfaceConfig || surface == SurfaceScripts)
	if jsLike {
		s.imports(name, surface, lx)
		s.loaders(name, surface, lx, surface == SurfaceConfig)
		s.dynamicLoads(name, lx)
	}
	switch surface {
	case SurfaceCI:
		s.commandLines(name, surface, lx, nil)
	case SurfaceScripts:
		if jsLike {
			for _, l := range lx.literals {
				s.commandLine(l.value, name, l.line, surface)
			}
		} else {
			s.commandLines(name, surface, lx, nil)
		}
	case SurfaceConfig:
		switch kind {
		case syntaxYAML:
			s.yaml(name, lx)
		case syntaxHash:
			s.tomlKeys(name, lx)
		}
	}
	if jsLike && surface != SurfaceConfig {
		for _, l := range lx.literals {
			s.mentionText(l.value, name, l.line, true)
		}
		return
	}
	bins := surface == SurfaceConfig || surface == SurfaceOther || surface == SurfaceMarkup
	for line := 1; line <= len(lx.lines); line++ {
		text := lx.lineText(data, line)
		s.mentionText(text, name, line, false)
		if bins {
			s.binMentions(text, name, line)
		}
	}
}

// scanMarkup reads the markup part of a single-file component as the markup surface does:
// paths, and mentions anywhere.
func (s *scanner) scanMarkup(name string, markup []byte) {
	lx := lexHTML(markup)
	s.paths(name, SurfaceMarkup, lx)
	for line := 1; line <= len(lx.lines); line++ {
		text := lx.lineText(markup, line)
		s.mentionText(text, name, line, false)
		s.binMentions(text, name, line)
	}
}

// imports is category 1: a module specifier equal to N or starting with N/.
func (s *scanner) imports(name, surface string, lx *lexed) {
	for _, m := range importPattern.FindAllSubmatchIndex(lx.code, -1) {
		spec := string(lx.code[m[4]:m[5]])
		if lx.code[m[2]] == '`' && strings.Contains(spec, "${") {
			continue
		}
		if dep, ok := s.dependency(spec); ok {
			s.add(dep, name, lx.lineOf(m[4]), surface, CategoryImport)
		}
	}
	for _, m := range referencePattern.FindAllSubmatchIndex(lx.raw, -1) {
		if dep, ok := s.dependency(string(lx.raw[m[2]:m[3]])); ok {
			s.add(dep, name, lx.lineOf(m[2]), surface, CategoryImport)
		}
	}
}

// importsIn matches category 1 in one command line's text.
func (s *scanner) importsIn(text, name string, line int, surface string) {
	for _, m := range importPattern.FindAllStringSubmatch(text, -1) {
		if dep, ok := s.dependency(m[2]); ok {
			s.add(dep, name, line, surface, CategoryImport)
		}
	}
}

// paths is category 5 on every surface: node_modules/N followed by a slash, quote or the end
// of a token; the adjacent literals "node_modules", "N"; and ~N/ or ~N followed by a quote.
func (s *scanner) paths(name, surface string, lx *lexed) {
	s.pathsIn(lx.code, func(offset int) int { return lx.lineOf(offset) }, name, surface)
}

func (s *scanner) pathsIn(text []byte, lineOf func(int) int, name, surface string) {
	for _, m := range modulesPattern.FindAllSubmatchIndex(text, -1) {
		if m[3] < len(text) && !bytes.ContainsAny(text[m[3]:m[3]+1], "/'\"` \t\r\n)>;,?#") {
			continue
		}
		if dep, ok := s.names[string(text[m[2]:m[3]])]; ok {
			s.add(dep, name, lineOf(m[2]), surface, CategoryPath)
		}
	}
	for _, m := range joinedPattern.FindAllSubmatchIndex(text, -1) {
		if dep, ok := s.names[string(text[m[4]:m[5]])]; ok {
			s.add(dep, name, lineOf(m[4]), surface, CategoryPath)
		}
	}
	for _, m := range tildePattern.FindAllSubmatchIndex(text, -1) {
		if dep, ok := s.names[string(text[m[2]:m[3]])]; ok {
			s.add(dep, name, lineOf(m[2]), surface, CategoryPath)
		}
	}
}

// loaderMatch is category 2's name test: the literal is N, starts with N/, or is a name a host
// writes for N (a stripped prefix, or eslint's plugin:x/config form).
func (s *scanner) loaderMatch(value string) []int {
	value = strings.TrimSpace(value)
	var out []int
	add := func(candidate string) {
		if candidate == "" {
			return
		}
		if dep, ok := s.dependency(candidate); ok && !slices.Contains(out, dep) {
			out = append(out, dep)
		}
		for _, key := range []string{candidate, packageName(candidate)} {
			for _, dep := range s.aliases[key] {
				if !slices.Contains(out, dep) {
					out = append(out, dep)
				}
			}
		}
	}
	add(value)
	// A webpack loader string chains loaders with ! and passes options after ?; a loader may
	// be written without its -loader suffix.
	if strings.ContainsAny(value, "!?") || !strings.Contains(value, "/") {
		for _, piece := range strings.FieldsFunc(value, func(r rune) bool { return r == '!' || r == '?' }) {
			piece = strings.TrimSpace(piece)
			add(piece)
			if short, ok := strings.CutSuffix(piece, "-loader"); ok {
				add(short)
			} else if piece != "" {
				add(piece + "-loader")
			}
		}
	}
	if rest, ok := strings.CutPrefix(value, "plugin:"); ok {
		add(rest)
		if i := strings.LastIndexByte(rest, '/'); i > 0 {
			add(rest[:i])
		}
	}
	return out
}

// loaders is category 2 in a JavaScript-family file: string literals that are arguments of a
// call whose callee name contains load, plugin, preset, use or register, and literals and keys
// under a loader key. topKeys adds category 6 for the top-level keys of a config file.
func (s *scanner) loaders(name, surface string, lx *lexed, topKeys bool) {
	closing, depth := brackets(lx.masked)
	inside := func(open, close int, l literal) bool { return l.start > open && l.start < close }
	for _, m := range calleePattern.FindAllSubmatchIndex(lx.masked, -1) {
		callee := strings.ToLower(string(lx.masked[m[2]:m[3]]))
		if !strings.Contains(callee, "load") && !strings.Contains(callee, "plugin") && !strings.Contains(callee, "preset") &&
			!strings.Contains(callee, "use") && !strings.Contains(callee, "register") {
			continue
		}
		open := m[1] - 1
		close, ok := closing[open]
		if !ok {
			close = len(lx.masked)
		}
		for _, l := range lx.literals {
			if inside(open, close, l) && !l.dynamic {
				s.loaderLiteral(l.value, name, l.line, surface)
			}
		}
	}
	type key struct {
		name     string
		at, line int
		after    int
	}
	var keys []key
	for _, l := range lx.literals {
		if rest := bytes.TrimLeft(lx.masked[min(l.end+1, len(lx.masked)):], " \t\r\n"); len(rest) > 0 && rest[0] == ':' && (len(rest) < 2 || rest[1] != ':') {
			keys = append(keys, key{l.value, l.start - 1, l.line, len(lx.masked) - len(rest) + 1})
		}
	}
	for _, m := range keyPattern.FindAllSubmatchIndex(lx.masked, -1) {
		if m[1] < len(lx.masked) && lx.masked[m[1]] == ':' {
			continue
		}
		keys = append(keys, key{string(lx.masked[m[2]:m[3]]), m[2], lx.lineOf(m[2]), m[1]})
	}
	for _, k := range keys {
		if topKeys && depth[k.at] == 1 {
			if dep, ok := s.names[k.name]; ok {
				s.add(dep, name, k.line, surface, CategoryConfigKey)
			}
		}
		if !loaderKeys[k.name] {
			continue
		}
		start := k.after
		for start < len(lx.masked) && spaceByte(lx.masked[start]) {
			start++
		}
		end := start + 1
		if start < len(lx.masked) && (lx.masked[start] == '[' || lx.masked[start] == '{') {
			if c, ok := closing[start]; ok {
				end = c
			} else {
				end = len(lx.masked)
			}
		}
		for _, l := range lx.literals {
			if l.start >= start && l.start <= end && !l.dynamic {
				s.loaderLiteral(l.value, name, l.line, surface)
			}
		}
		for _, inner := range keys {
			if inner.at > start && inner.at < end {
				s.loaderLiteral(inner.name, name, inner.line, surface)
			}
		}
	}
}

func (s *scanner) loaderLiteral(value, name string, line int, surface string) {
	for _, dep := range s.loaderMatch(value) {
		s.add(dep, name, line, surface, CategoryLoader)
	}
}

// brackets maps each opening { or [ of masked code to its closing bracket, and gives each
// offset's nesting depth of { and [.
func brackets(masked []byte) (map[int]int, []int) {
	closing := map[int]int{}
	depth := make([]int, len(masked)+1)
	var stack []int
	n := 0
	for i, c := range masked {
		switch c {
		case '{', '[', '(':
			stack = append(stack, i)
			if c != '(' {
				n++
			}
		case '}', ']', ')':
			if len(stack) > 0 {
				open := stack[len(stack)-1]
				closing[open] = i
				stack = stack[:len(stack)-1]
				if masked[open] != '(' {
					n--
				}
			}
		}
		depth[i] = n
	}
	return closing, depth
}

// dynamicLoads sets dynamic_load when a call of require, require.resolve, import() or a callee
// whose name contains load or plugin has an argument that is not a string literal. A function
// or method declaration with such a name is not a call.
func (s *scanner) dynamicLoads(name string, lx *lexed) {
	if s.dynamic {
		return
	}
	if m := viewEnginePattern.FindSubmatch(lx.code); m != nil {
		s.viewEngines = append(s.viewEngines, string(m[1]))
	}
	minified := minifiedFile(name, lx)
	if loadReference(name, lx, minified) || createRequirePattern.Match(lx.masked) && createRequireDynamic(lx) {
		s.dynamic = true
		return
	}
	closing, _ := brackets(lx.masked)
	ts := strings.HasPrefix(extension(name), "ts") || strings.HasSuffix(extension(name), "ts")
	for _, m := range calleePattern.FindAllSubmatchIndex(lx.masked, -1) {
		callee := string(lx.masked[m[2]:m[3]])
		lower := strings.ToLower(callee)
		module := callee == "require" || callee == "import" || callee == "resolve" && bytes.HasSuffix(lx.masked[:m[2]], []byte("require."))
		if !module && (minified || !strings.Contains(lower, "load") && !strings.Contains(lower, "plugin")) {
			continue
		}
		open := m[1] - 1
		close, ok := closing[open]
		if !ok {
			continue
		}
		if declaration(lx.masked, m[2], close, ts) {
			continue
		}
		args := arguments(lx.masked, open+1, close)
		if module && len(args) > 1 {
			args = args[:1]
		}
		for _, arg := range args {
			if !literalArgument(lx, arg[0], arg[1]) && !anchoredArgument(lx, arg[0], arg[1]) {
				s.dynamic = true
				return
			}
		}
	}
}

// minifiedLine is the line length past which a file counts as minified.
const minifiedLine = 5000

// minifiedFile reports a minified file: .min. in its name or a line longer than 5,000 bytes.
// Its names are mangled or library-internal (this.$element.load(url) in a browser bundle), so
// the name-based parts of dynamic_load carry no signal there; module loader calls still do.
func minifiedFile(name string, lx *lexed) bool {
	if strings.Contains(path.Base(name), ".min.") {
		return true
	}
	for i, start := range lx.lines {
		end := len(lx.raw)
		if i+1 < len(lx.lines) {
			end = lx.lines[i+1] - 1
		}
		if end-start > minifiedLine {
			return true
		}
	}
	return false
}

// createRequirePattern is createRequire(...)( — a require made for a location, then called.
var createRequirePattern = regexp.MustCompile(`\bcreateRequire\s*\(`)

// createRequireDynamic reports createRequire(...)(x) with x not a string literal.
func createRequireDynamic(lx *lexed) bool {
	for _, m := range createRequirePattern.FindAllIndex(lx.masked, -1) {
		close, ok := matchParen(lx.masked, m[1]-1)
		if !ok {
			continue
		}
		rest := close + 1
		for rest < len(lx.masked) && spaceByte(lx.masked[rest]) {
			rest++
		}
		if rest >= len(lx.masked) || lx.masked[rest] != '(' {
			continue
		}
		end, ok := matchParen(lx.masked, rest)
		if !ok {
			return true
		}
		args := arguments(lx.masked, rest+1, end)
		if len(args) > 0 && !literalArgument(lx, args[0][0], args[0][1]) && !anchoredArgument(lx, args[0][0], args[0][1]) {
			return true
		}
	}
	return false
}

// arguments splits masked[from:to] at its top-level commas into trimmed [start, end) spans;
// an empty list has no spans.
func arguments(masked []byte, from, to int) [][2]int {
	var out [][2]int
	depth, start := 0, from
	emit := func(end int) {
		a, b := start, end
		for a < b && spaceByte(masked[a]) {
			a++
		}
		for b > a && spaceByte(masked[b-1]) {
			b--
		}
		if a < b {
			out = append(out, [2]int{a, b})
		}
	}
	for i := from; i < to; i++ {
		switch masked[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case ',':
			if depth == 0 {
				emit(i)
				start = i + 1
			}
		}
	}
	emit(to)
	return out
}

// literalArgument reports whether masked[a:b] is a single string literal without
// interpolation.
func literalArgument(lx *lexed, a, b int) bool {
	arg := lx.masked[a:b]
	if len(arg) < 2 || !bytes.ContainsAny(arg[:1], "'\"`") || arg[len(arg)-1] != arg[0] {
		return false
	}
	if len(bytes.Trim(arg[1:len(arg)-1], "#")) > 0 {
		return false
	}
	return arg[0] != '`' || !bytes.Contains(lx.code[a:b], []byte("${"))
}

// declaration reports whether the callee at start names a function or method being declared:
// after the keyword function, or with { (or, in TypeScript, a return type and {) after the
// closing parenthesis.
func declaration(masked []byte, start, close int, ts bool) bool {
	before := bytes.TrimRight(masked[:start], " \t\r\n*")
	if bytes.HasSuffix(before, []byte("function")) {
		return true
	}
	rest := bytes.TrimLeft(masked[close+1:], " \t\r\n")
	if len(rest) > 0 && rest[0] == '{' {
		return true
	}
	if ts && len(rest) > 0 && rest[0] == ':' {
		line, _, _ := bytes.Cut(rest, []byte("\n"))
		return bytes.HasSuffix(bytes.TrimSpace(line), []byte("{"))
	}
	return false
}
