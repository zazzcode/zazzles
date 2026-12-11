package npm

import (
	"encoding/json"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/usage"
)

type lockfile struct {
	Version  int                      `json:"lockfileVersion"`
	Packages map[string]*packageEntry `json:"packages"`
}

type packageEntry struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Dev          bool              `json:"dev"`
	Extraneous   bool              `json:"extraneous"`
	InBundle     bool              `json:"inBundle"`
	Link         bool              `json:"link"`
	OS           json.RawMessage   `json:"os"`
	CPU          json.RawMessage   `json:"cpu"`
	Resolved     string            `json:"resolved"`
	Dependencies map[string]string `json:"dependencies"`
	Development  map[string]string `json:"devDependencies"`
	Optional     map[string]string `json:"optionalDependencies"`
	Peer         map[string]string `json:"peerDependencies"`
	PeerMeta     map[string]struct {
		Optional bool `json:"optional"`
	} `json:"peerDependenciesMeta"`
	// Bin and HasInstallScript feed the usage scan's bin names and install-script guard.
	Bin              json.RawMessage `json:"bin"`
	HasInstallScript bool            `json:"hasInstallScript"`
}

// UsageFacts reads, for each dependency the members' manifests declare, its installed copy's
// bin names and install script, and whether another installed package declares it as a peer.
// A declared name without an installed entry has unknown bins.
func UsageFacts(data []byte, members []string) (usage.LockFacts, error) {
	lock, err := readLockfile(data)
	if err != nil || lock.Packages == nil {
		return usage.LockFacts{}, errors.New("npm lockfile has no package entries")
	}
	peers := map[string]bool{}
	for location, entry := range lock.Packages {
		if entry != nil && !entry.Link && strings.Contains(location, "node_modules/") {
			for name := range entry.Peer {
				peers[name] = true
			}
		}
	}
	facts := usage.LockFacts{Dependencies: map[string]usage.Dependency{}}
	for _, member := range members {
		root := member
		if root == "." {
			root = ""
		}
		entry := lock.Packages[root]
		if entry == nil {
			continue
		}
		for _, name := range dependencyNames(entry, true) {
			d := usage.Dependency{Name: name, HasBin: true, Peer: peers[name], Members: []string{member}}
			if location := resolve(lock, root, name); location != "" && lock.Packages[location] != nil {
				installed := lock.Packages[location]
				d.Bins, d.BinsKnown = usage.BinNames(name, installed.Bin)
				d.HasBin, d.InstallScript = len(d.Bins) > 0 || !d.BinsKnown, installed.HasInstallScript
			}
			facts.Add(d)
		}
	}
	return facts, nil
}

func readLockfile(data []byte) (lockfile, error) {
	var lock lockfile
	if json.Unmarshal(data, &lock) != nil || lock.Version < 1 || lock.Version > 3 ||
		lock.Version > 1 && (lock.Packages == nil || lock.Packages[""] == nil) {
		return lock, errors.New("unrecognized npm lockfile")
	}
	if lock.Version == 1 {
		lock.Packages = nil
	}
	return lock, nil
}

type route struct {
	workspace string
	locations []string
	names     []string
}

