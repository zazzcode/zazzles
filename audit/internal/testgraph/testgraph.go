// Package testgraph builds a deterministic npm project for size and scale tests: a manifest,
// a lockfile, npm audit output and the registry documents candidate evaluation reads, all
// from three integers.
package testgraph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Fixture is one generated project.
type Fixture struct {
	// Manifest is package.json, Lockfile package-lock.json (lockfile version 3) and Audit the
	// npm audit --json output for both passes.
	Manifest, Lockfile, Audit []byte
	// Packuments holds each registry document by package name.
	Packuments map[string][]byte
	// OSV holds each generated advisory's OSV record by ID; empty unless BuildAdvisories was
	// asked for advisories.
	OSV map[string][]byte
}

// Advisories shapes the advisories BuildAdvisories generates: how many distinct advisories,
// how many vulnerable packages each affects on average, and how many references each OSV
// record carries.
type Advisories struct {
	Count       int
	Occurrences float64
	References  int
}

// vulnerablePackages is how many distinct vulnerable packages a group of groupSize declared
// dependencies shares. A recommendation leaves the copies of its advisories that other
// controllers hold, so this sharing sets the size of recommendations[].remaining; groups of
// five give about as many remaining copies per recommendation as the saved NodeGoat audit.
const (
	vulnerablePackages = 5
	groupSize          = 5
)

// Build returns a project with declared direct dependencies, affected installed copies of
// vulnerable packages, and controller releases spread over the declared dependencies.
//
// Each declared dependency d<i> has intermediate children m<i>-<j>; each intermediate holds its
// own nested copy of one vulnerable package v<g>-<k> of its group g at 1.0.0, affected below
// 1.5.0. Controller releases 1.0.0 to 1.0.<n> of each d<i> raise the intermediates' ranges,
// and every vulnerable package publishes 1.0.0 to 1.6.0, so evaluation finds candidates.
func Build(declared, affected, releases int) Fixture {
	return BuildAdvisories(declared, affected, releases, Advisories{})
}

// BuildAdvisories is Build with generated advisories: with a.Count 0 it is exactly Build, one
// advisory per vulnerable package. Otherwise a.Count advisories are spread over the vulnerable
// packages, the first share of them affecting a second package so that each affects
// a.Occurrences packages on average, and each has an OSV record with a.References references.
func BuildAdvisories(declared, affected, releases int, a Advisories) Fixture {
	declared, affected = max(declared, 1), max(affected, 1)
	perDeclared := (affected + declared - 1) / declared
	vulnerable := min(vulnerablePackages, affected)
	f := Fixture{Packuments: map[string][]byte{}}
	rootDeps := map[string]string{}
	packages := map[string]any{}
	nodes := map[string][]string{}
	var names []string
	copies := 0
	intermediates := map[string]string{}
	for i := range declared {
		parent := fmt.Sprintf("zz-d%d", i)
		rootDeps[parent] = "^1.0.0"
		children := map[string]string{}
		for j := 0; j < perDeclared && copies < affected; j++ {
			child := fmt.Sprintf("zz-m%d-%d", i, j)
			vuln := fmt.Sprintf("zz-v%d-%d", i/groupSize, copies%vulnerable)
			if nodes[vuln] == nil {
				names = append(names, vuln)
			}
			children[child] = "1.0.0"
			intermediates[child] = vuln
			packages["node_modules/"+child] = entry(child, "1.0.0", map[string]string{vuln: "1.0.0"})
			location := "node_modules/" + child + "/node_modules/" + vuln
			packages[location] = entry(vuln, "1.0.0", nil)
			nodes[vuln] = append(nodes[vuln], location)
			copies++
		}
		packages["node_modules/"+parent] = entry(parent, "1.0.0", children)
		// The controller releases are spread evenly, the first ones taking the remainder.
		count := releases / declared
		if i < releases%declared {
			count++
		}
		f.Packuments[parent] = controllerPackument(parent, max(count, 1), children)
	}
	for child, vuln := range intermediates {
		f.Packuments[child] = packument(child, []string{"1.0.0", "1.1.0"}, func(version string) map[string]string {
			if version == "1.0.0" {
				return map[string]string{vuln: "1.0.0"}
			}
			return map[string]string{vuln: "^1.5.0"}
		})
	}
	var versions []string
	for minor := range 7 {
		versions = append(versions, fmt.Sprintf("1.%d.0", minor))
	}
	vulnerabilities := map[string]any{}
	via := generatedAdvisories(&f, names, a)
	for k, vuln := range names {
		f.Packuments[vuln] = packument(vuln, versions, func(string) map[string]string { return map[string]string{} })
		entries := via[vuln]
		if a.Count == 0 {
			entries = []any{map[string]any{"source": 1000 + k, "name": vuln, "title": "Generated advisory " + vuln,
				"url": fmt.Sprintf("https://github.com/advisories/GHSA-zzzz-zzzz-%04d", k), "severity": "high", "range": "<1.5.0"}}
		}
		vulnerabilities[vuln] = map[string]any{
			"name": vuln, "isDirect": false, "severity": "high", "range": "<1.5.0", "nodes": nodes[vuln], "fixAvailable": true,
			"via": entries,
		}
	}
	packages[""] = map[string]any{"name": "zz-large", "version": "1.0.0", "dependencies": rootDeps}
	f.Manifest = mustJSON(map[string]any{"name": "zz-large", "version": "1.0.0", "dependencies": rootDeps})
	f.Lockfile = mustJSON(map[string]any{"name": "zz-large", "version": "1.0.0", "lockfileVersion": 3, "packages": packages})
	f.Audit = mustJSON(map[string]any{"auditReportVersion": 2, "vulnerabilities": vulnerabilities,
		"metadata": map[string]any{"vulnerabilities": map[string]int{"high": len(vulnerabilities), "total": len(vulnerabilities)}}})
	return f
}

