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

func (d *copyDeclarations) readNodeTarget(root *os.Root, dir string, single bool) {
	d.Environment = make(map[string]string)
	for _, name := range []string{".node-version", ".nvmrc"} {
		content, err := readBoundDeclaration(root, path.Join(dir, name))
		if version := strings.TrimSpace(string(content)); err == nil && model.IsStableVersion(version) {
			if prior := d.Environment["node"]; prior != "" && prior != version {
				delete(d.Environment, "node")
				break
			}
			d.Environment["node"] = version
		}
	}
	data, err := readBoundDeclaration(root, path.Join(dir, "package.json"))
	var manifest struct {
		OS, CPU []string
		Engines struct{ Node string }
	}
	if err != nil || json.Unmarshal(data, &manifest) != nil {
		return
	}
	// Without an exact pin, bind Node to the lowest version the root engines field admits,
	// so a recommended release never raises the project's declared Node floor.
	if _, pinned := d.Environment["node"]; !pinned {
		if floor := npm.MinimumVersion(manifest.Engines.Node); model.IsStableVersion(floor) && floor != "0.0.0" {
			d.Environment["node"] = floor
		}
	}
	if !single {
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
