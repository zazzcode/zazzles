package langjs

import (
	"encoding/pem"
	"fmt"
	"net/url"
	"sort"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"gopkg.in/yaml.v3"
)

type documentProfile struct {
	fields, visited int
	sensitive       string
	line            int
}

func (p *documentProfile) summary() string {
	return fmt.Sprintf("Inspected %d document fields; scalar values are withheld. A field or schema name does not establish a credential. Use any separately recorded sensitive witness to judge disclosure.", p.fields)
}

func (p *documentProfile) scalar(key, value string, line int) bool {
	if key == "$ref" && !strings.HasPrefix(value, "#/") {
		return false
	}
	if p.sensitive != "" {
		return true
	}
	if block, _ := pem.Decode([]byte(value)); block != nil && strings.HasSuffix(block.Type, "PRIVATE KEY") {
		p.sensitive, p.line = "The serialized document includes private-key material.", line
		return true
	}
	if link, err := url.Parse(value); err == nil && link.User != nil && link.Host != "" && link.User.Username() != "" {
		password, hasPassword := link.User.Password()
		if hasPassword && password != "" && !strings.ContainsAny(password, "${}<>") {
			p.sensitive, p.line = "The serialized document includes a URI with embedded username and password. Values omitted.", line
		}
	}
	return true
}

func (p *documentProfile) start(depth int) bool {
	p.visited++
	return depth <= 28 && p.visited <= 4096
}

func (p *documentProfile) walkYAML(n *yaml.Node, key string, depth int) bool {
	if !p.start(depth) || n.Anchor != "" {
		return false
	}
	switch n.Kind {
	case yaml.MappingNode:
		if n.ShortTag() != "!!map" {
			return false
		}
		seen := make(map[string]bool, len(n.Content)/2)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, value := n.Content[i], n.Content[i+1]
			if k.Kind != yaml.ScalarNode || k.ShortTag() != "!!str" || seen[k.Value] {
				return false
			}
			seen[k.Value] = true
			p.fields++
			if !p.walkYAML(value, k.Value, depth+1) {
				return false
			}
		}
		return true
	case yaml.SequenceNode:
		if n.ShortTag() != "!!seq" {
			return false
		}
		for _, item := range n.Content {
			if !p.walkYAML(item, "", depth+1) {
				return false
			}
		}
		return true
	case yaml.ScalarNode:
		switch n.ShortTag() {
		case "!!str":
			return p.scalar(key, n.Value, n.Line)
		case "!!int", "!!float", "!!bool", "!!null":
			return key != "$ref"
		}
	}
	return false
}

func (s *moduleSet) inlineDocumentation(m *sourceModule, root *sitter.Node) ([]analysis.Evidence, bool) {
	props, ok := jsOptions(m, root)
	if !ok || props["info"] == nil || props["paths"] == nil {
		return nil, false
	}
	version, literal := stringLiteral(props["openapi"], m.src)
	if !literal || !strings.HasPrefix(version, "3.") {
		version, literal = stringLiteral(props["swagger"], m.src)
		if !literal || version != "2.0" {
			return nil, false
		}
	}
	var profile documentProfile
	var witness *sitter.Node
	if !s.walkInlineDocument(m, root, "", &profile, &witness, 0) {
		return nil, false
	}
	e := m.evidence(analysis.DocumentContentEvidence, root)
	e.Text, e.ModelText = "", "Inline OpenAPI or Swagger declaration with info and paths. "+profile.summary()
	out := []analysis.Evidence{e}
	if witness != nil {
		private := m.evidence(analysis.DocumentSensitiveEvidence, witness)
		private.Text, private.ModelText = "", profile.sensitive
		out = append(out, private)
	}
	return out, true
}

func (s *moduleSet) walkInlineDocument(m *sourceModule, n *sitter.Node, key string, p *documentProfile, witness **sitter.Node, depth int) bool {
	n = unwrapTS(n)
	if n == nil || !p.start(depth) {
		return false
	}
	switch n.Kind() {
	case "object":
		props, ok := jsOptions(m, n)
		if !ok || props["__proto__"] != nil {
			return false
		}
		keys := make([]string, 0, len(props))
		for k := range props {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			p.fields++
			if !s.walkInlineDocument(m, props[k], k, p, witness, depth+1) {
				return false
			}
		}
		return true
	case "array":
		for _, item := range namedArgs(n) {
			if !s.walkInlineDocument(m, item, "", p, witness, depth+1) {
				return false
			}
		}
		return true
	case "string":
		text, literal := stringLiteral(n, m.src)
		if !literal || !p.scalar(key, text, 0) {
			return false
		}
		if *witness == nil && p.sensitive != "" {
			*witness = n
		}
		return true
	case "true", "false", "number", "null":
		return key != "$ref"
	}
	if key != "$ref" {
		if _, ok := s.stateOperand(m, n, n); ok {
			if *witness == nil {
				*witness = n
				p.sensitive = "A verified server-state expression is a field of the serialized document."
			}
			return true
		}
	}
	return false
}
