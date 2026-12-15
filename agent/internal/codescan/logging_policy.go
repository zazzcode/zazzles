package codescan

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// loggingRequest contains reviewed names and a static event format only.
type loggingRequest struct {
	ID       string          `json:"id"`
	Selector loggingSelector `json:"selector"`
	Fields   []string        `json:"fields"`
	Template string          `json:"template"`
}

type loggingDeclaration struct {
	ID       string          `json:"id"`
	Selector loggingSelector `json:"selector"`
	Kind     string          `json:"kind"`
	Fields   []string        `json:"fields"`
	Policy   struct {
		Event string `json:"approved_event"`
	} `json:"logging_privacy"`
}

type projectSettings struct {
	Version int
	Logging struct {
		Marker string `yaml:"redaction_marker"`
	}
}

type fieldCatalog struct {
	Version     int
	Credentials []string
	Identifiers []string
	TaxIDs      []string `yaml:"tax_ids"`
}

var (
	markerPattern   = regexp.MustCompile(`^[a-zA-Z0-9_*\[\] -]{1,40}$`)
	invalidSettings = errors.New("invalid or missing .zazzles/settings.yaml logging policy")
	invalidCatalog  = errors.New("invalid or missing .zazzles/policies/redacted-fields.yaml field catalog")
	invalidTemplate = errors.New("invalid logging declaration or unreviewed field")
)

// LoggingCheck emits the exact --checks input. It never takes field values,
// executes templates, edits sources or awards verification credit.
func LoggingCheck(repository, requestPath string) (any, error) {
	const limit = 64 << 10
	var req loggingRequest
	raw, err := readBoundedRequest(requestPath, limit)
	if err != nil || strictJSON(raw, &req, &budget{}) != nil || checkExactKeys(raw, reflect.TypeFor[loggingRequest](), true) != nil {
		return nil, errors.New("invalid logging-check request")
	}
	root, err := os.OpenRoot(repository)
	if err != nil {
		return nil, errors.New("cannot open target repository")
	}
	defer root.Close()
	var settings projectSettings
	if !loadPolicy(root, ".zazzles/settings.yaml", &settings) || settings.Version != 1 {
		return nil, invalidSettings
	}
	marker := settings.Logging.Marker
	if !markerPattern.MatchString(marker) || strings.TrimSpace(marker) != marker {
		return nil, invalidSettings
	}
	var catalog fieldCatalog
	if !loadPolicy(root, ".zazzles/policies/redacted-fields.yaml", &catalog) || catalog.Version != 1 ||
		catalog.Credentials == nil || catalog.Identifiers == nil || catalog.TaxIDs == nil {
		return nil, invalidCatalog
	}
	allowed := map[string]bool{}
	for _, group := range [][]string{catalog.Credentials, catalog.Identifiers, catalog.TaxIDs} {
		for _, key := range group {
			if !loggingField.MatchString(key) || allowed[key] {
				return nil, invalidCatalog
			}
			allowed[key] = true
		}
	}
	if !strings.HasPrefix(req.ID, loggingPrefix) || req.ID == loggingPrefix || !safeLabel(req.ID, 128) || !req.Selector.valid() ||
		len(req.Fields) < 1 || len(req.Fields) > 12 || len(req.Template) > 1024 {
		return nil, invalidTemplate
	}
	fields := slices.Clone(req.Fields)
	slices.Sort(fields)
	// Keep assignments separate from reviewed constant prose. Each right
	// hand side must be exactly one slot, never an inline marker or suffix.
	for token := range strings.SplitSeq(req.Template, " ") {
		if label, slot, ok := strings.Cut(token, "="); ok {
			if !loggingField.MatchString(label) || !strings.HasPrefix(slot, "{{") || !strings.HasSuffix(slot, "}}") || !loggingField.MatchString(slot[2:len(slot)-2]) {
				return nil, invalidTemplate
			}
		} else if strings.ContainsAny(token, "{}") {
			return nil, invalidTemplate
		}
	}
	event := req.Template
	for n, key := range fields {
		if !allowed[key] || n > 0 && key == fields[n-1] {
			return nil, invalidTemplate
		}
		event = strings.ReplaceAll(event, "{{"+key+"}}", marker)
	}
	// The event grammar excludes braces, so unresolved or malformed slots fail.
	if !loggingEvent.MatchString(event) {
		return nil, invalidTemplate
	}
	declaration := loggingDeclaration{ID: req.ID, Selector: req.Selector, Kind: "logging_privacy", Fields: fields}
	declaration.Policy.Event = event
	checks := []loggingDeclaration{declaration}
	encoded, err := json.Marshal(checks)
	if err != nil || len(encoded)+1 > limit {
		return nil, invalidTemplate
	}
	return checks, nil
}

// Reject symlink components and non-regular files before opening a policy.
// Never surface decoder diagnostics that include user-provided content.
func loadPolicy(root *os.Root, name string, dst any) bool {
	for i, c := range name {
		if c == '/' {
			info, err := root.Lstat(name[:i])
			if err != nil || !info.IsDir() {
				return false
			}
		}
	}
	const limit = 64 << 10
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return false
	}
	f, err := root.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(raw) > limit {
		return false
	}
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if dec.Decode(&doc) != nil || !policyNode(&doc, 0) || dec.Decode(&yaml.Node{}) != io.EOF {
		return false
	}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	return strict.Decode(dst) == nil
}

func policyNode(n *yaml.Node, depth int) bool {
	if depth > 5 || n.Anchor != "" || n.Kind == yaml.AliasNode || n.Style&yaml.TaggedStyle != 0 {
		return false
	}
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode, yaml.MappingNode:
		for _, child := range n.Content {
			if !policyNode(child, depth+1) {
				return false
			}
		}
		return true
	case yaml.ScalarNode:
		return n.Tag == "!!str" || depth == 2 && n.Tag == "!!int" && n.Value == "1"
	}
	return false
}