func findPaths(lock lockfile, members []string, affected map[string]bool, production bool) (map[string][]route, int, int) {
	paths := make(map[string][]route)
	// missing holds each unresolved edge once, however many walks reach it. An empty name marks a
	// member whose own lockfile entry is absent.
	type edgeKey struct{ from, name string }
	missing := map[edgeKey]bool{}
	// Older bundles counted every traversal, including absent optional peers.
	legacyVisits := 0
	noteMissing := func(entry *packageEntry, from, name string) {
		legacyVisits++
		if !entry.optionalPeerOnly(name) {
			missing[edgeKey{from, name}] = true
		}
	}
	for _, member := range members {
		root := member
		if root == "." {
			root = ""
		}
		entry := lock.Packages[root]
		if entry == nil {
			noteMissing(nil, root, "")
			continue
		}
		for _, name := range dependencyNames(entry, !production) {
			loc := resolve(lock, root, name)
			if loc == "" {
				noteMissing(entry, root, name)
				continue
			}
			if production && lock.Packages[loc].Dev {
				continue
			}
			queue := []route{{member, []string{loc}, []string{name}}}
			seen := map[string]bool{root: true, loc: true}
			for i := 0; i < len(queue); i++ {
				current := queue[i]
				last := current.locations[len(current.locations)-1]
				if affected[last] {
					paths[last] = append(paths[last], current)
				}
				for _, dep := range dependencyNames(lock.Packages[last], false) {
					next := resolve(lock, last, dep)
					if next == "" {
						noteMissing(lock.Packages[last], last, dep)
						continue
					}
					if production && lock.Packages[next].Dev {
						continue
					}
					if !seen[next] {
						seen[next] = true
						queue = append(queue, route{member, append(slices.Clone(current.locations), next),
							append(slices.Clone(current.names), dep)})
					}
				}
			}
		}
	}
	return paths, len(missing), legacyVisits
}

// optionalPeerOnly reports whether name is a peer the entry marks optional in
// peerDependenciesMeta and declares in no other section. npm installs such a peer only when
// something else requires it, so its absence is not a missing edge.
func (e *packageEntry) optionalPeerOnly(name string) bool {
	if e == nil || !e.PeerMeta[name].Optional {
		return false
	}
	_, dep := e.Dependencies[name]
	_, opt := e.Optional[name]
	_, dev := e.Development[name]
	return !dep && !opt && !dev
}

func dependencyNames(entry *packageEntry, includeDev bool) []string {
	names := make(map[string]string)
	maps.Copy(names, entry.Dependencies)
	maps.Copy(names, entry.Optional)
	maps.Copy(names, entry.Peer)
	if includeDev {
		maps.Copy(names, entry.Development)
	}
	return slices.Sorted(maps.Keys(names))
}

func installation(location string) (parent, name string, ok bool) {
	const separator = "/node_modules/"
	if index := strings.LastIndex(location, separator); index >= 0 {
		return location[:index], location[index+len(separator):], true
	}
	name, ok = strings.CutPrefix(location, "node_modules/")
	return "", name, ok
}

func resolve(lock lockfile, from, name string) string {
	if name == "" || strings.HasPrefix(name, ".") || path.IsAbs(name) || path.Clean(name) != name {
		return ""
	}
	for {
		location := path.Join(from, "node_modules", name)
		if path.Base(from) != "node_modules" {
			if entry := lock.Packages[location]; entry != nil {
				if !entry.Link {
					return location
				}
				if linked := lock.Packages[entry.Resolved]; linked != nil && !linked.Link &&
					!path.IsAbs(entry.Resolved) && path.Clean(entry.Resolved) == entry.Resolved &&
					entry.Resolved != ".." && !strings.HasPrefix(entry.Resolved, "../") {
					return entry.Resolved
				}
				return ""
			}
		}
		if from == "" || from == "." {
			return ""
		}
		from = path.Dir(from)
	}
}

func (r route) display() model.Path {
	chain := make([]string, len(r.names))
	for i, name := range r.names {
		chain[i] = model.CleanText(name)
	}
	return model.Path{Workspace: r.workspace, Chain: chain}
}

func parentVersion(lock lockfile, routes []route, parent string) string {
	if len(routes) == 0 {
		return ""
	}
	version := ""
	for _, r := range routes {
		candidate := ""
		for i, name := range r.names {
			if name != parent {
				continue
			}
			entry := lock.Packages[r.locations[i]]
			if entry == nil || entry.Version == "" || candidate != "" && candidate != entry.Version {
				return ""
			}
			candidate = entry.Version
		}
		if candidate == "" || version != "" && candidate != version {
			return ""
		}
		version = candidate
	}
	return version
}
