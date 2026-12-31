// Package schema loads the embedded JSON Schemas of the audit bundle files and validates
// documents against them with a validator for a fixed keyword subset.
package schema

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"

	files "github.com/zazzcode/zazzles/audit/schema"
)

// The schema files, one per JSON document a bundle holds.
const (
	Findings        = "zazzles.audit.v1.schema.json"
	Remediation     = "zazzles.audit.remediation.v1.schema.json"
	Run             = "zazzles.audit.run.v1.schema.json"
	CandidateInputs = "zazzles.audit.candidate-inputs.v1.schema.json"
	Dependency      = "zazzles.audit.dependency.v1.schema.json"
	Usage           = "zazzles.audit.usage.v1.schema.json"
	// Inventory describes the inventory Audit wrote for a project without a lockfile.
	Inventory = "zazzles.audit.inventory.v1.schema.json"
	// RemediationPlan describes remediation-plan.json, the record of the remediation plan.
	RemediationPlan = "zazzles.audit.remediation-plan.v1.schema.json"
	// RemediationWork describes remediation-work.json, what became of the planned pull requests.
	RemediationWork = "zazzles.remediation.plan-work.v2.schema.json"
	// Comparison, ComparisonObjective and ComparisonContext describe audit compare output, its
	// objective, and the --comparison-context declaration and saved capture.
	Comparison          = "zazzles.audit.comparison.v1.schema.json"
	ComparisonObjective = "zazzles.audit.comparison-objective.v1.schema.json"
	ComparisonContext   = "zazzles.audit.comparison-context.v1.schema.json"
	// Evidence describes evidence.json, the run evidence companion.
	Evidence = "zazzles.audit.evidence.v1.schema.json"
	// ComparisonEvidence describes audit compare --format evidence.
	ComparisonEvidence = "zazzles.audit.comparison-evidence.v1.schema.json"
	// RuntimeSchedules describes the runtime schedule snapshot raw/run.json holds inline.
	RuntimeSchedules = "zazzles.audit.runtime-schedules.v1.schema.json"
	// RuntimeLifecycle describes the runtime_lifecycle object raw/run.json holds inline, and
	// RuntimeObservation a --runtime-evidence record.
	RuntimeLifecycle   = "zazzles.audit.runtime-lifecycle.v1.schema.json"
	RuntimeObservation = "zazzles.audit.runtime-observation.v1.schema.json"
	// SupportDates describes the support date snapshot of libraries and frameworks.
	SupportDates = "zazzles.audit.support-dates.v1.schema.json"
)

// identifiers maps each document's `schema` value to its schema file.
var identifiers = map[string]string{
	"zazzles.audit/v1":                      Findings,
	"zazzles.audit.remediation/v1":          Remediation,
	"zazzles.audit.run/v1":                  Run,
	"zazzles.audit.candidate-inputs/v1":     CandidateInputs,
	"zazzles.audit.dependency/v1":           Dependency,
	"zazzles.audit.usage/v1":                Usage,
	"zazzles.audit.inventory/v1":            Inventory,
	"zazzles.audit.remediation-plan/v1":     RemediationPlan,
	"zazzles.remediation.plan-work/v2":      RemediationWork,
	"zazzles.audit.comparison/v1":           Comparison,
	"zazzles.audit.comparison-objective/v1": ComparisonObjective,
	"zazzles.audit.comparison-context/v1":   ComparisonContext,
	"zazzles.audit.evidence/v1":             Evidence,
	"zazzles.audit.comparison-evidence/v1":  ComparisonEvidence,
	"zazzles.audit.runtime-schedules/v1":    RuntimeSchedules,
	"zazzles.audit.runtime-lifecycle/v1":    RuntimeLifecycle,
	"zazzles.audit.runtime-observation/v1":  RuntimeObservation,
	"zazzles.audit.support-dates/v1":        SupportDates,
}

// ForIdentifier returns the schema file of a document's `schema` value.
func ForIdentifier(identifier string) (string, bool) {
	name, ok := identifiers[identifier]
	return name, ok
}

// IdentifierFor returns the `schema` value of the documents a schema file describes.
func IdentifierFor(name string) string {
	for identifier, file := range identifiers {
		if file == name {
			return identifier
		}
	}
	return name
}

// Names lists the embedded schema files in byte order.
func Names() []string {
	entries, _ := fs.ReadDir(files.Files, ".")
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names
}

// Raw returns the bytes of an embedded schema file.
func Raw(name string) ([]byte, error) { return fs.ReadFile(files.Files, name) }

var (
	compiled   = map[string]*Schema{}
	compiledMu sync.Mutex
)

// Load compiles an embedded schema once.
func Load(name string) (*Schema, error) {
	compiledMu.Lock()
	defer compiledMu.Unlock()
	if s := compiled[name]; s != nil {
		return s, nil
	}
	data, err := Raw(name)
	if err != nil {
		return nil, err
	}
	s, err := Compile(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	compiled[name] = s
	return s, nil
}

// Validate checks a document against the named embedded schema.
func Validate(name string, document []byte, mode Mode) error {
	s, err := Load(name)
	if err != nil {
		return err
	}
	return s.Validate(document, mode)
}

// runShape is the part of raw/run.json that selects the validation mode and the files.
type runShape struct {
	AdvisoryEvidence *struct {
		Path string `json:"path"`
	} `json:"advisory_evidence"`
	CandidateInputs *struct {
		Path string `json:"path"`
	} `json:"candidate_inputs"`
	Remediation *struct {
		Path string `json:"path"`
	} `json:"remediation"`
	CandidateEvaluationVersion *int `json:"candidate_evaluation_version"`
	ComparisonContext          *struct {
		Path string `json:"path"`
	} `json:"comparison_context"`
	RuntimeSchedules *struct {
		Snapshot json.RawMessage `json:"snapshot"`
	} `json:"runtime_schedules"`
	SupportDates *struct {
		Snapshot json.RawMessage `json:"snapshot"`
	} `json:"support_dates"`
	RuntimeLifecycle json.RawMessage `json:"runtime_lifecycle"`
	Dependencies     *struct {
		Path string `json:"path"`
	} `json:"dependencies"`
	Projects []struct {
		Inventory *struct {
			Path string `json:"path"`
		} `json:"inventory"`
		UsageEvidence *struct {
			Path string `json:"path"`
		} `json:"usage_evidence"`
	} `json:"projects"`
}

// ModeFor chooses the mode from a bundle's own run.json: current when the layout is the
// single-copy one and the evaluator is the given one or absent, else legacy.
func ModeFor(run []byte, evaluator int) Mode {
	var shape runShape
	if json.Unmarshal(run, &shape) != nil || oldLayout(shape) {
		return Legacy
	}
	if v := shape.CandidateEvaluationVersion; v != nil && *v != evaluator {
		return Legacy
	}
	return Current
}

func oldLayout(shape runShape) bool {
	return shape.AdvisoryEvidence != nil && shape.AdvisoryEvidence.Path == "raw/enrichment.json" ||
		shape.CandidateInputs != nil && !strings.HasSuffix(shape.CandidateInputs.Path, ".gz")
}
