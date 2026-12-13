package lifecycle

import (
	"bytes"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

type lockLocations struct {
	root, poetry int
	targets      []int
}

const tomlKeySeparator = "\x00"

func (l lockLocations) targetLine(i int) int {
	if i >= len(l.targets) {
		return 0
	}
	return l.targets[i]
}

// pythonLockLocations looks up the source keys after the TOML values have been validated.
// The parser distinguishes metadata from package tables and keeps separate array entries.
func pythonLockLocations(data []byte) lockLocations {
	var parser unstable.Parser
	parser.Reset(data)
	var locations lockLocations
	var table string
	offset, line := 0, 1
	keyLine := func(n *unstable.Node) int {
		keys := n.Key()
		keys.Next()
		next := int(keys.Node().Raw.Offset)
		line += bytes.Count(data[offset:next], []byte{'\n'})
		offset = next
		return line
	}
	readTargets := func(array *unstable.Node) {
		if array.Kind != unstable.Array {
			return
		}
		entries := array.Children()
		for entries.Next() {
			line := 0
			if entry := entries.Node(); entry.Kind == unstable.InlineTable {
				fields := entry.Children()
				for fields.Next() {
					if field := fields.Node(); tomlLocationKey(field) == "requires_python" {
						line = keyLine(field)
					}
				}
			}
			locations.targets = append(locations.targets, line)
		}
	}
	for parser.NextExpression() {
		n := parser.Expression()
		switch n.Kind {
		case unstable.Table, unstable.ArrayTable:
			table = tomlLocationKey(n)
			if n.Kind == unstable.ArrayTable && table == "metadata"+tomlKeySeparator+"targets" {
				locations.targets = append(locations.targets, 0)
			}
		case unstable.KeyValue:
			key := tomlLocationKey(n)
			if table != "" {
				key = table + tomlKeySeparator + key
			}
			switch key {
			case "requires-python":
				locations.root = keyLine(n)
			case "metadata" + tomlKeySeparator + "python-versions":
				locations.poetry = keyLine(n)
			case "metadata" + tomlKeySeparator + "targets" + tomlKeySeparator + "requires_python":
				if i := len(locations.targets) - 1; i >= 0 {
					locations.targets[i] = keyLine(n)
				}
			case "metadata" + tomlKeySeparator + "targets":
				readTargets(n.Value())
			case "metadata":
				if metadata := n.Value(); metadata.Kind == unstable.InlineTable {
					fields := metadata.Children()
					for fields.Next() {
						field := fields.Node()
						switch tomlLocationKey(field) {
						case "python-versions":
							locations.poetry = keyLine(field)
						case "targets":
							readTargets(field.Value())
						}
					}
				}
			}
		}
	}
	return locations
}

func tomlLocationKey(n *unstable.Node) string {
	var parts []string
	keys := n.Key()
	for keys.Next() {
		parts = append(parts, string(keys.Node().Data))
	}
	return strings.Join(parts, tomlKeySeparator)
}
