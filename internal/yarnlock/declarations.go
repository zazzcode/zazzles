package yarnlock

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// DigestPrefix marks a range saved as the SHA-256 of "name@range" (D-8).
const DigestPrefix = "sha256:"

// Gap reasons of an edge that resolves to no entry (D-5).
const (
	MissingSnapshot     = "missing_snapshot"
	OverridesIncomplete = "overrides_incompletely_captured"
)

// Declarations is the canonical content of yarn-declarations.json: what scope, paths and edge
// lookups need from the manifests and the settings, with no raw text that can hold a secret.
type Declarations struct {
	Members                []Member          `json:"members"`
	Resolutions            map[string]string `json:"resolutions,omitempty"`
	ResolutionsIncomplete  bool              `json:"resolutions_incomplete,omitempty"`
	DefaultProtocolChanged bool              `json:"default_protocol_changed,omitempty"`
	RegistryPublic         bool              `json:"registry_public"`
}

// Member is one workspace member's package.json: its directory, package name and the four
// dependency maps. Every name is a package name (ValidName); a range is either as written or a
// DigestPrefix digest.
type Member struct {
	Dir          string            `json:"dir"`
	Name         string            `json:"name,omitempty"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
	Optional     map[string]string `json:"optional_dependencies,omitempty"`
	Development  map[string]string `json:"dev_dependencies,omitempty"`
	Peers        map[string]string `json:"peer_dependencies,omitempty"`
	// Unnamed counts the dependency keys ReadMember left out because they are no package name;
	// such a key may be a URL or a path. It is not saved.
	Unnamed int `json:"-"`
}

// RangeDigest is how a range that may hold a URL, a path or a git reference is saved.
func RangeDigest(name, rng string) string {
	sum := sha256.Sum256([]byte(name + "@" + rng))
	return DigestPrefix + hex.EncodeToString(sum[:])
}

// ReadMember reads one member's package.json. keep decides which ranges are saved as written;
// every other range is saved as its digest. A dependency key that is no package name is left
// out and counted in Unnamed; a member name that is no package name is left out.
func ReadMember(dir string, manifest []byte, keep func(string) bool) (Member, error) {
	var raw struct {
		Name         *string        `json:"name"`
		Dependencies map[string]any `json:"dependencies"`
		Optional     map[string]any `json:"optionalDependencies"`
		Development  map[string]any `json:"devDependencies"`
		Peers        map[string]any `json:"peerDependencies"`
	}
	if err := json.Unmarshal(manifest, &raw); err != nil {
		return Member{}, errors.New("package.json is not a JSON object")
	}
	m := Member{Dir: dir}
	if raw.Name != nil && ValidName(*raw.Name) {
		m.Name = *raw.Name
	}
	var err error
	ranges := func(field string, in map[string]any) map[string]string {
		if len(in) == 0 || err != nil {
			return nil
		}
		out := map[string]string{}
		for name, value := range in {
			rng, ok := value.(string)
			if !ok || name == "" {
				err = fmt.Errorf("package.json %s has a value that is not a string", field)
				return nil
			}
			switch {
			case !ValidName(name):
				m.Unnamed++
			case keep(rng):
				out[name] = rng
			default:
				out[name] = RangeDigest(name, rng)
			}
		}
		if len(out) == 0 {
			return nil
		}
		return out
	}
	m.Dependencies = ranges("dependencies", raw.Dependencies)
	m.Optional = ranges("optionalDependencies", raw.Optional)
	m.Development = ranges("devDependencies", raw.Development)
	m.Peers = ranges("peerDependencies", raw.Peers)
	if err == nil {
		err = m.valid()
	}
	return m, err
}

func (m Member) valid() error {
	if m.Dir != "." && (m.Dir == "" || path.IsAbs(m.Dir) || path.Clean(m.Dir) != m.Dir || m.Dir == ".." ||
		strings.HasPrefix(m.Dir, "../") || strings.ContainsAny(m.Dir, "\\:\x00")) {
		return fmt.Errorf("invalid member directory %q", m.Dir)
	}
	if m.Name != "" && !ValidName(m.Name) {
		return fmt.Errorf("member %q: name is not a package name", m.Dir)
	}
	for _, deps := range []map[string]string{m.Dependencies, m.Optional, m.Development, m.Peers} {
		for name, rng := range deps {
			if !ValidName(name) {
				return fmt.Errorf("member %q: a dependency key is not a package name", m.Dir)
			}
			if strings.Contains(rng, "://") || strings.HasPrefix(rng, "/") {
				return fmt.Errorf("member %q: range of %q must be saved as a digest", m.Dir, name)
			}
		}
	}
	return nil
}

// Encode returns the canonical bytes: members sorted by directory, maps sorted by key.
func (d Declarations) Encode() ([]byte, error) {
	if len(d.Members) == 0 {
		return nil, errors.New("declarations have no member")
	}
	d.Members = slices.Clone(d.Members)
	slices.SortFunc(d.Members, func(a, b Member) int { return strings.Compare(a.Dir, b.Dir) })
	for i, m := range d.Members {
		if err := m.valid(); err != nil {
			return nil, err
		}
		if i > 0 && d.Members[i-1].Dir == m.Dir {
			return nil, fmt.Errorf("duplicate member %q", m.Dir)
		}
	}
	for name, rng := range d.Resolutions {
		if !ValidName(name) || strings.Contains(rng, "://") || strings.HasPrefix(rng, "/") {
			return nil, errors.New("invalid resolution")
		}
	}
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// ReadDeclarations reads saved declarations and accepts only their canonical bytes.
func ReadDeclarations(data []byte) (Declarations, error) {
	var d Declarations
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&d); err != nil {
		return Declarations{}, errors.New("invalid yarn declarations")
	}
	canonical, err := d.Encode()
	if err != nil {
		return Declarations{}, err
	}
	if !bytes.Equal(canonical, data) {
		return Declarations{}, errors.New("yarn declarations are not canonical")
	}
	return d, nil
}

// ReadResolutions reads a manifest's resolutions, for Audit's capture and the Agent's selector
// check alike. A bare package name or **/name with a plain version or range, npm: allowed, is
// understood and returned without the protocol; any other key or value marks the resolutions
// incomplete (D-8). keep decides, as ReadMember's does, which values may be kept as written; nil
// keeps every value the other rules admit. present reports that the manifest has the field.
func ReadResolutions(manifest []byte, keep func(string) bool) (resolutions map[string]string, incomplete, present bool) {
	var raw struct {
		Resolutions map[string]json.RawMessage `json:"resolutions"`
	}
	if json.Unmarshal(manifest, &raw) != nil || raw.Resolutions == nil {
		return nil, false, false
	}
	understood := map[string]string{}
	for _, key := range slices.Sorted(maps.Keys(raw.Resolutions)) {
		var value string
		_ = json.Unmarshal(raw.Resolutions[key], &value)
		name := strings.TrimPrefix(key, "**/")
		plain, _ := strings.CutPrefix(value, "npm:")
		if value == "" || !ValidName(name) || keep != nil && !keep(value) || strings.ContainsAny(plain, "@:/") ||
			understood[name] != "" && understood[name] != plain {
			incomplete = true
			continue
		}
		understood[name] = plain
	}
	if len(understood) == 0 {
		understood = nil
	}
	return understood, incomplete, true
}

// DefaultProtocol reads Yarn's defaultProtocol from one .yarnrc.yml: set reports that the file
// names it, changed that its value is other than npm:. A file that is no YAML mapping is an
// error, and the caller treats the setting as unknown.
func DefaultProtocol(settings []byte) (changed, set bool, err error) {
	var values map[string]any
	if err := yaml.Unmarshal(settings, &values); err != nil {
		return false, false, errors.New(".yarnrc.yml is not a YAML mapping")
	}
	value, set := values["defaultProtocol"]
	return set && value != "npm:", set, nil
}

// Target is what a dependency resolves to: a lockfile entry, or in v1 a workspace member that
// has no entry of its own.
type Target struct {
	Entry  int    // index into Lock.Entries, or -1 for a member
	Member string // the member's directory when Entry is -1
}

// Locator is the member's locator as Yarn writes it, "<name>@workspace:<dir>", or "" when its
// package name was not kept.
func (m Member) Locator() string {
	if m.Name == "" {
		return ""
	}
	return m.Name + "@workspace:" + m.Dir
}

// Resolve returns the entry a dependency (name, range) resolves to, or the reason it is a gap.
// from is the declarer's locator: an entry's Resolution, or in Berry a member's Locator, "" when
// it is not known. Lookups, in order: the lockfile key name@range (a digest range matches the
// digest of a key), or in Berry the key Yarn bound with "::locator=" to the declarer, matched by
// the range as the declarer wrote it (with no declarer, only a range every parent binds to one
// entry); in Berry, name@npm:range when the range has no protocol and defaultProtocol is
// unchanged; an understood resolutions entry, as the key of its value; in v1, the member whose
// package name it is, unless the range is file: or link:, which Yarn 1 resolves by its path
// alone (package-request.js tries the exotic resolvers first). Otherwise the edge is a gap. In
// v1 a relative file: or link: range is looked up as Yarn 1 rewrites it from the lockfile's
// folder, which is where an entry's ranges already are; a member's declarations go through
// ResolveMember.
func (l Lock) Resolve(from, name, rng string, d Declarations) (Target, string) {
	return l.resolve(from, ".", name, rng, d)
}

// ResolveMember resolves a member's declaration as Resolve does, with the member's locator as
// from and, in v1, a file: or link: range rewritten from the member's directory (v1PathKey). The
// directory is the member's own, so a member whose package name was not kept, and that has no
// locator, still forms the key from its directory.
func (l Lock) ResolveMember(m Member, name, rng string, d Declarations) (Target, string) {
	return l.resolve(m.Locator(), m.Dir, name, rng, d)
}

// resolve is Resolve with dir, the directory v1 rewrites a declarer's file: and link: ranges from.
func (l Lock) resolve(from, dir, name, rng string, d Declarations) (Target, string) {
	if strings.HasPrefix(rng, DigestPrefix) {
		if i, ok := l.byDigest(from, dir, name, rng); ok {
			return Target{Entry: i}, ""
		}
	} else if i, ok := l.lookup(from, dir, name, rng, d); ok {
		return Target{Entry: i}, ""
	}
	if value, ok := d.Resolutions[name]; ok {
		if i, ok := l.lookup(from, dir, name, value, d); ok {
			return Target{Entry: i}, ""
		}
	}
	if l.Format == V1 && !strings.HasPrefix(rng, "file:") && !strings.HasPrefix(rng, "link:") {
		for _, m := range d.Members {
			if m.Name == name {
				return Target{Entry: -1, Member: m.Dir}, ""
			}
		}
	}
	if d.ResolutionsIncomplete {
		return Target{Entry: -1}, OverridesIncomplete
	}
	return Target{Entry: -1}, MissingSnapshot
}

// ResolveDependency resolves a dependency that a lockfile entry records, as Resolve does with the
// entry's resolution as from. In v1, a file: or link: range that resolves to nothing resolves to
// the one entry of that name whose keys all name a local path: Yarn 1 records a local package's
// own local dependencies relative to its cache copy of the package, while it formed their keys
// from the package's directory (Audit 23 D-6). With none or several such entries it stays a gap.
func (l Lock) ResolveDependency(from, name, rng string, d Declarations) (Target, string) {
	target, gap := l.Resolve(from, name, rng, d)
	if _, _, rewritten := v1Rewritten(rng); gap != "" && rewritten && l.Format == V1 {
		if i, ok := l.localNamed(name); ok {
			return Target{Entry: i}, ""
		}
	}
	return target, gap
}

// byDigest finds the key, or the key bound to the declarer as it declares it, whose range has
// the digest. In v1 a file: or link: key matches the ranges a manifest at dir may declare for it.
func (l Lock) byDigest(from, dir, name, digest string) (int, bool) {
	matches := func(descriptor string) bool {
		n, _ := SplitSpecifier(descriptor)
		if n != name {
			return false
		}
		key := descriptor[len(name)+1:]
		if _, _, rewritten := v1Rewritten(key); rewritten && l.Format == V1 {
			return slices.ContainsFunc(v1PathRanges(dir, key), func(r string) bool { return RangeDigest(name, r) == digest })
		}
		return RangeDigest(name, key) == digest
	}
	for descriptor, i := range l.descriptors {
		if matches(descriptor) {
			return i, true
		}
	}
	for bare := range l.bound {
		if matches(bare) {
			return l.boundEntry(from, bare)
		}
	}
	return 0, false
}

func (l Lock) lookup(from, dir, name, rng string, d Declarations) (int, bool) {
	if _, _, rewritten := v1Rewritten(rng); rewritten && l.Format == V1 {
		key, ok := v1PathKey(dir, rng)
		i, found := l.descriptors[name+"@"+key]
		return i, ok && found
	}
	if i, ok := l.descriptors[name+"@"+rng]; ok {
		return i, true
	}
	if i, ok := l.boundEntry(from, name+"@"+rng); ok {
		return i, true
	}
	if l.Format == Berry && !d.DefaultProtocolChanged && !strings.Contains(rng, ":") {
		i, ok := l.descriptors[name+"@npm:"+rng]
		return i, ok
	}
	return 0, false
}
