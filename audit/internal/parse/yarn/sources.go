package yarn

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/zazzcode/zazzles/internal/yarnlock"
)

// Local, git and URL packages (Audit 23). They come from yarn.lock alone: no directory is opened
// and no source is fetched.

// placeholderVersion is the version Berry writes for a package whose manifest it did not read
// for a version.
const placeholderVersion = "0.0.0-use.local"

// Source is a git or URL package: listed in the SBOM, not audited as a registry release.
type Source struct {
	Name, Version, Scope string
	Origin               string // yarnlock.Git or yarnlock.URL
	// Commit is a git source's commit when the lockfile names one. A URL tarball's 40-hex
	// fragment, which may be its SHA-1, is kept too, only to match a git row by it.
	Commit string
	// ID tells two entries of one name and version apart: a digest of the entry's first lockfile
	// key, which holds its URL, so the URL is not kept.
	ID string
}

// addLocals adds a node for each followed local package, located name@protocol:path so it is
// never taken for a registry copy, and one for each git or URL package, which the scope walk
// reaches but the copy graph names as a gap. Every other entry without a node is counted as not
// read.
func (g *graph) addLocals(nodeOf []string) {
	for i, e := range g.lock.Entries {
		switch e.Kind {
		case yarnlock.Local:
			key := e.Name + "@" + e.Protocol + ":" + e.Path
			if g.nodes[key] == nil {
				version := e.Version
				if e.Protocol == "link" || version == placeholderVersion {
					version = ""
				}
				g.nodes[key] = &node{key: key, name: e.Name, version: version, local: true, link: e.Protocol == "link"}
				g.locals = append(g.locals, key)
			}
			nodeOf[i] = key
		case yarnlock.Git, yarnlock.URL:
			// "#" never occurs in a version, so the key is no copy's name@version.
			key := fmt.Sprintf("%s@%s#%d", e.Name, e.Kind, i)
			sum := sha256.Sum256([]byte(e.Descriptors[0]))
			g.nodes[key] = &node{key: key, name: e.Name, version: e.Version, source: true, origin: e.Kind, commit: e.Commit,
				id: hex.EncodeToString(sum[:8])}
			g.sources = append(g.sources, key)
			nodeOf[i] = key
		case yarnlock.Other, yarnlock.Patch:
			if nodeOf[i] == "" {
				g.unlisted++
			}
		}
	}
}

// Sources lists each git and URL package of the requested scope, with the scope of the members
// and packages that declare it.
func Sources(lockData, declData []byte, scope string) ([]Source, error) {
	g, err := read(lockData, declData)
	if err != nil {
		return nil, err
	}
	scopes, _ := g.scopes()
	out := []Source{}
	for _, key := range g.sources {
		n := g.nodes[key]
		if scope != "all" && scopes[key] != scope {
			continue
		}
		out = append(out, Source{Name: n.name, Version: n.version, Scope: scopes[key], Origin: n.origin, Commit: n.commit, ID: n.id})
	}
	return out, nil
}
