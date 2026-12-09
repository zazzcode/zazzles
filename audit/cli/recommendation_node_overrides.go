package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

// readPNPMOverrides reads the overrides pnpm applies from the lockfile, `pnpm-workspace.yaml`
// and each member manifest. Audit models none of them: the packages their keys name are held as
// unverified overrides, as an npm override Audit does not model is, and the rest of the project
// is assessed. A shape pnpm does not define, or an unreadable declaration, holds the project.
func (d *copyDeclarations) readPNPMOverrides(root *os.Root, project model.Project, lock []byte) {
	d.PNPMOverridesChecked = true
	held := func() { d.Reasons, d.UncapturedOverrides = []string{"overrides_incompletely_captured"}, nil }
	names := map[string]bool{}
	collect := func(keys []string, shapeHeld bool) bool {
		if shapeHeld {
			held()
			return false
		}
		for _, key := range keys {
			name, ok := pnpmOverrideName(key)
			if !ok {
				held()
				return false
			}
			names[name] = true
		}
		return true
	}
	if !collect(pnpmOverrideKeys(lock)) {
		return
	}
	config := path.Join(project.Dir, "pnpm-workspace.yaml")
	if data, err := readBoundDeclaration(root, config); err == nil {
		if !collect(pnpmOverrideKeys(data)) {
			return
		}
	} else if _, statErr := root.Lstat(config); !errors.Is(statErr, os.ErrNotExist) {
		held()
		return
	}
	members := slices.Clone(project.Workspaces)
	if len(members) == 0 {
		members = []string{"."}
	}
	for _, member := range members {
		data, err := readBoundDeclaration(root, path.Join(project.Dir, member, "package.json"))
		var manifest struct {
			PNPM struct{ Overrides map[string]json.RawMessage }
		}
		if err != nil || json.Unmarshal(data, &manifest) != nil {
			d.Reasons, d.UncapturedOverrides = []string{"declarations_unavailable"}, nil
			return
		}
		keys := slices.Sorted(maps.Keys(manifest.PNPM.Overrides))
		scalar := true
		for _, value := range manifest.PNPM.Overrides {
			var text string
			scalar = scalar && json.Unmarshal(value, &text) == nil
		}
		if !collect(keys, !scalar) {
			return
		}
	}
	d.UncapturedOverrides = slices.Sorted(maps.Keys(names))
}

// pnpmOverrideName returns the package an override key pins: the last package of a
// `parent>child` chain, without its version range. It reports false for any other shape.
func pnpmOverrideName(key string) (string, bool) {
	var last string
	for _, segment := range strings.Split(key, ">") {
		name := segment
		if at := strings.LastIndexByte(segment, '@'); at > 0 {
			name = segment[:at]
		}
		if !model.IsNPMPackageName(name) {
			return "", false
		}
		last = name
	}
	return last, last != ""
}

func hasPNPMOverrides(data []byte) bool {
	keys, held := pnpmOverrideKeys(data)
	return held || len(keys) > 0
}

// pnpmOverrideKeys lists the keys of the top-level `overrides` mapping of a YAML file, and
// reports true when the file has a shape that cannot be read as one.
func pnpmOverrideKeys(data []byte) ([]string, bool) {
	var keys []string
	reader := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var document yaml.Node
		if err := reader.Decode(&document); err == io.EOF {
			return keys, false
		} else if err != nil {
			return nil, true
		}
		if len(document.Content) == 0 {
			continue
		}
		top := document.Content[0]
		if top.Kind != yaml.MappingNode {
			return nil, true
		}
		for i := 0; i < len(top.Content); i += 2 {
			key, value := top.Content[i], top.Content[i+1]
			if key.Value == "<<" || key.Kind != yaml.ScalarNode {
				return nil, true
			}
			if key.Value != "overrides" {
				continue
			}
			if value.Kind != yaml.MappingNode {
				return nil, true
			}
			for j := 0; j < len(value.Content); j += 2 {
				if value.Content[j].Kind != yaml.ScalarNode || value.Content[j+1].Kind != yaml.ScalarNode {
					return nil, true
				}
				keys = append(keys, value.Content[j].Value)
			}
		}
	}
}