func entry(name, version string, dependencies map[string]string) map[string]any {
	row := map[string]any{"version": version, "resolved": tarball(name, version)}
	if len(dependencies) > 0 {
		row["dependencies"] = dependencies
	}
	return row
}

func tarball(name, version string) string {
	return "https://registry.npmjs.org/" + name + "/-/" + name + "-" + version + ".tgz"
}

// controllerPackument publishes count releases; from the second on, each raises its children
// to the release that clears the vulnerable copy.
func controllerPackument(name string, count int, children map[string]string) []byte {
	var versions []string
	for patch := range count {
		versions = append(versions, fmt.Sprintf("1.0.%d", patch))
	}
	return packument(name, versions, func(version string) map[string]string {
		deps := map[string]string{}
		for child, pinned := range children {
			deps[child] = pinned
			if version != "1.0.0" {
				deps[child] = "^1.1.0"
			}
		}
		return deps
	})
}

func packument(name string, versions []string, dependencies func(string) map[string]string) []byte {
	documents := map[string]any{}
	times := map[string]string{}
	for i, version := range versions {
		documents[version] = map[string]any{"name": name, "version": version, "dependencies": dependencies(version),
			"dist": map[string]string{"tarball": tarball(name, version)}}
		times[version] = fmt.Sprintf("2020-01-%02dT00:00:00.000Z", 1+i%28)
	}
	return mustJSON(map[string]any{"name": name, "versions": documents, "time": times})
}

func mustJSON(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return data
}

// Registry serves the packuments as the npm registry does and answers 404 for anything else.
func (f Fixture) Registry() http.RoundTripper { return registry(f.Packuments) }

type registry map[string][]byte

func (r registry) RoundTrip(req *http.Request) (*http.Response, error) {
	name := strings.TrimPrefix(req.URL.Path, "/")
	if body, ok := r[name]; ok && req.URL.Host == "registry.npmjs.org" {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
			Body: io.NopCloser(bytes.NewReader(body)), Request: req}, nil
	}
	return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Request: req}, nil
}
