package mavenproject

import (
	"bytes"
	"cmp"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/inventory"
)

type component struct {
	Type    string `json:"type"`
	Ref     string `json:"bom-ref"`
	Group   string `json:"group"`
	Name    string `json:"name"`
	Version string `json:"version"`
	PURL    string `json:"purl"`
}

type bom struct {
	Format      string      `json:"bomFormat"`
	SpecVersion string      `json:"specVersion"`
	Version     int         `json:"version"`
	Components  []component `json:"components"`
}

// ScannerInput writes the packages of all modules, each once, as the CycloneDX document that
// OSV-Scanner reads.
func ScannerInput(i inventory.Inventory) []byte {
	document := bom{Format: "CycloneDX", SpecVersion: "1.7", Version: 1, Components: []component{}}
	for _, m := range i.Modules {
		for _, p := range m.Packages {
			document.Components = append(document.Components, componentOf(p))
		}
	}
	slices.SortFunc(document.Components, func(a, b component) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
	document.Components = slices.Compact(document.Components)
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	// A buffer takes every write, and these types hold nothing that JSON cannot.
	_ = encoder.Encode(document)
	return out.Bytes()
}

func componentOf(p inventory.Package) component {
	group, artifact, _ := strings.Cut(p.Name, ":")
	purl := "pkg:maven/" + purlPart(group) + "/" + purlPart(artifact) + "@" + purlPart(p.Version)
	return component{Type: "library", Ref: purl, Group: group, Name: artifact, Version: p.Version, PURL: purl}
}

// purlPart escapes everything that a package URL reserves.
func purlPart(text string) string { return strings.ReplaceAll(url.QueryEscape(text), "+", "%20") }
