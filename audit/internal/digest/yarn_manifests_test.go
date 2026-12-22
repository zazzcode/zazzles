package digest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// The declarations of a fixture's manifests and the layout of a manifest Yarn rewrote
// (specification audit/22, D-4): what the delta rule reads from the manifests before and after.
// declarationSections are the manifest fields a template may change; edgeSections are those
// that declare a dependency edge.
var (
	declarationSections = []string{"dependencies", "devDependencies", "optionalDependencies", "peerDependencies", "resolutions"}
	edgeSections        = []string{"dependencies", "devDependencies", "optionalDependencies"}
)

// manifestDecl is what one package.json declares.
type manifestDecl struct {
	name     string
	sections map[string]map[string]string
}

// declSet is the declarations of a project's manifests, by file path.
type declSet map[string]manifestDecl

func readDecls(files map[string][]byte) (declSet, error) {
	out := declSet{}
	for file, data := range files {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, fmt.Errorf("%s: %v", file, err)
		}
		m := manifestDecl{sections: map[string]map[string]string{}}
		if raw["name"] != nil {
			_ = json.Unmarshal(raw["name"], &m.name)
		}
		for _, section := range declarationSections {
			if raw[section] == nil {
				continue
			}
			var values map[string]string
			if err := json.Unmarshal(raw[section], &values); err != nil {
				return nil, fmt.Errorf("%s: %s: %v", file, section, err)
			}
			if len(values) > 0 {
				m.sections[section] = values
			}
		}
		out[file] = m
	}
	return out, nil
}

// apply derives the after declarations from the before ones and a record's manifest_delta.
func (d declSet) apply(moves []manifestMove) declSet {
	out := declSet{}
	for file, m := range d {
		c := manifestDecl{name: m.name, sections: map[string]map[string]string{}}
		for section, values := range m.sections {
			c.sections[section] = maps.Clone(values)
		}
		out[file] = c
	}
	for _, move := range moves {
		if move.Reformatted {
			continue
		}
		m, ok := out[move.File]
		if !ok {
			m = manifestDecl{sections: map[string]map[string]string{}}
			out[move.File] = m
		}
		if move.To == "" {
			delete(m.sections[move.Section], move.Name)
			if len(m.sections[move.Section]) == 0 {
				delete(m.sections, move.Section)
			}
			continue
		}
		if m.sections[move.Section] == nil {
			m.sections[move.Section] = map[string]string{}
		}
		m.sections[move.Section][move.Name] = move.To
	}
	return out
}

// diffDecls lists every declaration that differs, in file, section and name order.
func diffDecls(before, after declSet) []manifestMove {
	var out []manifestMove
	files := slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
		for f := range before {
			yield(f, true)
		}
		for f := range after {
			yield(f, true)
		}
	})))
	for _, file := range files {
		for _, section := range declarationSections {
			b, a := before[file].sections[section], after[file].sections[section]
			names := slices.Sorted(maps.Keys(maps.Collect(func(yield func(string, bool) bool) {
				for n := range b {
					yield(n, true)
				}
				for n := range a {
					yield(n, true)
				}
			})))
			for _, name := range names {
				if b[name] != a[name] {
					out = append(out, manifestMove{File: file, Section: section, Name: name, From: b[name], To: a[name]})
				}
			}
		}
	}
	return out
}

// manifestLayout compares a manifest before and after a case beyond its declarations: other
// reports a change to any field that is not a declaration section, reformatted a layout rewritten
// beyond the declarations (indentation, spacing or the order of fields). The fixtures are written
// with two-space indentation, as Yarn and npm write a manifest.
func manifestLayout(before, after []byte) (other, reformatted bool, err error) {
	if bytes.Equal(before, after) {
		return false, false, nil
	}
	beforeKeys, beforeFields, err := orderedFields(before)
	if err != nil {
		return false, false, err
	}
	afterKeys, afterFields, err := orderedFields(after)
	if err != nil {
		return false, false, err
	}
	rest := func(keys []string) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return slices.Contains(declarationSections, k) })
	}
	b, a := rest(beforeKeys), rest(afterKeys)
	if !slices.Equal(slices.Sorted(slices.Values(b)), slices.Sorted(slices.Values(a))) {
		other = true
	}
	for _, key := range b {
		var x, y any
		if afterFields[key] == nil || json.Unmarshal(beforeFields[key], &x) != nil || json.Unmarshal(afterFields[key], &y) != nil {
			continue
		}
		xs, _ := json.Marshal(x)
		ys, _ := json.Marshal(y)
		if !bytes.Equal(xs, ys) {
			other = true
		}
	}
	common := func(keys []string, in map[string]json.RawMessage) []string {
		return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return in[k] == nil })
	}
	if !slices.Equal(common(beforeKeys, afterFields), common(afterKeys, beforeFields)) {
		reformatted = true
	}
	var compact, indented bytes.Buffer
	if err := json.Compact(&compact, after); err != nil {
		return false, false, err
	}
	_ = json.Indent(&indented, compact.Bytes(), "", "  ")
	indented.WriteByte('\n')
	if !bytes.Equal(indented.Bytes(), after) {
		reformatted = true
	}
	return other, reformatted, nil
}

// orderedFields returns a JSON object's top-level keys in their written order, and its fields.
func orderedFields(data []byte) ([]string, map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		return nil, nil, err
	}
	var keys []string
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, nil, err
		}
		keys = append(keys, token.(string))
		var skip json.RawMessage
		if err := decoder.Decode(&skip); err != nil {
			return nil, nil, err
		}
	}
	return keys, fields, nil
}

// TestYarnManifestLayout tests what a manifest change beyond the declarations is.
func TestYarnManifestLayout(t *testing.T) {
	base := "{\n  \"name\": \"zz-app\",\n  \"version\": \"1.0.0\",\n  \"workspaces\": [\n    \"packages/*\"\n  ],\n  \"dependencies\": {\n    \"zz-leaf\": \"^1.0.0\"\n  }\n}\n"
	for _, lc := range []struct {
		name, after        string
		other, reformatted bool
	}{
		{"unchanged", base, false, false},
		{"a declaration", strings.Replace(base, "^1.0.0", "^1.0.1", 1), false, false},
		{"an empty section left", strings.Replace(base, "{\n    \"zz-leaf\": \"^1.0.0\"\n  }", "{}", 1), false, false},
		{"another field", strings.Replace(base, "\"1.0.0\"", "\"2.0.0\"", 1), true, false},
		{"reformatted", strings.Replace(base, "[\n    \"packages/*\"\n  ]", "[\"packages/*\"]", 1), false, true},
		{"reordered", "{\n  \"version\": \"1.0.0\",\n  \"name\": \"zz-app\",\n  \"workspaces\": [\n    \"packages/*\"\n  ],\n  \"dependencies\": {\n    \"zz-leaf\": \"^1.0.0\"\n  }\n}\n", false, true},
	} {
		other, reformatted, err := manifestLayout([]byte(base), []byte(lc.after))
		if err != nil || other != lc.other || reformatted != lc.reformatted {
			t.Errorf("%s: other %v, reformatted %v, %v", lc.name, other, reformatted, err)
		}
	}
}
