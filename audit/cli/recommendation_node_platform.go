package cli

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/facts"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
)

var nodePlatformToken = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// readNodePin returns the exact Node version a directory pins with .node-version or .nvmrc.
// Two files that disagree pin nothing.
func readNodePin(root *os.Root, dir string) string {
	pin := ""
	for _, name := range []string{".node-version", ".nvmrc"} {
		content, err := readBoundDeclaration(root, path.Join(dir, name))
		if version := strings.TrimSpace(string(content)); err == nil && model.IsStableVersion(version) {
			if pin != "" && pin != version {
				return ""
			}
			pin = version
		}
	}
	return pin
}

type nodeManifest struct {
	OS, CPU []string
	Engines struct{ Node string }
}

func readNodeManifest(root *os.Root, dir string) (nodeManifest, bool) {
	var manifest nodeManifest
	data, err := readBoundDeclaration(root, path.Join(dir, "package.json"))
	return manifest, err == nil && json.Unmarshal(data, &manifest) == nil
}

func enginesFloor(declared string) string {
	if floor := npm.MinimumVersion(declared); model.IsStableVersion(floor) && floor != "0.0.0" {
		return floor
	}
	return ""
}

// nodeCurrentBasis names the kind of the bound Node value: a pin in the project or an ancestor
// is exact, an engines lower bound is a floor. A binding saved without its source has no basis.
func nodeCurrentBasis(current, source string) string {
	switch {
	case current == "":
		return "unbound"
	case source == "pin" || strings.HasPrefix(source, "ancestor-pin:"):
		return "exact"
	case source == "engines" || strings.HasPrefix(source, "ancestor-engines:"):
		return "floor"
	}
	return ""
}

func validEnvironmentSource(source string) bool {
	if source == "pin" || source == "engines" {
		return true
	}
	for _, prefix := range []string{"ancestor-pin:", "ancestor-engines:"} {
		if dir, ok := strings.CutPrefix(source, prefix); ok {
			return dir == "." || safeRelative(dir)
		}
	}
	return false
}

// readNodeTarget binds Node for a project: its own exact pin, then a pin in an ancestor
// directory inside the target (nvm walks up the same way), then its own engines floor, then the
// engines floor of the nearest ancestor that declares one.
func (d *copyDeclarations) readNodeTarget(root *os.Root, dir string, single bool) {
	d.Environment = make(map[string]string)
	bind := func(version, source string) {
		d.Environment["node"] = version
		if d.EnvironmentSources == nil {
			d.EnvironmentSources = map[string]string{}
		}
		d.EnvironmentSources["node"] = source
	}
	var ancestors []string
	for current := dir; current != "." && current != "" && safeRelative(current); {
		current = path.Dir(current)
		ancestors = append(ancestors, current)
	}
	manifest, manifestOK := readNodeManifest(root, dir)
	if pin := readNodePin(root, dir); pin != "" {
		bind(pin, "pin")
	}
	if d.Environment["node"] == "" {
		for _, ancestor := range ancestors {
			if pin := readNodePin(root, ancestor); pin != "" {
				bind(pin, "ancestor-pin:"+ancestor)
				break
			}
		}
	}
	// Without an exact pin, bind Node to the lowest version the engines field admits: the declared
	// floor is what binds the current runtime. The runtime baseline may still move the evaluation
	// to a newer supported line when that floor is end-of-life, ending, or unbound.
	if d.Environment["node"] == "" && manifestOK {
		if floor := enginesFloor(manifest.Engines.Node); floor != "" {
			bind(floor, "engines")
		}
	}
	if d.Environment["node"] == "" && (!manifestOK || strings.TrimSpace(manifest.Engines.Node) == "") {
		for _, ancestor := range ancestors {
			parent, ok := readNodeManifest(root, ancestor)
			if !ok || strings.TrimSpace(parent.Engines.Node) == "" {
				continue
			}
			if floor := enginesFloor(parent.Engines.Node); floor != "" {
				bind(floor, "ancestor-engines:"+ancestor)
			}
			break
		}
	}
	if !manifestOK || !single {
		return
	}
	for key, values := range map[string][]string{"os": manifest.OS, "cpu": manifest.CPU} {
		if len(values) == 1 && nodePlatformToken.MatchString(values[0]) && values[0] != "any" {
			d.Environment[key] = values[0]
		}
	}
}

func markNodePlatformExclusions(graph *facts.Graph) {
	included, excluded := map[string]bool{}, map[string]string{}
	for i := range graph.Edges {
		edge := &graph.Edges[i]
		node, known := graph.Nodes[edge.To]
		if !known {
			continue
		}
		reason := ""
		if edge.Kind == "optional" {
			if os := node.Environment["os"]; platformExcluded(os, node.Platforms) {
				reason = "declared-os:" + os
			}
			if cpu := node.Environment["cpu"]; reason == "" && platformExcluded(cpu, node.Architectures) {
				reason = "declared-cpu:" + cpu
			}
		}
		if reason == "" {
			included[edge.To] = true
			continue
		}
		edge.Reason, edge.ExcludedBy = "platform_excluded", reason
		excluded[edge.To] = reason
	}
	for location, reason := range excluded {
		if included[location] {
			continue
		}
		node := graph.Nodes[location]
		node.ExcludedBy = reason
		graph.Nodes[location] = node
	}
}

func platformExcluded(target string, selectors []string) bool {
	if target == "" || len(selectors) == 0 {
		return false
	}
	hasAllow, allowed, denied := false, false, false
	for _, value := range selectors {
		selector, negative := strings.CutPrefix(value, "!")
		if !nodePlatformToken.MatchString(selector) {
			return false
		}
		if negative {
			denied = denied || selector == target || selector == "any"
		} else {
			hasAllow = true
			allowed = allowed || selector == target || selector == "any"
		}
	}
	return denied || hasAllow && !allowed
}
