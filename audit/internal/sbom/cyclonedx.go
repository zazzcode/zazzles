// Package sbom exports captured package inventory as CycloneDX JSON. It never
// resolves packages or infers a complete dependency graph from findings.
package sbom

import (
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maveninv"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"github.com/zazzcode/zazzles/audit/internal/parse/pnpm"
	"github.com/zazzcode/zazzles/audit/internal/parse/python"
	"github.com/zazzcode/zazzles/audit/internal/parse/yarn"
)

const Filename = "sbom.cdx.json"

type Input struct {
	Project, Ecosystem, Source, Scope string
	Data                              []byte
	// Data is the saved lockfile, or the inventory that Audit wrote where there is none.
	// Declarations are a Yarn project's saved yarn-declarations.json, which scope the lockfile.
	Declarations []byte
	// SHA256 is the digest of the source where Data is not its content, and else empty.
	SHA256  string
	Members []string
	Markers *model.PythonMarkers
	// NotListed counts requirement lines whose package the data does not hold.
	NotListed int
}

type property struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
type component struct {
	Type       string     `json:"type"`
	Ref        string     `json:"bom-ref"`
	Group      string     `json:"group,omitempty"`
	Name       string     `json:"name"`
	Version    string     `json:"version,omitempty"`
	PURL       string     `json:"purl,omitempty"`
	Properties []property `json:"properties,omitempty"`
}
type document struct {
	Schema   string `json:"$schema"`
	Format   string `json:"bomFormat"`
	Spec     string `json:"specVersion"`
	Version  int    `json:"version"`
	Metadata struct {
		Component  component  `json:"component"`
		Properties []property `json:"properties"`
	} `json:"metadata"`
	Components   []component   `json:"components"`
	Compositions []composition `json:"compositions"`
}
type composition struct {
	Aggregate  string   `json:"aggregate"`
	Assemblies []string `json:"assemblies"`
}

// Write orders by project, source and package identity. Unknown composition
// distinguishes a lock inventory from a verified installation or build.
func Write(w io.Writer, target, revision, scope string, inputs []Input) error {
	name := path.Base(strings.ReplaceAll(target, "\\", "/"))
	if name == "." || name == "/" || name == "" {
		name = "application"
	}
	d := document{Schema: "https://cyclonedx.org/schema/bom-1.7.schema.json", Format: "CycloneDX", Spec: "1.7", Version: 1, Components: []component{}, Compositions: []composition{{"unknown", []string{"application"}}}}
	d.Metadata.Component = component{Type: "application", Ref: "application", Name: name, Version: revision}
	d.Metadata.Properties = []property{{"zazzles:scope", scope}, {"zazzles:inventory", "Captured package versions only. Installation and dependency graph completeness are unverified."}}
	seen := map[string]bool{}
	inputs = slices.Clone(inputs)
	slices.SortFunc(inputs, func(a, b Input) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Ecosystem, b.Ecosystem), cmp.Compare(a.Source, b.Source), cmp.Compare(a.Scope, b.Scope))
	})
	for _, in := range inputs {
		packages, gaps, err := Inventory(in, scope)
		components := sourceComponents(in, scope)
		status := "captured"
		if err != nil || len(in.Data) == 0 {
			status = "unavailable"
		} else if len(packages) == 0 && len(components) == 0 {
			status = "no recognized versions"
		}
		if in.NotListed > 0 && err == nil {
			gaps = append(gaps, fmt.Sprintf("%d requirement lines not audited", in.NotListed))
		}
		omitted, eligible := 0, 0
		for _, pkg := range packages {
			if (scope == "prod" && pkg.Scope == "dev") || (scope == "dev" && pkg.Scope != "dev") {
				continue
			}
			c, ok := library(in, pkg)
			components = append(components, maybe{c, ok})
		}
		for _, m := range components {
			c, ok := m.component, m.ok
			if !ok {
				omitted++
				continue
			}
			eligible++
			if seen[c.Ref] {
				continue
			}
			seen[c.Ref] = true
			d.Components = append(d.Components, c)
		}
		if omitted > 0 || len(gaps) > 0 {
			status = "partial"
			if eligible == 0 {
				status = "no recognized versions"
			}
			if omitted > 0 {
				status += fmt.Sprintf(" · %d omitted", omitted)
			}
			if len(gaps) > 0 {
				status += " · " + strings.Join(gaps, ", ")
			}
		}
		digest := in.SHA256
		if digest == "" {
			digest = fmt.Sprintf("%x", sha256.Sum256(in.Data))
		}
		label := fmt.Sprintf("%s · %s · %s · %s", in.Project, in.Ecosystem, in.Source, status)
		if len(in.Data) > 0 {
			label += " · sha256 " + digest
		}
		d.Metadata.Properties = append(d.Metadata.Properties, property{"zazzles:input", label})
	}
	slices.SortFunc(d.Components, func(a, b component) int { return cmp.Or(cmp.Compare(a.PURL, b.PURL), cmp.Compare(a.Ref, b.Ref)) })
	return json.NewEncoder(w).Encode(d)
}

