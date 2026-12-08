package usage

import (
	"path"
	"regexp"
	"strings"
)

var (
	// segmentPattern splits a command line into commands.
	segmentPattern = regexp.MustCompile("&&|\\|\\||;|\\||\\$\\(|`|\\(|\\)|&")
	// assignmentPattern is a leading VAR=value of a command.
	assignmentPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	// argumentDelimiters delimit a whole word on a command line: whitespace, =, a quote and a
	// comma, plus shell punctuation, which only errs toward referenced.
	argumentDelimiters = " \t\r\n='\"`,;&|()<>"
)

// wrappers precede the command word without being it.
var wrappers = map[string]bool{"env": true, "cross-env": true, "time": true, "nohup": true, "exec": true, "sudo": true,
	"command": true, "dotenv": true, "--": true, "RUN": true, "CMD": true, "ENTRYPOINT": true, "$": true}

// runners run a package's bin by name: npx N, pnpm exec N, pnpm dlx N, npm exec N, yarn N.
var runners = map[string]bool{"npx": true, "pnpx": true, "bunx": true, "yarn": true, "pnpm": true, "npm": true}

func unquote(word string) string { return strings.Trim(word, `'"`) }

// commandLines treats every line of a file (comments blanked) as a command line.
func (s *scanner) commandLines(name, surface string, lx *lexed, only map[int]bool) {
	for line := 1; line <= len(lx.lines); line++ {
		if only != nil && !only[line] {
			continue
		}
		s.commandLine(lx.lineText(lx.code, line), name, line, surface)
	}
}

// commandLine is categories 3 and 4 on one command line: a command word equal to a bin name,
// or a runner followed by N or a bin name (bin); N or N/sub as a whole word (argument).
func (s *scanner) commandLine(text, name string, line int, surface string) {
	if strings.TrimSpace(text) == "" {
		return
	}
	if surface == SurfaceScripts {
		s.importsIn(text, name, line, surface)
	}
	for _, segment := range segmentPattern.Split(text, -1) {
		command, target := commandWords(segment)
		for _, dep := range s.bins[command] {
			s.add(dep, name, line, surface, CategoryBin)
		}
		if dep, ok := s.names[target]; ok {
			s.add(dep, name, line, surface, CategoryBin)
		}
		for _, dep := range s.bins[target] {
			s.add(dep, name, line, surface, CategoryBin)
		}
	}
	for _, token := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(argumentDelimiters, r) }) {
		candidate := token
		if at := strings.LastIndexByte(candidate, '@'); at > 0 {
			candidate = candidate[:at]
		}
		if dep, ok := s.dependency(candidate); ok {
			s.add(dep, name, line, surface, CategoryArgument)
		}
	}
}

// commandWords reads one command: its command word, skipping VAR=value assignments, wrappers
// (env, cross-env, exec, a path to env) and YAML keys; and, when the command is a runner
// (npx, pnpm exec, yarn), the package or bin it runs.
func commandWords(segment string) (command, target string) {
	words := strings.Fields(segment)
	i := 0
	for i < len(words) && (assignmentPattern.MatchString(words[i]) || wrappers[path.Base(unquote(words[i]))] || words[i] == "-" ||
		strings.HasSuffix(words[i], ":") || strings.HasPrefix(words[i], "-") && i > 0) {
		i++
	}
	if i >= len(words) {
		return "", ""
	}
	command = strings.TrimLeft(unquote(strings.Trim(words[i], "[],")), "@-")
	if strings.Contains(command, ".bin/") || strings.HasPrefix(command, "./") {
		command = command[strings.LastIndexByte(command, '/')+1:]
	}
	if !runners[command] {
		return command, ""
	}
	for j := i + 1; j < len(words); j++ {
		word := unquote(words[j])
		switch {
		case word == "exec" || word == "dlx" || word == "x" || word == "run":
			continue
		case word == "-p" || word == "--package":
			j++
			continue
		case strings.HasPrefix(word, "-"):
			continue
		}
		if at := strings.LastIndexByte(word, '@'); at > 0 {
			word = word[:at]
		}
		return command, word
	}
	return command, ""
}

// quoteSegments splits text into commands at shell separators, quotes and markup angle
// brackets, so a command held in a quoted configuration value ("tsc --noEmit") or a <pre>
// block starts a segment.
var quoteSegments = regexp.MustCompile("&&|\\|\\||;|\\||\\$\\(|`|\\(|\\)|&|\"|'|<|>")

// binMentions is category 7 for the bins of a dependency on the config, other and markup
// surfaces: a member of the bin set as a whole command word, so a tool a configuration runs
// (lint-staged's "tsc --noEmit", nodemon's "exec") holds the dependency at least at
// mention_only.
func (s *scanner) binMentions(text, name string, line int) {
	for _, segment := range quoteSegments.Split(text, -1) {
		command, target := commandWords(segment)
		for _, word := range []string{command, target} {
			for _, dep := range s.bins[word] {
				s.mention(dep, name, line)
			}
		}
	}
}

// nameByte is a character that can be part of a package name or a path written beside one.
func nameByte(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_$.-@/~", r)
}

