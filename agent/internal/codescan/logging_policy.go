package codescan

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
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

var (
	markerPattern   = regexp.MustCompile(`^[a-zA-Z0-9_*\[\] -]{1,40}$`)
	invalidSettings = errors.New("invalid or missing .zazzles/settings.yaml logging policy")
	invalidTemplate = errors.New("invalid logging declaration, or a field absent from the project list (" + sensitivefields.ProjectFile + ", formerly " + sensitivefields.File + ")")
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
	if sensitivefields.Decode(root, ".zazzles/settings.yaml", &settings) != nil || settings.Version != 1 {
		return nil, invalidSettings
	}
	marker := settings.Logging.Marker
	if !markerPattern.MatchString(marker) || strings.TrimSpace(marker) != marker {
		return nil, invalidSettings
	}
	catalog := sensitivefields.Load(root, nil)
	// The check has no report for a problem, so a file that cannot be used stops it.
	if problem := catalog.Summary().Problem; problem != "" {
		return nil, errors.New(problem)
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
		_, reviewed := catalog.Match(key)
		if !reviewed || !loggingField.MatchString(key) || n > 0 && key == fields[n-1] {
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
