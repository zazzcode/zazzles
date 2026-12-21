package usage

import (
	"encoding/json"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
)

// dependencySections are the package.json fields never matched: they declare, not use.
var dependencySections = map[string]bool{"dependencies": true, "devDependencies": true, "optionalDependencies": true,
	"peerDependencies": true, "bundledDependencies": true, "bundleDependencies": true, "overrides": true,
	"resolutions": true, "pnpm": true}

// metadataFields are package.json fields of prose and package metadata: their strings are
// not command lines (a description naming N is a mention, not an argument). Every other
// field's strings are treated as possible command lines, as tool configurations hold them
// (lint-staged, husky, nodemon), which only errs toward referenced.
var metadataFields = map[string]bool{"description": true, "keywords": true, "author": true, "contributors": true,
	"maintainers": true, "license": true, "homepage": true, "repository": true, "bugs": true, "funding": true,
	"version": true, "private": true, "engines": true, "os": true, "cpu": true, "files": true, "directories": true,
	"publishConfig": true, "workspaces": true, "packageManager": true}

// declaringSections are the sections whose keys declare a dependency with a spec.
var declaringSections = map[string]bool{"dependencies": true, "devDependencies": true, "optionalDependencies": true, "peerDependencies": true}

// jsonToken is one token of a JSON document with its line.
type jsonToken struct {
	kind  byte // { } [ ] : , s (string) v (other scalar)
	value string
	line  int
}

// jsonTokens tokenizes a JSON document, or reports false when it is not one.
func jsonTokens(data []byte) ([]jsonToken, bool) {
	if !json.Valid(data) {
		return nil, false
	}
	var out []jsonToken
	line := 1
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case c == '\n':
			line++
		case c == '"':
			k := i + 1
			for k < len(data) && data[k] != '"' {
				if data[k] == '\\' {
					k++
				}
				k++
			}
			var value string
			if json.Unmarshal(data[i:k+1], &value) != nil {
				return nil, false
			}
			out = append(out, jsonToken{kind: 's', value: value, line: line})
			i = k
		case strings.IndexByte("{}[]:,", c) >= 0:
			out = append(out, jsonToken{kind: c, line: line})
		case !spaceByte(c):
			k := i
			for k < len(data) && strings.IndexByte("{}[]:, \t\r\n", data[k]) < 0 {
				k++
			}
			out = append(out, jsonToken{kind: 'v', value: string(data[i:k]), line: line})
			i = k - 1
		}
	}
	return out, true
}

// packageJSON walks one package.json: its scripts object as scripts command lines, its
// dependency sections never matched (only recorded as declarations), and every other field
// on the config surface.
type packageJSON struct {
	s      *scanner
	name   string
	tokens []jsonToken
	at     int
}

// scanPackageJSON reads one package.json, a single file on the config surface.
func (s *scanner) scanPackageJSON(name string, data []byte) {
	tokens, ok := jsonTokens(data)
	if !ok {
		s.unscanned = true
		lx := lexPlain(data)
		for line := 1; line <= len(lx.lines); line++ {
			s.mentionText(lx.lineText(data, line), name, line, false)
		}
		return
	}
	p := &packageJSON{s: s, name: name, tokens: tokens}
	p.value(nil)
}

func (p *packageJSON) next() jsonToken {
	if p.at >= len(p.tokens) {
		return jsonToken{}
	}
	t := p.tokens[p.at]
	p.at++
	return t
}

// value walks one value at the key path.
func (p *packageJSON) value(keys []string) {
	t := p.next()
	switch t.kind {
	case '{':
		for {
			k := p.next()
			if k.kind != 's' {
				return
			}
			p.next() // :
			p.key(keys, k)
			child := append(append([]string{}, keys...), k.value)
			p.value(child)
			if p.next().kind != ',' {
				return
			}
		}
	case '[':
		if p.at < len(p.tokens) && p.tokens[p.at].kind == ']' {
			p.at++
			return
		}
		for {
			p.value(append(append([]string{}, keys...), "[]"))
			if p.next().kind != ',' {
				return
			}
		}
	case 's':
		p.scalar(keys, t)
	}
}

// key matches an object key: config-key for N outside the dependency sections, loader under
// a loader key, and a declaration inside a dependency section.
func (p *packageJSON) key(keys []string, k jsonToken) {
	s := p.s
	section := k.value
	if len(keys) > 0 {
		section = keys[0]
	}
	if dependencySections[section] {
		if len(keys) == 1 && declaringSections[section] {
			s.declared[k.value] = true
			s.declaredIn[k.value]++
			if p.at < len(p.tokens) && p.tokens[p.at].kind == 's' && opaqueSpec(p.tokens[p.at].value) {
				s.opaque[k.value] = true
			}
		}
		return
	}
	if dep, ok := s.names[k.value]; ok {
		s.add(dep, p.name, k.line, SurfaceConfig, CategoryConfigKey)
	}
	if underLoader(keys) {
		s.loaderLiteral(k.value, p.name, k.line, SurfaceConfig)
	}
	s.mentionText(k.value, p.name, k.line, false)
}