var safeName = regexp.MustCompile(`^@?[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)?$`)
var safeVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+!~-]*$`)

// Composer development branches may contain slashes. Restrict each segment
// and encode the entire version as a single package URL segment.
var composerBranch = regexp.MustCompile(`^dev-[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+$`)

func library(in Input, pkg model.LockedPackage) (component, bool) {
	if model.PackageURLType(in.Ecosystem) == "maven" {
		// Maven writes group:artifact where the others write group/name.
		pkg.Name = strings.Replace(pkg.Name, ":", "/", 1)
	}
	if !safeName.MatchString(pkg.Name) || !(safeVersion.MatchString(pkg.Version) || in.Ecosystem == "php" && composerBranch.MatchString(pkg.Version)) {
		return component{}, false
	}
	kind := model.PackageURLType(in.Ecosystem)
	if kind == "" {
		return component{}, false
	}
	name, group := pkg.Name, ""
	if prefix, base, ok := strings.Cut(name, "/"); ok {
		group, name = prefix, base
	}
	escape := func(s string) string { return strings.NewReplacer("@", "%40", "+", "%2B").Replace(url.PathEscape(s)) }
	purl := "pkg:" + kind + "/"
	if group != "" {
		purl += escape(group) + "/"
	}
	purl += escape(name) + "@" + escape(pkg.Version)
	ref := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join([]string{in.Project, in.Ecosystem, in.Source, pkg.Scope, purl}, "\x00"))))
	return component{Type: "library", Ref: ref, Group: group, Name: name, Version: pkg.Version, PURL: purl,
		Properties: []property{{"zazzles:project", in.Project}, {"zazzles:source", in.Source}, {"zazzles:scope", pkg.Scope}}}, true
}

// maybe is a component, or an entry that could not be represented safely.
type maybe struct {
	component component
	ok        bool
}

// sourceComponents lists a Yarn project's git and URL packages of the requested scope (Audit 23
// D-7): name and version, no package URL, which would claim a registry release, and no URL,
// which can hold a credential; the origin and a git commit are properties. A URL tarball's
// fragment may be its SHA-1, so no commit is written for it. The entry's digest keeps two
// entries of one name and version apart without naming their URLs.
func sourceComponents(in Input, scope string) []maybe {
	if in.Ecosystem != model.EcosystemYarn || len(in.Data) == 0 {
		return nil
	}
	sources, err := yarn.Sources(in.Data, in.Declarations, scope)
	if err != nil {
		return nil
	}
	out := make([]maybe, 0, len(sources))
	for _, s := range sources {
		if !safeName.MatchString(s.Name) || !safeVersion.MatchString(s.Version) {
			out = append(out, maybe{})
			continue
		}
		identity := s.Origin + ":" + s.Name + "@" + s.Version + "#" + s.Commit + "#" + s.ID
		ref := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join([]string{in.Project, in.Ecosystem, in.Source, s.Scope, identity}, "\x00"))))
		name, group := s.Name, ""
		if prefix, base, ok := strings.Cut(name, "/"); ok {
			group, name = prefix, base
		}
		properties := []property{{"zazzles:project", in.Project}, {"zazzles:source", in.Source}, {"zazzles:scope", s.Scope}, {"zazzles:origin", s.Origin}}
		if s.Origin == "git" && s.Commit != "" {
			properties = append(properties, property{"zazzles:commit", s.Commit})
		}
		out = append(out, maybe{component{Type: "library", Ref: ref, Group: group, Name: name, Version: s.Version, Properties: properties}, true})
	}
	return out
}

// Inventory lists the registry packages of one saved input, and the reasons why it can miss some.
// Input of an ecosystem without a reader is an error, so it never reads as a project without packages.
func Inventory(in Input, scope string) ([]model.LockedPackage, []string, error) {
	if len(in.Data) == 0 {
		return nil, nil, nil
	}
	var out []model.LockedPackage
	var gaps []string
	if model.EcosystemOf(in.Ecosystem).Inventory {
		packages, err := inventory.Decode(in.Data)
		if err != nil {
			return nil, nil, err
		}
		if packages.Incomplete() {
			gaps = append(gaps, "dependencies that could not be read")
		}
		return maveninv.Packages(packages, scope), gaps, nil
	}
	switch in.Ecosystem {
	case "npm":
		packages, err := npm.Inventory(in.Data, in.Members, scope)
		return packages, nil, err
	case "pnpm":
		packages, err := pnpm.Inventory(in.Data, in.Members, scope)
		return packages, nil, err
	case model.EcosystemYarn:
		packages, err := yarn.Inventory(in.Data, in.Declarations, scope)
		return packages, nil, err
	case "php":
		type entry struct{ Name, Version string }
		var lock struct {
			Packages []entry `json:"packages"`
			Dev      []entry `json:"packages-dev"`
		}
		if err := json.Unmarshal(in.Data, &lock); err != nil {
			return nil, nil, err
		}
		for _, p := range lock.Packages {
			out = append(out, model.LockedPackage{Name: p.Name, Version: p.Version, Scope: "prod"})
		}
		for _, p := range lock.Dev {
			out = append(out, model.LockedPackage{Name: p.Name, Version: p.Version, Scope: "dev"})
		}
	case "python":
		g := python.CopyGraphForProjection(in.Source, in.Data, nil, nil, false, in.Markers, in.Scope)
		// The flat reader emits one generic marker gap per extras pin even
		// when its marker rules the pin out. Discount only those known gaps.
		inactiveExtras := 0
		for _, pin := range g.Flat {
			if active, known := model.PythonMarker(pin.Marker, g.Environment); pin.Extras && known && !active {
				inactiveExtras++
			}
		}
		// Flat directness and known inactive markers do not imply missing versions.
		// Keep unresolved input reasons separate from rejected component identities.
		for _, edge := range g.Edges {
			if edge.Reason == "marker_unbound" && inactiveExtras > 0 {
				inactiveExtras--
				continue
			}
			switch edge.Reason {
			case "marker_unbound", "locked_release_unknown", "lockfile_graph_unavailable", "lockfile_version", "target_unbound", "group_binding_unknown", "ambiguous_package_variant":
				if edge.ExcludedBy == "" && !slices.Contains(gaps, edge.Reason) {
					gaps = append(gaps, edge.Reason)
				}
			}
		}
		slices.Sort(gaps)
		for _, n := range g.Nodes {
			if n.ExcludedBy != "" {
				continue
			}
			out = append(out, model.LockedPackage{Name: n.Name, Version: n.Version, Scope: n.Scope})
		}
	default:
		return nil, nil, errors.New("no inventory reader for this ecosystem")
	}
	return out, gaps, nil
}
