// Package cyclonedx reads the CycloneDX document that a project's own build wrote and turns it into
// an inventory. The document is data: nothing in it is followed.
package cyclonedx

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The bounds of a document. A short reference can stand for a long name, so the number of edges
// is bounded beside the size.
const (
	MaxSize     = 64 << 20
	maxPackages = 50_000
	maxEdges    = 500_000
)

// The kinds of the limits that a read inventory can have.
const (
	LimitSupplied      = "supplied"             // the SHA-256 of the document
	LimitScopeNotSplit = "scope_not_split"      // always: the document has no scope of a build tool
	LimitNotMaven      = "components_not_maven" // the name of each component that was left out
	LimitPathsUnknown  = inventory.PathsUnknown // no edge leaves the project
)

// scope is what every package gets, because the document does not tell development from production.
const scope = "compile"

// Problem is why a document gives no inventory.
type Problem string

const (
	TooLarge       Problem = "too large"
	NotJSON        Problem = "not JSON"
	NotCycloneDX   Problem = "not a CycloneDX document"
	UnknownVersion Problem = "an unknown CycloneDX version"
	NoMavenPackage Problem = "it names no Maven package"
)

// Refused is the error of Read.
type Refused struct {
	Problem Problem
	Detail  string // more about it, or empty
	Err     error  // the cause, for a document that cannot be parsed
}

func (e *Refused) Error() string {
	if e.Detail == "" {
		return string(e.Problem)
	}
	return string(e.Problem) + ": " + e.Detail
}

// Unwrap returns the cause.
func (e *Refused) Unwrap() error { return e.Err }

// Report says what the inventory does not show.
type Report struct {
	SHA256      string // of the document
	SpecVersion string
	Components  int       // of the document, without the project itself
	Merged      int       // components that are one package with an earlier one
	LeftOut     []LeftOut // in the order of the document
	Dropped     int       // edges to or from a component that was left out
	Unknown     int       // edges to or from a reference that no component has
	NoPath      int       // packages that no path from the project reaches
}

// LeftOut is a component that is no package of the inventory.
type LeftOut struct {
	Name   string
	Reason Reason
}

// Reason is why a component was left out.
type Reason string

const (
	NoPackageURL Reason = "it has no package URL"
	OtherType    Reason = "its package URL is not of the type maven"
	Unusable     Reason = "its Maven package URL does not name one version of a package"
)

type document struct {
	Format      string `json:"bomFormat"`
	SpecVersion string `json:"specVersion"`
	Metadata    struct {
		Component *component `json:"component"`
	} `json:"metadata"`
	Components   []component  `json:"components"`
	Dependencies []dependency `json:"dependencies"`
}

type component struct {
	Type       string      `json:"type"`
	Ref        string      `json:"bom-ref"`
	Group      string      `json:"group"`
	Name       string      `json:"name"`
	Version    string      `json:"version"`
	PURL       string      `json:"purl"`
	Components []component `json:"components"` // what this one holds, such as the parts of a shaded JAR
}

type dependency struct {
	Ref       string   `json:"ref"`
	DependsOn []string `json:"dependsOn"`
}