// mentionText is category 7: N, or with bins a bin name, as a whole word. A longer name that
// merely contains N (N-extra, my-N, @scope/N, N.extra) is a different word.
func (s *scanner) mentionText(text, name string, line int, bins bool) {
	for _, token := range strings.FieldsFunc(text, func(r rune) bool { return !nameByte(r) }) {
		token = strings.TrimRight(strings.TrimLeft(token, "~"), ".-/")
		candidates := []string{token}
		if at := strings.LastIndexByte(token, '@'); at > 0 {
			candidates = append(candidates, token[:at])
		}
		if strings.Contains(token, "/") {
			candidates = append(candidates, packageName(token))
		}
		for _, c := range candidates {
			if dep, ok := s.names[c]; ok {
				s.mention(dep, name, line)
			}
			if bins {
				for _, dep := range s.bins[c] {
					s.mention(dep, name, line)
				}
			}
		}
	}
}

// commandKeys are YAML keys whose values are command lines: run: and script: and their
// relatives.
func commandKey(key string) bool {
	switch key {
	case "run", "script", "command", "commands", "cmd", "entrypoint", "install", "before_install":
		return true
	}
	return strings.HasSuffix(key, "script")
}

type yamlKey struct {
	indent int
	key    string
}

// yaml is categories 2, 3, 4 and 6 in a YAML config file: values and keys under a loader key,
// run: and script: values (inline, block scalars and list items) as command lines, and
// top-level keys.
func (s *scanner) yaml(name string, lx *lexed) {
	var stack []yamlKey
	block := -1
	blockCommand := false
	for line := 1; line <= len(lx.lines); line++ {
		text := lx.lineText(lx.code, line)
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			continue
		}
		indent := len(text) - len(strings.TrimLeft(text, " \t"))
		if block >= 0 {
			if indent > block {
				if blockCommand {
					s.commandLine(trimmed, name, line, SurfaceConfig)
				}
				continue
			}
			block = -1
		}
		item := false
		for strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
			item = true
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
		}
		for len(stack) > 0 && (stack[len(stack)-1].indent > indent || !item && stack[len(stack)-1].indent == indent) {
			stack = stack[:len(stack)-1]
		}
		key, value, isKey := yamlPair(trimmed)
		underLoader, underCommand := false, false
		for _, k := range stack {
			underLoader = underLoader || loaderKeys[k.key]
		}
		if len(stack) > 0 {
			underCommand = commandKey(stack[len(stack)-1].key)
		}
		if !isKey {
			if underLoader {
				s.loaderLiteral(unquote(trimmed), name, line, SurfaceConfig)
			}
			if underCommand {
				s.commandLine(trimmed, name, line, SurfaceConfig)
			}
			continue
		}
		if indent == 0 && !item {
			if dep, ok := s.names[key]; ok {
				s.add(dep, name, line, SurfaceConfig, CategoryConfigKey)
			}
		}
		if underLoader {
			s.loaderLiteral(key, name, line, SurfaceConfig)
		}
		if underLoader || loaderKeys[key] {
			for _, v := range flowItems(value) {
				s.loaderLiteral(v, name, line, SurfaceConfig)
			}
		}
		if commandKey(key) && value != "" && value[0] != '|' && value[0] != '>' {
			s.commandLine(value, name, line, SurfaceConfig)
		}
		if value == "" || value[0] == '|' || value[0] == '>' {
			if value != "" {
				block, blockCommand = indent, commandKey(key)
			}
			stack = append(stack, yamlKey{indent, key})
			if item {
				stack[len(stack)-1].indent = indent + 2
			}
		}
	}
}

// yamlPair splits "key: value"; a scalar list item is not a pair.
func yamlPair(text string) (string, string, bool) {
	quoted := strings.HasPrefix(text, `"`) || strings.HasPrefix(text, `'`)
	if quoted {
		end := strings.IndexByte(text[1:], text[0])
		if end < 0 {
			return "", "", false
		}
		rest := strings.TrimSpace(text[end+2:])
		if !strings.HasPrefix(rest, ":") {
			return "", "", false
		}
		return text[1 : end+1], strings.TrimSpace(rest[1:]), true
	}
	i := strings.Index(text, ":")
	if i <= 0 || i+1 < len(text) && text[i+1] != ' ' && text[i+1] != '\t' {
		return "", "", false
	}
	return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:]), true
}

// flowItems is a YAML value as scalars: a flow sequence's items, or the value itself.
func flowItems(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{") {
		value = strings.Trim(value, "[]{}")
		var out []string
		for _, item := range strings.Split(value, ",") {
			key, _, isKey := yamlPair(strings.TrimSpace(item))
			if isKey {
				item = key
			}
			out = append(out, unquote(strings.TrimSpace(item)))
		}
		return out
	}
	return []string{unquote(value)}
}

// tomlKeys is category 6 in a TOML or other key = value config file: the keys before the
// first table header.
func (s *scanner) tomlKeys(name string, lx *lexed) {
	for line := 1; line <= len(lx.lines); line++ {
		text := strings.TrimSpace(lx.lineText(lx.code, line))
		if strings.HasPrefix(text, "[") {
			return
		}
		key, _, ok := strings.Cut(text, "=")
		if !ok {
			continue
		}
		if dep, found := s.names[unquote(strings.TrimSpace(key))]; found {
			s.add(dep, name, line, SurfaceConfig, CategoryConfigKey)
		}
	}
}
