package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

func (d *copyDeclarations) readPNPMOverrides(root *os.Root, project model.Project, lock []byte) {
	d.PNPMOverridesChecked = true
	held := func() { d.Reasons = []string{"overrides_incompletely_captured"} }
	if hasPNPMOverrides(lock) {
		held()
		return
	}
	config := path.Join(project.Dir, "pnpm-workspace.yaml")
	if data, err := readBoundDeclaration(root, config); err == nil {
		if hasPNPMOverrides(data) {
			held()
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
			PNPM struct{ Overrides json.RawMessage }
		}
		if err != nil || json.Unmarshal(data, &manifest) != nil {
			d.Reasons = []string{"declarations_unavailable"}
			return
		}
		if raw := bytes.TrimSpace(manifest.PNPM.Overrides); len(raw) > 0 && !bytes.Equal(raw, []byte("{}")) {
			held()
			return
		}
	}
}

func hasPNPMOverrides(data []byte) bool {
	reader := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var document yaml.Node
		if err := reader.Decode(&document); err == io.EOF {
			return false
		} else if err != nil {
			return true
		}
		if len(document.Content) == 0 {
			continue
		}
		top := document.Content[0]
		if top.Kind != yaml.MappingNode {
			return true
		}
		for i := 0; i < len(top.Content); i += 2 {
			key, value := top.Content[i], top.Content[i+1]
			if key.Value == "<<" || key.Kind != yaml.ScalarNode {
				return true
			}
			if key.Value == "overrides" && (value.Kind != yaml.MappingNode || len(value.Content) != 0) {
				return true
			}
		}
	}
}
