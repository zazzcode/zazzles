package yarnlock

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

type berryMeta struct {
	Optional bool `yaml:"optional"`
}

type berryEntry struct {
	Version              string               `yaml:"version"`
	Resolution           string               `yaml:"resolution"`
	Dependencies         map[string]string    `yaml:"dependencies"`
	PeerDependencies     map[string]string    `yaml:"peerDependencies"`
	DependenciesMeta     map[string]berryMeta `yaml:"dependenciesMeta"`
	PeerDependenciesMeta map[string]berryMeta `yaml:"peerDependenciesMeta"`
	Conditions           string               `yaml:"conditions"`
	Checksum             string               `yaml:"checksum"`
	Bin                  yaml.Node            `yaml:"bin"`
	LinkType             string               `yaml:"linkType"`
}

// readBerry reads a Berry lockfile, a YAML mapping whose __metadata.version is an integer.
func readBerry(data []byte) (Lock, error) {
	var doc yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&doc); err != nil {
		if strings.Contains(err.Error(), "already defined") {
			return Lock{}, err
		}
		return Lock{}, errors.New("not a v1 or Berry lockfile")
	}
	// A lockfile is one document; a second one would be read by no one and dropped.
	var next yaml.Node
	if err := decoder.Decode(&next); !errors.Is(err, io.EOF) {
		return Lock{}, errors.New("more than one YAML document")
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return Lock{}, errors.New("not a v1 or Berry lockfile")
	}
	root := doc.Content[0]
	var meta *yaml.Node
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "__metadata" {
			if meta != nil {
				return Lock{}, fmt.Errorf("line %d: duplicate __metadata", root.Content[i].Line)
			}
			meta = root.Content[i+1]
		}
	}
	if meta == nil || meta.Kind != yaml.MappingNode {
		return Lock{}, errors.New("not a v1 or Berry lockfile")
	}
	var metadata struct {
		Version yaml.Node `yaml:"version"`
	}
	if err := meta.Decode(&metadata); err != nil {
		return Lock{}, errors.New("invalid __metadata")
	}
	var version int
	if metadata.Version.Tag != "!!int" || metadata.Version.Decode(&version) != nil ||
		version < minBerryVersion || version > maxBerryVersion {
		return Lock{}, fmt.Errorf("unsupported metadata version %s", metadata.Version.Value)
	}
	lock := Lock{Format: Berry, Version: version}
	if untested(version) {
		lock.Limits = append(lock.Limits, fmt.Sprintf("yarn.lock metadata version %d is untested", version))
	}
	for i := 0; i < len(root.Content); i += 2 {
		key, value := root.Content[i], root.Content[i+1]
		if key.Value == "__metadata" {
			continue
		}
		var raw berryEntry
		if value.Kind != yaml.MappingNode || value.Decode(&raw) != nil {
			return Lock{}, fmt.Errorf("line %d: invalid entry %q", key.Line, key.Value)
		}
		e, err := berry(key.Value, raw)
		if err != nil {
			return Lock{}, fmt.Errorf("line %d: %v", key.Line, err)
		}
		e.BinsKnown = e.BinsKnown && version >= binsVersion && (e.Kind == Registry || e.Kind == Patch)
		lock.Entries = append(lock.Entries, e)
	}
	return lock, nil
}

