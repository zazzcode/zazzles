// Package yarnlock reads yarn.lock in the v1 (classic) and the Berry format.
//
// It is the one reader of both formats, shared by the Dependency Audit and the Agent's intake.
// Recognition is strict: anything that is not a well-formed lockfile of either format is an
// error, never an empty result. The reader keeps no URL: a resolved tarball or an archive URL only
// decides an entry's kind and source.
package yarnlock

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// Formats.
const (
	V1    = "v1"
	Berry = "berry"
)

// Entry kinds (D-5, Audit 23).
const (
	Registry  = "registry"
	Workspace = "workspace"
	Patch     = "patch"
	Local     = "local" // a file:, portal: or link: package in a directory of the project
	Git       = "git"
	URL       = "url" // an http(s) source that is no registry tarball
	Other     = "other"
)

// Sources of a registry entry, from the entry alone.
const (
	Public  = "public"
	Private = "private"
	Unknown = "unknown"
)

// Berry metadata versions this reader accepts, and those a fixture written by real Yarn tests.
const (
	minBerryVersion = 4
	maxBerryVersion = 10
	// binsVersion is the metadata version of Yarn 4.0. From there on a missing bin block means
	// that the package has no command; an older lockfile is not used for this.
	binsVersion = 8
)

var testedBerryVersions = []int{6, 8, 10}

// Lock is one parsed yarn.lock.
type Lock struct {
	Format  string   // V1 or Berry
	Version int      // 1, or Berry's __metadata.version
	Entries []Entry  // sorted by first descriptor
	Limits  []string // an untested metadata version, entries with no resolved URL

	descriptors map[string]int
	// bound indexes a Berry descriptor that Yarn bound to its parent with "::locator=" by the
	// range as the parent declares it, with the parent's locator, unescaped.
	bound map[string][]boundKey
}

// boundKey is one key Yarn bound to a parent: the parent's locator and the entry it names.
type boundKey struct {
	locator string
	entry   int
}

// Entry is one lockfile entry: every descriptor that resolves to it and what it resolves to.
type Entry struct {
	Descriptors   []string // every specifier of the entry, as written, sorted
	Name, Version string   // the real package name and its locked version
	Kind          string   // Registry, Workspace, Patch, Local, Git, URL or Other
	Member        string   // directory, for a workspace entry
	Protocol      string   // file, portal or link, for a local entry
	// Path is a local entry's directory: in Berry joined to its declarer's directory, in v1 as
	// written, since Yarn 1 writes it relative to the lockfile's folder. Clean and inside the
	// project.
	Path         string
	Base         string // the locator a patch entry patches, for example "name@npm:1.0.0"
	BuiltinPatch bool   // a patch Yarn applies to every project
	Commit       string // the commit of a git entry, which OSV-Scanner reports it by
	// Resolution is a Berry entry's resolution as written: its locator, which Yarn names in
	// "::locator=" when it binds a dependency's relative range to this entry.
	Resolution string
	// Source is Public, Private or Unknown for a registry entry, from the entry alone. A Berry
	// npm: entry is Unknown unless an archive URL names another host (D-5, D-9).
	Source        string
	Dependencies  map[string]string // name to range
	Optional      map[string]string // optional dependencies, name to range
	Peers         map[string]string
	OptionalPeers []string
	Platforms     []string
	Architectures []string
	// Bins are the package's command names. BinsKnown says that they can be relied on, so an
	// empty list then means that the package has none.
	Bins      []string
	BinsKnown bool

	parent string // a Berry local entry's declarer, from the locator= of its resolution
}

// Read recognizes the format strictly and returns an error for anything else.
func Read(data []byte) (Lock, error) {
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	if bytes.ContainsRune(data, '\t') {
		return Lock{}, errors.New("tab character")
	}
	lines := strings.Split(string(data), "\n")
	for n, line := range lines {
		for _, marker := range []string{"<<<<<<<", "=======", ">>>>>>>", "|||||||"} {
			if strings.HasPrefix(line, marker) {
				return Lock{}, fmt.Errorf("line %d: merge-conflict marker", n+1)
			}
		}
	}
	var lock Lock
	var err error
	if v1Marker(lines) {
		lock, err = readV1(lines)
	} else {
		lock, err = readBerry(data)
	}
	if err != nil {
		return Lock{}, err
	}
	for _, e := range lock.Entries {
		// A registry publishes semantic versions only; anything else is a misread, not a copy.
		if e.Kind == Registry && !validVersion(e.Version) {
			return Lock{}, fmt.Errorf("entry %q has version %q, which is not a semantic version", e.Descriptors[0], e.Version)
		}
	}
	if err := lock.index(); err != nil {
		return Lock{}, err
	}
	lock.locate()
	return lock, nil
}

// v1Marker reports whether the leading comment block holds "# yarn lockfile v1".
func v1Marker(lines []string) bool {
	for _, line := range lines {
		switch {
		case line == "# yarn lockfile v1":
			return true
		case line == "" || strings.HasPrefix(line, "#"):
			continue
		default:
			return false
		}
	}
	return false
}

func (l *Lock) index() error {
	slices.SortFunc(l.Entries, func(a, b Entry) int { return strings.Compare(a.Descriptors[0], b.Descriptors[0]) })
	l.descriptors, l.bound = map[string]int{}, map[string][]boundKey{}
	for i, e := range l.Entries {
		for _, d := range e.Descriptors {
			if _, dup := l.descriptors[d]; dup {
				return fmt.Errorf("duplicate descriptor %q", d)
			}
			l.descriptors[d] = i
			if bare, locator, ok := unbound(d); ok && l.Format == Berry {
				l.bound[bare] = append(l.bound[bare], boundKey{locator: locator, entry: i})
			}
		}
	}
	return nil
}

