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
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// The bounds of a document. They are asked while it is read, because a component or a reference can be
// two characters of the document and still takes memory. A document at the bounds, with names of a usual
// length, gives an inventory that can be saved.
const (
	MaxSize       = 64 << 20
	maxComponents = 50_000
	// maxNeeds bounds the entries of the dependency lists: each component that is named as one that
	// needs others, and each that is needed.
	maxNeeds = 150_000
	// maxSaved bounds what Audit saves of the document. The release lists of the vulnerable packages
	// join it later, and take the rest.
	maxSaved = inventory.MaxSize / 4 * 3
)

// The kinds of the limits that a read inventory can have.
const (
	LimitSupplied      = inventory.Supplied         // the name and the SHA-256 of the document
	LimitScopeFromMark = "scope_from_mark"          // the build marked the development packages
	LimitScopeNotSplit = "scope_not_split"          // no Maven package carries the mark
	LimitNotMaven      = "components_not_maven"     // the components without a Maven package URL
	LimitNoVersion     = "packages_without_version" // the Maven packages without a usable name and version
	LimitPathsUnknown  = inventory.PathsUnknown     // the packages that the project does not reach
)

// testMark is the property that a build gives to each component. It is "true" for a package that only
// the tests need, and else "false". No other value is a mark.
const testMark = "cdx:maven:package:test"

// The scopes of the inventory. The document has no scope of a build tool.
const (
	production  = "compile"
	development = "test"
)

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

type document struct {
	Format      string `json:"bomFormat"`
	SpecVersion string `json:"specVersion"`
	Metadata    struct {
		Component *project `json:"component"`
	} `json:"metadata"`
	Components   []component  `json:"components"`
	Dependencies []dependency `json:"dependencies"`
}

type component struct {
	Ref        string      `json:"bom-ref"`
	Group      string      `json:"group"`
	Name       string      `json:"name"`
	Version    string      `json:"version"`
	PURL       string      `json:"purl"`
	Mark       mark        `json:"properties"`
	Components []component `json:"components"` // what this one holds, such as the parts of a shaded JAR
}

// project is the component that the document describes. It is not counted as one of its components.
type project component

type dependency struct {
	Ref       string      `json:"ref"`
	DependsOn []reference `json:"dependsOn"`
}

type reference string

// mark is what the properties of a component say about development: how they gave the mark, once or
// more than once.
type mark struct{ yes, no, other bool }

// given reports whether the build marked the component.
func (m mark) given() bool { return m.yes || m.no }

// test reports whether the component is only for the tests: nothing that was given says otherwise.
func (m mark) test() bool { return m.yes && !m.no && !m.other }

// UnmarshalJSONFrom reads one property after the other and keeps none.
func (m *mark) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type property struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if dec.PeekKind() != '[' {
		return json.UnmarshalDecode(dec, new([]property)) // null, or an error
	}
	if _, err := dec.ReadToken(); err != nil {
		return err
	}
	var p property
	for dec.PeekKind() != ']' {
		p = property{}
		if err := json.UnmarshalDecode(dec, &p); err != nil {
			return err
		}
		if p.Name == testMark {
			m.yes = m.yes || p.Value == "true"
			m.no = m.no || p.Value == "false"
			m.other = m.other || p.Value != "true" && p.Value != "false"
		}
	}
	_, err := dec.ReadToken()
	return err
}

// Read turns a CycloneDX JSON document of version 1.4 to 1.7 into an inventory with one module. file is
// the name of the document for a reader. The error is a *Refused when the document is the cause.
func Read(file string, data []byte) (inventory.Inventory, error) {
	i, err := read(file, data)
	if err != nil {
		return inventory.Inventory{}, err
	}
	saved, err := inventory.Encode(i)
	if errors.Is(err, inventory.ErrTooLarge) || len(saved) > maxSaved {
		return inventory.Inventory{}, tooLarge("its packages and dependencies take more than %d MiB when Audit saves them", maxSaved>>20)
	}
	if err != nil {
		return inventory.Inventory{}, err
	}
	return i, nil
}

func tooLarge(format string, args ...any) *Refused {
	return &Refused{Problem: TooLarge, Detail: fmt.Sprintf(format, args...)}
}

