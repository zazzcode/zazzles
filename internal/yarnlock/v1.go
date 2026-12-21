package yarnlock

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// v1Entry collects one entry while its lines are read.
type v1Entry struct {
	line     int
	specs    []string
	fields   map[string]string
	blocks   map[string]map[string]string
	open     map[string]string // the block whose pairs follow
	openName string
}

// readV1 reads the classic format in the form Yarn writes it and in the form npm writes it: a
// field name, a value, a block's package name and a specifier may each be quoted or bare.
func readV1(lines []string) (Lock, error) {
	var entries []*v1Entry
	var current *v1Entry
	for n, line := range lines {
		at := n + 1
		if line == "" {
			// A blank line ends an entry: a field after it belongs to no entry.
			current = nil
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " "))
		body := line[indent:]
		switch indent {
		case 0:
			if strings.HasPrefix(body, "#") {
				continue
			}
			specs, err := header(body)
			if err != nil {
				return Lock{}, fmt.Errorf("line %d: %v", at, err)
			}
			current = &v1Entry{line: at, specs: specs, fields: map[string]string{}, blocks: map[string]map[string]string{}}
			entries = append(entries, current)
		case 2:
			if current == nil {
				return Lock{}, fmt.Errorf("line %d: field outside an entry", at)
			}
			current.open = nil
			key, rest, err := token(body, ' ')
			if err != nil {
				return Lock{}, fmt.Errorf("line %d: %v", at, err)
			}
			if rest == ":" || rest == "" && strings.HasSuffix(key, ":") && !strings.HasPrefix(body, `"`) {
				name := strings.TrimSuffix(key, ":")
				if name != "dependencies" && name != "optionalDependencies" {
					return Lock{}, fmt.Errorf("line %d: unknown block %q", at, name)
				}
				if _, dup := current.blocks[name]; dup {
					return Lock{}, fmt.Errorf("line %d: duplicate field %q", at, name)
				}
				current.open = map[string]string{}
				current.openName = name
				current.blocks[name] = current.open
				continue
			}
			if key == "dependencies" || key == "optionalDependencies" {
				return Lock{}, fmt.Errorf("line %d: %s is not a block", at, key)
			}
			value, err := pairValue(rest)
			if err != nil {
				return Lock{}, fmt.Errorf("line %d: %v", at, err)
			}
			if _, dup := current.fields[key]; dup {
				return Lock{}, fmt.Errorf("line %d: duplicate field %q", at, key)
			}
			current.fields[key] = value
		case 4:
			if current == nil || current.open == nil {
				return Lock{}, fmt.Errorf("line %d: dependency outside a block", at)
			}
			name, rest, err := token(body, ' ')
			if err != nil {
				return Lock{}, fmt.Errorf("line %d: %v", at, err)
			}
			value, err := pairValue(rest)
			if err != nil {
				return Lock{}, fmt.Errorf("line %d: %v", at, err)
			}
			if _, dup := current.open[name]; dup || name == "" {
				return Lock{}, fmt.Errorf("line %d: duplicate field %q in %s", at, name, current.openName)
			}
			current.open[name] = value
		default:
			return Lock{}, fmt.Errorf("line %d: indentation of %d spaces", at, indent)
		}
	}
	if len(entries) == 0 && !onlyComments(lines) {
		return Lock{}, errors.New("not a v1 or Berry lockfile")
	}
	lock := Lock{Format: V1, Version: 1}
	unsourced := map[string]bool{}
	for _, raw := range entries {
		e, err := raw.entry()
		if err != nil {
			return Lock{}, fmt.Errorf("line %d: %v", raw.line, err)
		}
		if e.Kind == Registry && e.Source == Unknown {
			unsourced[e.Name+"@"+e.Version] = true
		}
		lock.Entries = append(lock.Entries, e)
	}
	if len(unsourced) > 0 {
		lock.Limits = append(lock.Limits, fmt.Sprintf("%d locked packages have no resolved URL; their registry is not known", len(unsourced)))
	}
	return lock, nil
}

