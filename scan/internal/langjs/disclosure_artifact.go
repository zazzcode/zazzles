package langjs

import (
	"errors"
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// artifactMapping reads a bounded, single declarative object. Node inspection
// never expands YAML aliases, executes tags, or resolves external references.
func artifactMapping(text string) *yaml.Node {
	decoder := yaml.NewDecoder(strings.NewReader(text))
	var doc, trailing yaml.Node
	if err := decoder.Decode(&doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode ||
		!errors.Is(decoder.Decode(&trailing), io.EOF) {
		return nil
	}
	return doc.Content[0]
}

func artifactField(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Kind == yaml.ScalarNode && n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
