package mavenproject

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"example.test/resolver/inventory"
	"example.test/resolver/maven"
)

// limitProvided names the packages that the build expects the server to supply.
const limitProvided = "provided"

// Class says how the resolution of a project ended. A project takes the highest class of its
// members.
type Class int

const (
	Resolved     Class = iota // nothing was left out
	Incomplete                // some dependencies could not be read; the libraries are kept
	Unresolvable              // no libraries: the project cannot be resolved as it is
	Unreadable                // no libraries: a document could not be read, or a bound was passed
)

// Outcome is the class of a project and, unless it is Resolved, the reason.
type Outcome struct {
	Class  Class
	Reason string
}

// KeepsLibraries reports whether Resolve returned an inventory.
func (o Outcome) KeepsLibraries() bool { return o.Class <= Incomplete }

// Resolve resolves every member of a project to one inventory. files are all POM files of the
// target. Members are resolved in the order of the project, so the same answers of the registry
// give the same inventory.
func Resolve(ctx context.Context, registry maven.Registry, files map[string][]byte, p Project) (inventory.Inventory, Outcome) {
	if p.Failure != "" {
		return inventory.Inventory{}, Outcome{Unresolvable, p.Failure}
	}
	options := maven.Options{Files: files, Parsed: maven.NewParsed()}
	for _, m := range p.Members {
		options.Members = append(options.Members, m.File)
	}
	result := inventory.Inventory{Schema: inventory.Schema, Level: inventory.Resolved}
	limits := subjects{}
	read := map[string]bool{}
	var stopped []*maven.Unresolvable
	var gaps []gap
	for _, m := range p.Members {
		graph, found, err := maven.Resolve(ctx, registry, m.File, options)
		var unresolvable *maven.Unresolvable
		if errors.As(err, &unresolvable) {
			stopped = append(stopped, unresolvable)
			continue
		}
		if err != nil {
			// The highest class. The other members would ask the same registry again.
			return inventory.Inventory{}, Outcome{Unreadable, unreadableReason(err, files)}
		}
		module := moduleOf(m, files[m.File], graph)
		result.Modules = append(result.Modules, module)
		for _, file := range graph.Files {
			read[file] = true
		}
		limits.addMember(module, found)
		gaps = append(gaps, gapsOf(module, found)...)
	}
	if stopped != nil {
		return inventory.Inventory{}, Outcome{Unresolvable, unresolvableReason(stopped)}
	}
	result.Limits = limits.sorted()
	result.Files = otherFiles(read, p.Members, files)
	if notRead := each(gaps); len(notRead) > 0 {
		return result, Outcome{Incomplete, incompleteReason(notRead)}
	}
	return result, Outcome{}
}

// otherFiles returns the files that the resolutions read and that are no member's own file, with
// their digests: a parent that a module reaches by a path decides versions as a manifest does, and
// no module names it.
func otherFiles(read map[string]bool, members []Member, files map[string][]byte) []inventory.File {
	for _, m := range members {
		delete(read, m.File)
	}
	var others []inventory.File
	for _, path := range slices.Sorted(maps.Keys(read)) {
		digest := sha256.Sum256(files[path])
		others = append(others, inventory.File{Path: path, SHA256: hex.EncodeToString(digest[:])})
	}
	return others
}

// moduleOf maps a graph to a module. Only the scope test is development.
func moduleOf(m Member, file []byte, graph maven.Graph) inventory.Module {
	digest := sha256.Sum256(file)
	module := inventory.Module{Path: m.Path, Manifest: m.File, ManifestSHA256: hex.EncodeToString(digest[:]),
		Name: graph.Name, Version: graph.Version}
	for _, n := range graph.Nodes {
		module.Packages = append(module.Packages, inventory.Package{Name: n.Name, Version: n.Version, Scope: n.Scope,
			Dev: n.Scope == "test", Direct: n.Direct, Missing: n.Missing})
	}
	for _, e := range graph.Edges {
		module.Edges = append(module.Edges, inventory.Edge{From: e.From, To: e.To, Requirement: e.Requirement, Scope: e.Scope})
	}
	return module
}

// subjects collects the limits of all members by kind, each subject once.
type subjects map[string]map[string]bool

func (s subjects) add(kind, subject string) {
	if s[kind] == nil {
		s[kind] = map[string]bool{}
	}
	s[kind][subject] = true
}

func (s subjects) addMember(module inventory.Module, limits []maven.Limit) {
	for _, l := range limits {
		for _, subject := range l.Subjects {
			s.add(l.Kind, subject)
		}
	}
	for _, p := range module.Packages {
		if p.Scope == "provided" || p.Scope == "system" {
			s.add(limitProvided, p.ID())
		}
	}
}

func (s subjects) sorted() []inventory.Limit {
	limits := []inventory.Limit{}
	for _, kind := range slices.Sorted(maps.Keys(s)) {
		limits = append(limits, inventory.Limit{Kind: kind, Subjects: slices.Sorted(maps.Keys(s[kind]))})
	}
	return limits
}

// gap is a dependency that could not be read. Two members with the same gap count once.
type gap struct{ key, text string }

// gapsOf returns what makes a member incomplete: the declarations that were left out, then the
// packages that the registry does not hold.
func gapsOf(module inventory.Module, limits []maven.Limit) []gap {
	var gaps []gap
	for _, l := range limits {
		if l.Kind == maven.LimitDeclarationsNotRead {
			for _, subject := range l.Subjects {
				gaps = append(gaps, gap{subject, subject})
			}
		}
	}
	for _, p := range module.Packages {
		if p.Missing != "" {
			gaps = append(gaps, gap{p.ID() + " " + p.Missing,
				fmt.Sprintf("%s needs %s, and Maven Central does not hold %s", module.Manifest, p.ID(), p.Missing)})
		}
	}
	return gaps
}

// each returns the texts of the gaps, each gap once, as the first member gives it.
func each(gaps []gap) []string {
	seen := map[string]bool{}
	var texts []string
	for _, g := range gaps {
		if !seen[g.key] {
			seen[g.key] = true
			texts = append(texts, g.text)
		}
	}
	return texts
}

func incompleteReason(texts []string) string {
	count := fmt.Sprintf("%d dependencies", len(texts))
	if len(texts) == 1 {
		count = "1 dependency"
	}
	return "Audit could not read " + count + ": " + strings.Join(firstOf(texts, "more"), "; ") + "."
}

// unresolvableReason names each file with its text, then every document that no repository gave.
func unresolvableReason(stopped []*maven.Unresolvable) string {
	var texts, documents []string
	for _, u := range stopped {
		texts = append(texts, fmt.Sprintf("Audit cannot resolve `%s`: %s.", u.File, u.Reason))
		documents = append(documents, u.NotFound...)
	}
	texts = firstOf(texts, "more files.")
	if len(documents) > 0 {
		slices.Sort(documents)
		texts = append(texts, "Not on Maven Central, and Audit reads no other repository: "+strings.Join(slices.Compact(documents), ", "))
	}
	return strings.Join(texts, " ")
}

func unreadableReason(err error, files map[string][]byte) string {
	var unreadable *maven.Unreadable
	if errors.As(err, &unreadable) && unreadable.Path != "" {
		if _, ok := files[unreadable.Path]; ok {
			return fmt.Sprintf("`%s` could not be read: %v.", unreadable.Path, unreadable.Err)
		}
	}
	return fmt.Sprintf("Maven Central could not be read: %v.", err)
}