// scalar matches a string value: a scripts entry as a command line; any other field outside
// the dependency sections on the config surface.
func (p *packageJSON) scalar(keys []string, t jsonToken) {
	s := p.s
	if len(keys) == 0 || dependencySections[keys[0]] {
		return
	}
	text := []byte(t.value)
	lineOf := func(int) int { return t.line }
	if keys[0] == "scripts" && len(keys) == 2 {
		s.commandLine(t.value, p.name, t.line, SurfaceScripts)
		s.pathsIn(text, lineOf, p.name, SurfaceScripts)
		s.mentionText(t.value, p.name, t.line, false)
		return
	}
	if keys[0] == "name" && len(keys) == 1 {
		s.localNames[t.value] = true
		return
	}
	if underLoader(keys) {
		s.loaderLiteral(t.value, p.name, t.line, SurfaceConfig)
	}
	if !metadataFields[keys[0]] {
		s.commandLine(t.value, p.name, t.line, SurfaceConfig)
	}
	s.pathsIn(text, lineOf, p.name, SurfaceConfig)
	s.mentionText(t.value, p.name, t.line, false)
}

func underLoader(keys []string) bool {
	for _, k := range keys {
		if loaderKeys[k] {
			return true
		}
	}
	return false
}

// Installed is what the usage scan reads from an installed package's package.json.
type Installed struct {
	Bins []string
	// InstallScript is true when scripts has a preinstall, install or postinstall entry, as npm
	// records hasInstallScript, or when scripts is not an object and cannot be checked.
	InstallScript bool
}

// InstalledPackage reads the bin names and install script of a package installed at
// dir/node_modules/<name> from its package.json, for a lockfile that records neither. fsys must
// not follow links out of the repository (an os.Root's file system does not). It reports false
// when the file cannot be read or decoded, or its bin field cannot be read.
func InstalledPackage(fsys fs.FS, dir, name string) (Installed, bool) {
	file := path.Join(dir, "node_modules", name, "package.json")
	info, err := fs.Stat(fsys, file)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return Installed{}, false
	}
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return Installed{}, false
	}
	var manifest struct {
		Name    string          `json:"name"`
		Bin     json.RawMessage `json:"bin"`
		Scripts json.RawMessage `json:"scripts"`
	}
	if json.Unmarshal(data, &manifest) != nil {
		return Installed{}, false
	}
	bins, ok := BinNames(name, manifest.Bin)
	if !ok {
		return Installed{}, false
	}
	return Installed{Bins: bins, InstallScript: installScript(manifest.Scripts)}, true
}

// InstalledBins reads the bin names of an installed package; see InstalledPackage.
func InstalledBins(fsys fs.FS, dir, name string) ([]string, bool) {
	p, ok := InstalledPackage(fsys, dir, name)
	return p.Bins, ok
}

// installScript reports a preinstall, install or postinstall script with a value npm treats as
// set. A scripts field that is not an object cannot be checked and counts as one.
func installScript(raw json.RawMessage) bool {
	if len(raw) == 0 || string(raw) == "null" {
		return false
	}
	var scripts map[string]any
	if json.Unmarshal(raw, &scripts) != nil {
		return true
	}
	for _, key := range []string{"preinstall", "install", "postinstall"} {
		if v := scripts[key]; v != nil && v != "" && v != false {
			return true
		}
	}
	return false
}

// BinNames reads a package's bin field: an object of command names, or one string, which
// npm names after the package without its scope. No field means no bins.
func BinNames(name string, raw json.RawMessage) ([]string, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, true
	}
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return []string{name[strings.LastIndexByte(name, '/')+1:]}, true
	}
	var named map[string]string
	if json.Unmarshal(raw, &named) != nil {
		return nil, false
	}
	return slices.Sorted(maps.Keys(named)), true
}

// opaqueSpec reports a git, URL or path declaration.
func opaqueSpec(spec string) bool {
	spec = strings.TrimSpace(spec)
	for _, prefix := range []string{"git:", "git+", "github:", "gitlab:", "bitbucket:", "gist:", "http:", "https:", "file:",
		"link:", "portal:", "./", "../", "/", "~/"} {
		if strings.HasPrefix(spec, prefix) {
			return true
		}
	}
	return strings.Contains(spec, "/") && !strings.HasPrefix(spec, "@") && !strings.HasPrefix(spec, "npm:") &&
		!strings.HasPrefix(spec, "workspace:")
}