func onlyComments(lines []string) bool {
	for _, line := range lines {
		if line != "" && !strings.HasPrefix(line, "#") {
			return false
		}
	}
	return true
}

// entry classifies a v1 entry by where it resolves (D-5).
func (raw *v1Entry) entry() (Entry, error) {
	version := raw.fields["version"]
	if version == "" {
		return Entry{}, errors.New("entry has no version")
	}
	e := Entry{Descriptors: raw.specs, Version: version,
		Dependencies: raw.blocks["dependencies"], Optional: raw.blocks["optionalDependencies"]}
	if len(e.Dependencies) == 0 {
		e.Dependencies = nil
	}
	if len(e.Optional) == 0 {
		e.Optional = nil
	}
	// Every specifier of one entry names the same package, through an alias or not.
	for _, spec := range raw.specs {
		name, selector := SplitSpecifier(spec)
		if selector == "" {
			return Entry{}, fmt.Errorf("specifier %q has no range", spec)
		}
		if alias, ok := aliasName(selector); ok {
			name = alias
		}
		if e.Name != "" && name != e.Name {
			return Entry{}, fmt.Errorf("one entry names both %q and %q", e.Name, name)
		}
		e.Name = name
	}
	resolved, hasResolved := raw.fields["resolved"]
	switch {
	case hasResolved:
		name, registry, public := tarball(resolved, version)
		if !registry {
			e.Kind, e.Commit = Other, commit(resolved)
			break
		}
		e.Kind, e.Name, e.Source = Registry, name, Private
		if public {
			e.Source = Public
		}
	default:
		// An offline mirror writes no resolved URL. The entry is a registry copy only when every
		// specifier can only name a registry package.
		e.Kind, e.Source = Registry, Unknown
		for _, spec := range raw.specs {
			if _, r := SplitSpecifier(spec); !registryRange(r) {
				e.Kind, e.Source = Other, ""
			}
		}
		if e.Kind == Registry && !ValidName(e.Name) {
			return Entry{}, fmt.Errorf("invalid package name %q", e.Name)
		}
	}
	return e, nil
}

// header splits an entry header, a comma-separated list of specifiers ending in ":".
func header(body string) ([]string, error) {
	rest, ok := strings.CutSuffix(body, ":")
	if !ok {
		return nil, errors.New("entry header does not end in \":\"")
	}
	var specs []string
	seen := map[string]bool{}
	for {
		spec, tail, err := token(strings.TrimLeft(rest, " "), ',')
		if err != nil {
			return nil, err
		}
		spec = strings.TrimSpace(spec)
		if spec == "" || seen[spec] {
			return nil, fmt.Errorf("invalid specifier list %q", body)
		}
		seen[spec] = true
		specs = append(specs, spec)
		if tail == "" {
			break
		}
		rest, ok = strings.CutPrefix(tail, ",")
		if !ok {
			return nil, fmt.Errorf("invalid specifier list %q", body)
		}
	}
	return sortedKeys(seen), nil
}

// token reads a quoted string, decoded as a JSON string, or a bare token up to stop.
func token(s string, stop byte) (string, string, error) {
	if !strings.HasPrefix(s, `"`) {
		i := strings.IndexByte(s, stop)
		if i < 0 {
			return s, "", nil
		}
		return s[:i], s[i:], nil
	}
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			var value string
			if err := json.Unmarshal([]byte(s[:i+1]), &value); err != nil {
				return "", "", fmt.Errorf("invalid quoted string %s", s[:i+1])
			}
			return value, s[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("unterminated quoted string %s", s)
}

// pairValue reads the value after a field name or a block's package name: one space, then one
// quoted or bare token, then nothing.
func pairValue(rest string) (string, error) {
	value, ok := strings.CutPrefix(rest, " ")
	if !ok || value == "" || strings.HasPrefix(value, " ") {
		return "", fmt.Errorf("invalid field %q", rest)
	}
	v, tail, err := token(value, ' ')
	if err != nil {
		return "", err
	}
	if tail != "" {
		return "", fmt.Errorf("invalid field %q", rest)
	}
	return v, nil
}