// unbound splits a descriptor into the range as the parent wrote it and the parent's locator,
// from the "::locator=<parent>" Yarn appends to a range that is relative to its parent (file:,
// link:, portal: and patch: with a path). Yarn escapes the locator as a query value.
func unbound(descriptor string) (bare, locator string, ok bool) {
	bare, params, ok := strings.Cut(descriptor, "::")
	escaped, found := strings.CutPrefix(params, "locator=")
	if !ok || !found || strings.Contains(params, "&") {
		return "", "", false
	}
	locator, err := url.PathUnescape(escaped)
	if err != nil {
		return "", "", false
	}
	return bare, locator, true
}

// boundEntry returns the entry of a bare range bound to the declarer's locator. When the
// declarer has no locator, the range resolves only if every parent that binds it binds it to one
// entry.
func (l Lock) boundEntry(from, bare string) (int, bool) {
	keys := l.bound[bare]
	if from != "" {
		for _, k := range keys {
			if k.locator == from {
				return k.entry, true
			}
		}
		return 0, false
	}
	if len(keys) == 0 {
		return 0, false
	}
	for _, k := range keys[1:] {
		if k.entry != keys[0].entry {
			return 0, false
		}
	}
	return keys[0].entry, true
}

// Entry returns the entry a descriptor names, as written in the lockfile.
func (l Lock) Entry(descriptor string) (int, bool) {
	i, ok := l.descriptors[descriptor]
	return i, ok
}

// SplitSpecifier splits at the first "@" after index 0. The name is before it and the selector
// is everything after it, further "@" included.
func SplitSpecifier(spec string) (name, selector string) {
	if len(spec) < 2 {
		return spec, ""
	}
	at := strings.IndexByte(spec[1:], '@')
	if at < 0 {
		return spec, ""
	}
	return spec[:at+1], spec[at+2:]
}

// npmName admits the legacy names with capitals that the registry still serves, such as
// JSONStream: a lockfile that locks one must not lose it.
var npmName = regexp.MustCompile(`^(?:@[A-Za-z0-9][A-Za-z0-9._~-]*/)?[A-Za-z0-9][A-Za-z0-9._~-]*$`)

// ValidName reports whether a name is a registry package name, legacy names included.
func ValidName(name string) bool { return len(name) <= 214 && npmName.MatchString(name) }

// tarball classifies a URL as a registry tarball, "/<name>/-/<unscoped name>-<version>.tgz"
// on any host. public is true only for https on one of the two public hosts, with no user, no
// query and no path prefix; Yarn's "#<hash>" fragment is allowed.
func tarball(raw, version string) (name string, registry, public bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Host == "" || u.Opaque != "" {
		return "", false, false
	}
	before, file, ok := strings.Cut(u.Path, "/-/")
	if !ok || strings.Contains(file, "/") {
		return "", false, false
	}
	parts := strings.Split(before, "/")
	name = parts[len(parts)-1]
	if len(parts) >= 2 && strings.HasPrefix(parts[len(parts)-2], "@") {
		name = parts[len(parts)-2] + "/" + name
	}
	unscoped := name[strings.LastIndex(name, "/")+1:]
	if !ValidName(name) || file != unscoped+"-"+version+".tgz" {
		return "", false, false
	}
	public = u.Scheme == "https" && (u.Host == "registry.npmjs.org" || u.Host == "registry.yarnpkg.com") &&
		u.User == nil && u.RawQuery == "" && !u.ForceQuery && before == "/"+name
	return name, true, public
}

// registryRange reports whether a v1 range can only name a registry package: an npm: alias or
// a range or tag with no protocol and no path.
func registryRange(r string) bool {
	if rest, ok := strings.CutPrefix(r, "npm:"); ok {
		r = rest
		if name, selector := SplitSpecifier(rest); strings.HasPrefix(rest, "@") || selector != "" {
			if !ValidName(name) {
				return false
			}
			r = selector
		}
	}
	return !strings.ContainsAny(r, ":/\\") && !strings.HasPrefix(r, ".")
}

// aliasName returns the real package name of an "npm:<name>@<range>" selector.
func aliasName(selector string) (string, bool) {
	rest, ok := strings.CutPrefix(selector, "npm:")
	if !ok {
		return "", false
	}
	name, rng := SplitSpecifier(rest)
	if rng == "" || !ValidName(name) {
		return "", false
	}
	return name, true
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func untested(version int) bool { return !slices.Contains(testedBerryVersions, version) }

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// ValidCommit reports whether a reference is a full 40-hex git commit.
func ValidCommit(s string) bool { return commitPattern.MatchString(s) }

// versionPattern is a semantic version, the form a registry publishes. It is the grammar of the
// Audit's own version check, kept here because this package cannot import it.
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(?:-(?:0|[1-9][0-9]*|[0-9]*[a-zA-Z-][a-zA-Z0-9-]*)(?:\.(?:0|[1-9][0-9]*|[0-9]*[a-zA-Z-][a-zA-Z0-9-]*))*)?(?:\+[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)?$`)

// validVersion reports whether a registry copy's locked version is a semantic version.
func validVersion(s string) bool { return versionPattern.MatchString(s) }

// commit returns the 40-hex commit a git reference names after "#" or "#commit=", or "".
func commit(reference string) string {
	_, fragment, ok := strings.Cut(reference, "#")
	if !ok {
		return ""
	}
	for part := range strings.SplitSeq(fragment, "&") {
		part = strings.TrimPrefix(part, "commit=")
		if ValidCommit(part) {
			return part
		}
	}
	return ""
}