// berry classifies one Berry entry by its resolution (D-5).
func berry(key string, raw berryEntry) (Entry, error) {
	if raw.Version == "" {
		return Entry{}, errors.New("entry has no version")
	}
	if raw.Resolution == "" {
		return Entry{}, errors.New("entry has no resolution")
	}
	seen := map[string]bool{}
	for d := range strings.SplitSeq(key, ", ") {
		if name, _ := SplitSpecifier(d); name == "" || d == "" || seen[d] || joined(d) {
			return Entry{}, fmt.Errorf("invalid descriptor list %q", key)
		}
		seen[d] = true
	}
	name, reference := SplitSpecifier(raw.Resolution)
	e := Entry{Descriptors: sortedKeys(seen), Name: name, Version: raw.Version, Resolution: raw.Resolution}
	protocol, rest, _ := strings.Cut(reference, ":")
	switch protocol {
	case "npm":
		version, params, _ := strings.Cut(rest, "::")
		if version != raw.Version {
			return Entry{}, fmt.Errorf("version %q does not match resolution %q", raw.Version, raw.Resolution)
		}
		if !ValidName(name) {
			return Entry{}, fmt.Errorf("invalid package name %q", name)
		}
		e.Kind, e.Source = Registry, Unknown
		if values, err := url.ParseQuery(params); err != nil {
			return Entry{}, fmt.Errorf("invalid resolution parameters %q", raw.Resolution)
		} else if archive := values.Get("__archiveUrl"); archive != "" {
			// An archive URL names the tarball's host; another host means a private registry.
			if _, registry, public := tarball(archive, version); !registry || !public {
				e.Source = Private
			}
		}
	case "workspace":
		e.Kind, e.Member = Workspace, rest
	case "patch":
		inner, path, ok := strings.Cut(rest, "#")
		base, err := url.PathUnescape(inner)
		if !ok || err != nil || base == "" {
			return Entry{}, fmt.Errorf("invalid patch resolution %q", raw.Resolution)
		}
		path, _, _ = strings.Cut(path, "::")
		e.Kind, e.Base, e.BuiltinPatch = Patch, base, strings.Contains(path, "builtin<")
	default:
		e.berrySource(reference)
	}
	for dep, rng := range raw.Dependencies {
		if raw.DependenciesMeta[dep].Optional {
			if e.Optional == nil {
				e.Optional = map[string]string{}
			}
			e.Optional[dep] = rng
			continue
		}
		if e.Dependencies == nil {
			e.Dependencies = map[string]string{}
		}
		e.Dependencies[dep] = rng
	}
	if len(raw.PeerDependencies) > 0 {
		e.Peers = raw.PeerDependencies
	}
	for peer, meta := range raw.PeerDependenciesMeta {
		if meta.Optional {
			e.OptionalPeers = append(e.OptionalPeers, peer)
		}
	}
	slices.Sort(e.OptionalPeers)
	e.Platforms, e.Architectures = conditions(raw.Conditions)
	if raw.Bin.Kind == yaml.MappingNode {
		for i := 0; i < len(raw.Bin.Content); i += 2 {
			e.Bins = append(e.Bins, raw.Bin.Content[i].Value)
		}
		slices.Sort(e.Bins)
	}
	// Any other form of bin leaves the names unknown.
	e.BinsKnown = raw.Bin.IsZero() || raw.Bin.Kind == yaml.MappingNode
	return e, nil
}

// joined reports whether a descriptor holds a second one after a comma with no space, which
// Yarn never writes: "left@npm:^1.0.0,right@npm:^2.0.0" read as one descriptor would match no
// lookup.
func joined(d string) bool {
	i := strings.LastIndexByte(d, ',')
	if i < 0 {
		return false
	}
	name, selector := SplitSpecifier(d[i+1:])
	return selector != "" && ValidName(name)
}

// conditions reads terms joined by " & ". os= fills the platforms and cpu= the architectures;
// libc= is accepted and not kept. A condition with any other term or operator fills nothing.
func conditions(s string) (platforms, architectures []string) {
	if s == "" {
		return nil, nil
	}
	for term := range strings.SplitSeq(s, " & ") {
		key, value, ok := strings.Cut(term, "=")
		if !ok || value == "" || strings.ContainsAny(value, "=!|&() ") || strings.ContainsAny(key, "!|&() ") {
			return nil, nil
		}
		switch key {
		case "os":
			platforms = append(platforms, value)
		case "cpu":
			architectures = append(architectures, value)
		case "libc":
		default:
			return nil, nil
		}
	}
	return platforms, architectures
}