func read(file string, data []byte) (inventory.Inventory, error) {
	if len(data) > MaxSize {
		return inventory.Inventory{}, tooLarge("it has more than %d MiB", MaxSize>>20)
	}
	d, err := parse(data)
	if err != nil {
		return inventory.Inventory{}, err
	}
	r := reader{packages: map[string]*inventory.Package{}, refs: map[string]string{}, leftOut: map[string][]string{}}
	module := inventory.Module{Path: ".", Packages: []inventory.Package{}}
	var held []component
	if root := d.Metadata.Component; root != nil {
		module.Name, module.Version = moduleName(component(*root)), moduleVersion(component(*root))
		r.root, held = root.Ref, root.Components
	}
	r.add(d.Components)
	r.add(held)
	if len(r.packages) == 0 {
		return inventory.Inventory{}, &Refused{Problem: NoMavenPackage}
	}
	module.Edges = r.edges(d.Dependencies)
	unreached := r.connect(module.Edges)
	for _, p := range r.packages {
		module.Packages = append(module.Packages, *p)
	}
	slices.SortFunc(module.Packages, func(a, b inventory.Package) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	digest := sha256.Sum256(data)
	return inventory.Inventory{Schema: inventory.Schema, Level: inventory.Built, Modules: []inventory.Module{module},
		Limits: r.limits(unreached, fileName(file), hex.EncodeToString(digest[:]))}, nil
}

// parse reads what the inventory needs. The format is asked first, so that another JSON document
// is named as one, also when it uses a field of CycloneDX for something else.
func parse(data []byte) (document, error) {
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
	// The reading above refused a repeated name. To check that again would take its memory again.
	if err := json.Unmarshal(data, &d, bounds(), jsontext.AllowDuplicateNames(true)); err != nil {
		return document{}, unparsed(err)
	}
	return d, nil
}

// bounds counts components and the entries of the dependency lists before each is read, and ends the
// reading above a bound.
func bounds() json.Options {
	count := func(n *int, most int, what string) error {
		if *n++; *n > most {
			return tooLarge("it has more than %d %s", most, what)
		}
		return errors.ErrUnsupported // The usual way to read it follows.
	}
	components, needs := 0, 0
	need := func() error { return count(&needs, maxNeeds, "dependency entries") }
	return json.WithUnmarshalers(json.JoinUnmarshalers(
		json.UnmarshalFromFunc(func(*jsontext.Decoder, *component) error { return count(&components, maxComponents, "components") }),
		json.UnmarshalFromFunc(func(*jsontext.Decoder, *dependency) error { return need() }),
		json.UnmarshalFromFunc(func(*jsontext.Decoder, *reference) error { return need() })))
}

func text(value jsontext.Value) string {
	var s string
	if value.Kind() != '"' || json.Unmarshal(value, &s) != nil {
		return ""
	}
	return s
}

func unparsed(err error) *Refused {
	var refused *Refused
	if errors.As(err, &refused) {
		return refused
	}
	var wrongType *json.SemanticError
	if errors.As(err, &wrongType) {
		return &Refused{Problem: NotCycloneDX, Detail: "a field has a value of another type", Err: err}
	}
	return &Refused{Problem: NotJSON, Err: err}
}

// reader collects the packages and what the references of the document stand for.
type reader struct {
	root     string                        // the reference of the project, or empty
	packages map[string]*inventory.Package // by ID
	refs     map[string]string             // a reference to the ID of its package
	marked   bool                          // a Maven package carries the mark
	leftOut  map[string][]string           // the names of the components that are no package, by kind of limit
}

// add reads components and what they hold. Of two packages with one reference, the first counts.
func (r *reader) add(components []component) {
	for _, c := range components {
		if c.Ref == "" || c.Ref != r.root { // The project can be listed among its components.
			r.addOne(c)
		}
		r.add(c.Components)
	}
}

func (r *reader) addOne(c component) {
	name, version, unusable := maven(c)
	if unusable != "" {
		r.leftOut[unusable] = append(r.leftOut[unusable], componentName(c))
		return
	}
	r.marked = r.marked || c.Mark.given()
	p := &inventory.Package{Name: name, Version: version, Dev: c.Mark.test()}
	id := p.ID()
	if known := r.packages[id]; known != nil {
		known.Dev = known.Dev && p.Dev // Two artifacts of one package: production when one of them is.
	} else {
		r.packages[id] = p
	}
	if _, taken := r.refs[c.Ref]; !taken && c.Ref != "" {
		r.refs[c.Ref] = id
	}
}

// edges returns the edges between packages and from the project, sorted and each once. The project's
// own end is "". An edge of a component that is no package leads nowhere and is left out.
func (r *reader) edges(dependencies []dependency) []inventory.Edge {
	edges := []inventory.Edge{}
	for _, d := range dependencies {
		from, known := r.end(d.Ref)
		if !known {
			continue
		}
		for _, ref := range d.DependsOn {
			if to, known := r.end(string(ref)); known && from != to { // Two artifacts of one package can need each other.
				edges = append(edges, inventory.Edge{From: from, To: to, Scope: r.scope(to)})
			}
		}
	}
	slices.SortFunc(edges, func(a, b inventory.Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To))
	})
	return slices.Compact(edges)
}

func (r *reader) end(ref string) (id string, known bool) {
	if ref != "" && ref == r.root {
		return "", true
	}
	id, known = r.refs[ref]
	return id, known
}

func (r *reader) scope(id string) string {
	if p := r.packages[id]; p != nil && p.Dev {
		return development
	}
	return production
}

// connect gives each package its scope, marks what the project needs itself and returns the packages
// that no path from the project reaches. Without an edge that leaves the project that is all of them.
func (r *reader) connect(edges []inventory.Edge) (unreached []string) {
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
	for id, p := range r.packages {
		p.Scope = r.scope(id)
		if !reached[id] {
			unreached = append(unreached, id)
		}
	}
	return unreached
}

func (r *reader) limits(unreached []string, file, digest string) []inventory.Limit {
	var limits []inventory.Limit
	named := func(kind string, subjects []string) {
		if len(subjects) > 0 {
			limits = append(limits, inventory.Limit{Kind: kind, Subjects: bounded(subjects)})
		}
	}
	named(LimitNotMaven, r.leftOut[LimitNotMaven])
	named(LimitNoVersion, r.leftOut[LimitNoVersion])
	named(LimitPathsUnknown, unreached)
	scope := LimitScopeNotSplit
	if r.marked {
		scope = LimitScopeFromMark
	}
	return append(limits, inventory.Limit{Kind: scope, Subjects: []string{}},
		inventory.Limit{Kind: LimitSupplied, Subjects: []string{file, digest}})
}

// bounded sorts the subjects of a limit, one for each component or package, so that their number is the
// number of these. Above the bound, the last one says how many more there are.
func bounded(subjects []string) []string {
	slices.Sort(subjects)
	if more := len(subjects) - model.MaxSubjects; more > 0 {
		subjects = append(subjects[:model.MaxSubjects], model.MoreSubjects(more))
	}
	return subjects
}

func joined(separator string, parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), separator)
}
