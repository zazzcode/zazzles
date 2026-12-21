package evidence

import (
	"path"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
)

// declared holds what a saved lockfile records as declared, which the copy graph drops when
// a spec is not a range: each declaring location's specs by name, npm link locations and pnpm's
// own overrides.
type declared struct {
	specs     map[string]map[string]string
	links     map[string]bool
	overrides []string
}

// readDeclared reads the declared specs of a saved npm or pnpm lockfile; an unreadable lock
// declares nothing, and so does a yarn.lock, whose copy graph keeps each declared range.
func readDeclared(ecosystem string, data []byte) declared {
	d := declared{specs: map[string]map[string]string{}, links: map[string]bool{}}
	if ecosystem == model.EcosystemYarn {
		return d
	}
	if ecosystem == "pnpm" {
		lock, err := pnpm.LockDeclarations(data)
		if err != nil {
			return d
		}
		d.specs = lock.Importers
		for _, selector := range lock.Overrides {
			d.overrides = append(d.overrides, overriddenName(selector))
		}
		return d
	}
	locations, err := npm.LockDeclarations(data)
	if err != nil {
		return d
	}
	for location, entry := range locations {
		d.links[location] = entry.Link
		d.specs[location] = entry.Specs
	}
	return d
}

// overriddenName is the package a pnpm override selector pins: the last name of a parent
// chain, without its version range.
func overriddenName(selector string) string {
	if i := strings.LastIndexByte(selector, '>'); i >= 0 {
		selector = selector[i+1:]
	}
	if at := strings.LastIndexByte(selector, '@'); at > 0 {
		selector = selector[:at]
	}
	return selector
}

// declarer is the lock key that records an edge's declarations: the member of a manifest
// root, the importer a pnpm workspace link reaches, or the declaring location.
func declarer(ecosystem string, edge facts.Edge) string {
	switch {
	case edge.From == "" && ecosystem == "pnpm":
		return path.Dir(edge.Manifest)
	case edge.From == "":
		return npmMember(edge.Manifest)
	}
	return strings.TrimPrefix(edge.From, pnpm.ImporterPrefix)
}

// spec is the spec the lock records for an edge, else the copy graph's range.
func (d declared) spec(ecosystem string, edge facts.Edge) (string, bool) {
	if spec, ok := d.specs[declarer(ecosystem, edge)][edge.Name]; ok {
		return spec, true
	}
	return edge.Range, edge.Range != ""
}

// linked reports whether an npm manifest declaration resolves to a link, such as a workspace
// member, which the copy graph does not keep as a node.
func (d declared) linked(edge facts.Edge) bool {
	member := npmMember(edge.Manifest)
	return edge.From == "" && (d.links[path.Join(member, "node_modules", edge.Name)] || d.links["node_modules/"+edge.Name])
}

// npmMember is the npm lock key of a manifest's member: "" for the root.
func npmMember(manifest string) string {
	if dir := path.Dir(manifest); dir != "." {
		return dir
	}
	return ""
}