// Read turns a CycloneDX JSON document of version 1.4 to 1.7 into an inventory with one module.
// The error is a *Refused. The report holds what was found out before the error.
func Read(data []byte) (inventory.Inventory, Report, error) {
	var report Report
	if len(data) > MaxSize {
		return refuse(report, &Refused{Problem: TooLarge, Detail: fmt.Sprintf("it has more than %d MiB", MaxSize>>20)})
	}
	digest := sha256.Sum256(data)
	report.SHA256 = hex.EncodeToString(digest[:])
	d, refused := parse(data)
	if refused != nil {
		return refuse(report, refused)
	}
	report.SpecVersion = d.SpecVersion
	r := reader{report: report, packages: map[string]*inventory.Package{}, refs: map[string]string{}, leftOut: map[string]bool{}}
	module := inventory.Module{Path: ".", Packages: []inventory.Package{}, Edges: []inventory.Edge{}}
	root := d.Metadata.Component
	if root != nil {
		module.Name, module.Version = moduleName(*root), moduleVersion(*root)
		r.root = root.Ref
	}
	r.add(d.Components)
	if len(r.packages) == 0 {
		return refuse(r.report, &Refused{Problem: NoMavenPackage})
	}
	edges := r.edges(d.Dependencies)
	if len(r.packages) > maxPackages || len(edges) > maxEdges {
		return refuse(r.report, &Refused{Problem: TooLarge, Detail: fmt.Sprintf("it has more than %d packages or %d edges", maxPackages, maxEdges)})
	}
	paths := r.connect(edges)
	if paths {
		module.Edges = edges
	}
	for _, id := range slices.Sorted(maps.Keys(r.packages)) {
		module.Packages = append(module.Packages, *r.packages[id])
	}
	slices.SortFunc(module.Packages, func(a, b inventory.Package) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	return inventory.Inventory{Schema: inventory.Schema, Level: inventory.Built, Modules: []inventory.Module{module},
		Limits: r.limits(paths)}, r.report, nil
}

func refuse(report Report, err *Refused) (inventory.Inventory, Report, error) {
	return inventory.Inventory{}, report, err
}

// parse reads what the inventory needs. The format is asked first, so that another JSON document
// is named as one, also when it uses a field of CycloneDX for something else.
func parse(data []byte) (document, *Refused) {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var format struct {
		Format      jsontext.Value `json:"bomFormat"`
		SpecVersion jsontext.Value `json:"specVersion"`
	}
	if err := json.Unmarshal(data, &format); err != nil {
		return document{}, unparsed(err)
	}
	if text(format.Format) != "CycloneDX" {
		return document{}, &Refused{Problem: NotCycloneDX, Detail: "its bomFormat is not CycloneDX"}
	}
	switch version := text(format.SpecVersion); version {
	case "1.4", "1.5", "1.6", "1.7":
	default:
		return document{}, &Refused{Problem: UnknownVersion, Detail: fmt.Sprintf("%q is not 1.4, 1.5, 1.6 or 1.7", clean(version))}
	}
	var d document
	if err := json.Unmarshal(data, &d); err != nil {
		return document{}, unparsed(err)
	}
	return d, nil
}

func text(value jsontext.Value) string {
	var s string
	if value.Kind() != '"' || json.Unmarshal(value, &s) != nil {
		return ""
	}
	return s
}

func unparsed(err error) *Refused {
	var wrongType *json.SemanticError
	if errors.As(err, &wrongType) {
		return &Refused{Problem: NotCycloneDX, Detail: "a field has a value of another type", Err: err}
	}
	return &Refused{Problem: NotJSON, Err: err}
}

// reader collects the packages and what the references of the document stand for.
type reader struct {
	report   Report
	root     string                        // the reference of the project, or empty
	packages map[string]*inventory.Package // by ID
	refs     map[string]string             // a reference to the ID of its package
	leftOut  map[string]bool               // the references of the components that were left out
}

// add reads components and what they hold. Of two with one reference, the first counts.
func (r *reader) add(components []component) {
	for _, c := range components {
		if c.Ref == "" || c.Ref != r.root { // The project can be listed among its components.
			r.addOne(c)
		}
		r.add(c.Components)
	}
}

func (r *reader) addOne(c component) {
	r.report.Components++
	name, version, reason := maven(c)
	if reason != "" {
		r.report.LeftOut = append(r.report.LeftOut, LeftOut{componentName(c), reason})
		if _, taken := r.refs[c.Ref]; !taken && c.Ref != "" {
			r.leftOut[c.Ref] = true
		}
		return
	}
	p := &inventory.Package{Name: name, Version: version, Scope: scope}
	id := p.ID()
	if r.packages[id] != nil {
		r.report.Merged++
	} else {
		r.packages[id] = p
	}
	if _, taken := r.refs[c.Ref]; !taken && c.Ref != "" && !r.leftOut[c.Ref] {
		r.refs[c.Ref] = id
	}
}

// edges returns the edges between packages and from the project, sorted and each once. The
// project's own end is "". Without a reference for the project there is no root and no edge. It
// stops above the bound.
func (r *reader) edges(dependencies []dependency) []inventory.Edge {
	edges := []inventory.Edge{}
	if r.root == "" {
		return edges
	}
	for _, d := range dependencies {
		from, known := r.end(d.Ref)
		for _, ref := range d.DependsOn {
			to, ok := r.end(ref)
			switch {
			case r.leftOut[d.Ref] || r.leftOut[ref]:
				r.report.Dropped++
			case !known || !ok:
				r.report.Unknown++
			case from != to: // Two artifacts of one package can need each other.
				if edges = append(edges, inventory.Edge{From: from, To: to, Scope: scope}); len(edges) > maxEdges {
					return edges
				}
			}
		}
	}
	slices.SortFunc(edges, func(a, b inventory.Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To))
	})
	return slices.Compact(edges)
}

func (r *reader) end(ref string) (id string, known bool) {
	if ref == r.root {
		return "", true
	}
	id, known = r.refs[ref]
	return id, known
}

// connect marks what the project needs itself and counts what no path reaches. It reports false
// when no edge leaves the project: then no path is known.
func (r *reader) connect(edges []inventory.Edge) bool {
	next := map[string][]string{}
	for _, e := range edges {
		next[e.From] = append(next[e.From], e.To)
	}
	for _, id := range next[""] {
		r.packages[id].Direct = true
	}
	reached, open := map[string]bool{"": true}, []string{""}
	for len(open) > 0 {
		id := open[len(open)-1]
		open = open[:len(open)-1]
		for _, to := range next[id] {
			if !reached[to] {
				reached[to] = true
				open = append(open, to)
			}
		}
	}
	r.report.NoPath = len(r.packages) - (len(reached) - 1)
	return len(next[""]) > 0
}

func (r *reader) limits(paths bool) []inventory.Limit {
	var limits []inventory.Limit
	if names := r.leftOutNames(); len(names) > 0 {
		limits = append(limits, inventory.Limit{Kind: LimitNotMaven, Subjects: names})
	}
	if !paths {
		limits = append(limits, inventory.Limit{Kind: LimitPathsUnknown, Subjects: []string{}})
	}
	return append(limits, inventory.Limit{Kind: LimitScopeNotSplit, Subjects: []string{}},
		inventory.Limit{Kind: LimitSupplied, Subjects: []string{r.report.SHA256}})
}

// leftOutNames returns one name for each component, so that their number is the number of
// components. Above the bound, the last one says how many more there are.
func (r *reader) leftOutNames() []string {
	var names []string
	for _, l := range r.report.LeftOut {
		names = append(names, l.Name)
	}
	slices.Sort(names)
	if more := len(names) - model.MaxSubjects; more > 0 {
		names = append(names[:model.MaxSubjects], model.MoreSubjects(more))
	}
	return names
}

func joined(separator string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), separator)
}
