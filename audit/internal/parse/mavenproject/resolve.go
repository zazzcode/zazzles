package mavenproject

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
)

// The limits of a project, beside those of a resolution.
const (
	LimitProvided       = "provided"         // packages that the build expects the server to supply
	LimitModulesNotRead = "modules_not_read" // modules without a file that only a profile lists
)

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
	for _, module := range p.NotRead {
		limits.add(LimitModulesNotRead, module)
	}
	read, passed := map[string]bool{}, map[string]maven.Passed{}
	var stopped []*maven.Unresolvable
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
		for _, place := range graph.Passed {
			if _, ok := passed[place.Path]; !ok {
				passed[place.Path] = place
			}
		}
		limits.addMember(module, found)
	}
	if stopped != nil {
		return inventory.Inventory{}, Outcome{Unresolvable, unresolvableReason(stopped)}
	}
	result.Limits = limits.sorted()
	result.Files = otherFiles(read, p.Members, files)
	result.Passed = passedPlaces(passed, p.Members, result.Files)
	if reason := Gaps(result); reason != "" {
		return result, Outcome{Incomplete, reason}
	}
	return result, Outcome{}
}

// Releases reads the releases of packages, sorted by name, for the inventory. A package that the
// registry does not hold has none. An error words a list that could not be read.
func Releases(ctx context.Context, registry maven.Registry, names []string) ([]inventory.Releases, error) {
	var lists []inventory.Releases
	for _, name := range names {
		versions, err := maven.Releases(ctx, registry, name)
		if err != nil {
			return nil, errors.New(unreadableReason(err, nil))
		}
		lists = append(lists, inventory.Releases{Name: name, Versions: releaseTexts(versions)})
	}
	return lists, nil
}

// releaseTexts keeps what an inventory can hold, so that one odd list does not fail a project: the
// texts that are versions and, of a longer list than it can hold, the end, where the newest are.
func releaseTexts(versions []string) []string {
	kept := []string{}
	for _, v := range versions {
		if model.MavenIsVersion(v) && !strings.ContainsFunc(v, unicode.IsSpace) {
			kept = append(kept, v)
		}
	}
	return kept[max(0, len(kept)-inventory.MaxReleases):]
}

// otherFiles returns the files that the resolutions read and that are no member's own file, with
// their digests: a parent that a module reaches by a path decides versions as a manifest does, and
// no module names it.
func otherFiles(read map[string]bool, members []Member, files map[string][]byte) []inventory.File {
	for _, m := range members {
		delete(read, m.File)
	}
	var others []inventory.File
	for _, file := range slices.Sorted(maps.Keys(read)) {
		digest := sha256.Sum256(files[file])
		others = append(others, inventory.File{Path: file, SHA256: hex.EncodeToString(digest[:])})
	}
	return others
}

// passedPlaces returns the places where a parent was looked for and not taken, each as the file that a
// commit can hold: a place without a file can mean the path itself or the pom.xml of a directory. A
// file that is a member's own, or that another file used, is named there already. A
// backslash is a slash for Maven. A path that no inventory can hold, such as one with a colon, is
// left out.
func passedPlaces(places map[string]maven.Passed, members []Member, used []inventory.File) []inventory.Passed {
	named := map[string]bool{}
	for _, m := range members {
		named[m.File] = true
	}
	for _, f := range used {
		named[f.Path] = true
	}
	var passed []inventory.Passed
	for _, at := range slices.Sorted(maps.Keys(places)) {
		place, mean := places[at], []string{at}
		if place.SHA256 == "" {
			mean[0] = path.Clean(strings.ReplaceAll(at, `\`, "/"))
			if path.Base(mean[0]) != pomFile {
				mean = candidates(mean[0])
			}
		}
		for _, file := range mean {
			if file == "." || named[file] || !model.SafeRelative(file) {
				continue
			}
			named[file] = true
			passed = append(passed, inventory.Passed{Path: file, SHA256: place.SHA256, Reason: model.CleanText(place.Reason)})
		}
	}
	slices.SortFunc(passed, func(a, b inventory.Passed) int { return strings.Compare(a.Path, b.Path) })
	return passed
}

// moduleOf maps a graph to a module. Only the scope test is development.
func moduleOf(m Member, file []byte, graph maven.Graph) inventory.Module {
	digest := sha256.Sum256(file)
	module := inventory.Module{Path: m.Path, Manifest: m.File, ManifestSHA256: hex.EncodeToString(digest[:]),
		Name: graph.Name, Version: graph.Version}
	for _, n := range graph.Nodes {
		module.Packages = append(module.Packages, inventory.Package{Name: n.Name, Version: n.Version, Scope: n.Scope,
			Dev: n.Scope == "test", Direct: n.Direct, Missing: model.CleanTextUnbounded(n.Missing)})
	}
	for _, e := range graph.Edges {
		if e.From == "" && e.To == "" {
			continue // The module names its own coordinates. That is no way to a package.
		}
		module.Edges = append(module.Edges, inventory.Edge(e))
	}
	return module
}

// subjects collects the limits of all members by kind, each subject once.
type subjects map[string]map[string]bool

// add removes paths of the machine, which a POM file can hold.
func (s subjects) add(kind, subject string) {
	subject = model.CleanTextUnbounded(subject)
	if s[kind] == nil {
		s[kind] = map[string]bool{}
	}
	s[kind][subject] = true
}

// repositorySubject keeps the address of a repository only when it is one of the web. Another can
// name a folder of the machine, so only its scheme stays.
func repositorySubject(subject string) string {
	file, address, _ := strings.Cut(subject, ": ")
	scheme, _, ok := strings.Cut(address, ":")
	switch scheme = strings.ToLower(scheme); {
	case ok && (scheme == "http" || scheme == "https"):
		return subject
	case ok && scheme == "file":
		return file + ": file: (a local address)"
	case ok && addressScheme.MatchString(scheme):
		return file + ": " + scheme + ": (not an address of the web)"
	}
	return file + ": an address without http"
}

var addressScheme = regexp.MustCompile(`^[a-z][a-z0-9+.-]*$`)

func (s subjects) addMember(module inventory.Module, limits []maven.Limit) {
	for _, l := range limits {
		for _, subject := range l.Subjects {
			if l.Kind == maven.LimitRepositoriesNotContacted {
				subject = repositorySubject(subject)
			}
			s.add(l.Kind, subject)
		}
	}
	for _, p := range module.Packages {
		if p.Scope == "provided" || p.Scope == "system" {
			s.add(LimitProvided, p.ID())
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

// Gaps says which dependencies of an inventory could not be read: the declarations that were left
// out, then the packages that the registry does not hold. It is "" when there is none.
func Gaps(i inventory.Inventory) string {
	var texts []string
	for _, l := range i.Limits {
		if l.Kind == maven.LimitDeclarationsNotRead {
			texts = append(texts, l.Subjects...)
		}
	}
	seen := map[string]bool{}
	for _, m := range i.Modules {
		for _, p := range m.Packages {
			// Two members with the same gap count once.
			if key := p.ID() + " " + p.Missing; p.Missing != "" && !seen[key] {
				seen[key] = true
				texts = append(texts, fmt.Sprintf("%s needs %s, and Maven Central does not hold %s", m.Manifest, p.ID(), p.Missing))
			}
		}
	}
	if len(texts) == 0 {
		return ""
	}
	return incompleteReason(texts)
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
