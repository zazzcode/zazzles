package analysis

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

const LoggingPrivacyKind = "logging_privacy"

const LoggingPrivacyIDPrefix = "logging-privacy:"

var loggingPrivacyKey = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
var loggingPrivacyEvent = regexp.MustCompile(`^[A-Za-z0-9_\[][A-Za-z0-9_ .:/=\[\]*-]{0,127}$`)

// LoggingPrivacyPolicy describes an opted-in operational logging contract.
type LoggingPrivacyPolicy struct {
	ApprovedEvent string `json:"approved_event"`
}

// LoggingArgument contains provenance and coordinates. Only a verified approved literal retains its text.
type LoggingArgument struct {
	LiteralSource string         `json:"-"`
	At            Evidence       `json:"at"`
	LiteralSHA256 string         `json:"literal_sha256,omitempty"`
	Sources       []LoggingInput `json:"sources,omitempty"`
}

type LoggingInput struct {
	Field      string    `json:"field"`
	Source     Evidence  `json:"source"`
	Projection *Evidence `json:"projection,omitempty"`
}

// LoggingOperation is a source-backed call observed by the existing logger binding.
type LoggingOperation struct {
	Call      Evidence          `json:"call"`
	Binding   Evidence          `json:"binding"`
	Arguments []LoggingArgument `json:"arguments"`
	Direct    bool              `json:"direct"`
}

type LoggingPrivacyWitness struct {
	Selector       EntrySelector     `json:"selector"`
	Fields         []string          `json:"fields"`
	ApprovedSHA256 string            `json:"approved_sha256"`
	Outcome        string            `json:"outcome"`
	Operation      *LoggingOperation `json:"operation,omitempty"`
	UseID          string            `json:"use_id,omitempty"`
	Limits         []string          `json:"limits"`
}

func validLoggingSelector(s EntrySelector) bool {
	return s.Kind == "http" && SafeInputPath(s.RegistrationFile) && SafeInputRoute(s.Path) &&
		s.Validate() == nil && regexpLoggingMethod.MatchString(s.Method) &&
		(s.Method != "FILE" || s.Path == "/"+s.RegistrationFile && strings.HasSuffix(s.RegistrationFile, ".php"))
}

var regexpLoggingMethod = regexp.MustCompile(`^[A-Z]{1,12}$`)

func validLoggingCheckID(id string) bool {
	return strings.HasPrefix(id, LoggingPrivacyIDPrefix) && len(id) > len(LoggingPrivacyIDPrefix) && SafeInputLabel(id, 128)
}

func (c Check) ValidLoggingPrivacy() bool {
	if c.Kind != LoggingPrivacyKind || c.LoggingPrivacy == nil || c.Selector == nil ||
		!validLoggingSelector(*c.Selector) || !validLoggingCheckID(c.ID) || c.Validation != "" || c.Protection != "" ||
		!loggingPrivacyEvent.MatchString(c.LoggingPrivacy.ApprovedEvent) {
		return false
	}
	return validLoggingFields(c.Fields)
}

// CheckLoggingDeclarationsJSON rejects duplicate or aliased JSON members
// without altering the legacy check decoder.
func CheckLoggingDeclarationsJSON(data []byte) bool {
	return runJSONTokens(bytes.NewReader(data), reflect.TypeFor[[]Check](), true) == nil
}

func validLoggingFields(fields []string) bool {
	if len(fields) == 0 || len(fields) > 12 {
		return false
	}
	for i, field := range fields {
		if !loggingPrivacyKey.MatchString(field) || slices.Contains(fields[:i], field) {
			return false
		}
	}
	return true
}

func (c Check) MatchesEntry(e EntryPoint) bool {
	s := c.NormalizedSelector()
	if c.Kind == LoggingPrivacyKind && s.Method == "FILE" {
		return e.Kind == "http" && e.HTTP != nil && e.HTTP.Framework == "php" && e.HTTP.Method == "" &&
			e.HTTP.Path == s.Path && e.HTTP.SourcePath == s.RegistrationFile
	}
	return s.Matches(e)
}

func SplitLoggingChecks(checks []Check) (logging, other []Check) {
	for _, check := range checks {
		if check.Kind == LoggingPrivacyKind {
			logging = append(logging, check)
		} else {
			other = append(other, check)
		}
	}
	return logging, other
}

func (r *AnalysisReport) WantsLoggingOperation(e EntryPoint, registration string) bool {
	if r != nil {
		for _, c := range r.LoggingPrivacyChecks {
			if c.MatchesEntry(e) && c.NormalizedSelector().RegistrationFile == registration {
				return true
			}
		}
	}
	return false
}

func (r *AnalysisReport) RecordLoggingOperation(invocation string, op LoggingOperation) {
	if r.LoggingOperations == nil {
		r.LoggingOperations = map[string][]LoggingOperation{}
	}
	ops := r.LoggingOperations[invocation]
	// A second supported attempt is enough to withhold single-operation proof.
	if len(ops) < 2 {
		r.LoggingOperations[invocation] = append(ops, op)
	}
}

func LoggingDigest(s string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))
}

func loggingFieldsObserved(op LoggingOperation, fields []string) bool {
	for _, field := range fields {
		if !slices.ContainsFunc(op.Arguments, func(arg LoggingArgument) bool {
			return slices.ContainsFunc(arg.Sources, func(src LoggingInput) bool { return src.Field == field })
		}) {
			return false
		}
	}
	return true
}

func (r *AnalysisReport) loggingPrivacyWitness(check Check, ctx InvocationContext) *LoggingPrivacyWitness {
	fields := slices.Clone(check.Fields)
	slices.Sort(fields)
	w := &LoggingPrivacyWitness{Selector: check.NormalizedSelector(), Fields: fields,
		ApprovedSHA256: LoggingDigest(check.LoggingPrivacy.ApprovedEvent),
		Limits:         []string{"log_destination_unresolved", "middleware_unresolved"}}
	if len(ctx.LoggingOperations) != 1 {
		return w
	}
	op := ctx.LoggingOperations[0]
	op.Arguments = slices.Clone(op.Arguments)
	for i := range op.Arguments {
		a := &op.Arguments[i]
		if a.LiteralSHA256 != w.ApprovedSHA256 {
			a.LiteralSHA256, a.LiteralSource = "", ""
		}
		a.Sources = slices.DeleteFunc(slices.Clone(a.Sources), func(source LoggingInput) bool {
			return !slices.Contains(fields, source.Field)
		})
		slices.SortFunc(a.Sources, compareLoggingInput)
		a.Sources = slices.CompactFunc(a.Sources, func(a, b LoggingInput) bool { return compareLoggingInput(a, b) == 0 })
		if len(a.Sources) > 24 {
			op.Direct = false
			a.Sources = nil
		}
	}
	w.Operation = &op
	if !op.Direct || len(op.Arguments) > 16 || len(op.Arguments) == 0 {
		return w
	}
	switch {
	case len(op.Arguments) == 1 && op.Arguments[0].LiteralSHA256 == w.ApprovedSHA256 && len(op.Arguments[0].Sources) == 0:
		w.Outcome = "approved_event"
		op.Arguments[0].At.Text = op.Arguments[0].LiteralSource
	case loggingFieldsObserved(op, fields):
		w.Outcome = "declared_input"
		w.UseID, _ = loggingUse(r.Uses, ctx.ID, w)
	}
	if !r.supportedLoggingWitness(ctx, w) {
		w.Outcome, w.UseID = "", ""
		for i := range op.Arguments {
			op.Arguments[i].At.Text = ""
		}
	}
	return w
}

// LoggingCheckPin binds the typed policy to the requested and applied scopes.
type LoggingCheckPin struct {
	ID       string        `json:"id"`
	SHA256   string        `json:"sha256"`
	Selector EntrySelector `json:"selector"`
}

func loggingPolicyDigest(selector EntrySelector, fields []string, approvedSHA string) string {
	raw, _ := json.Marshal(struct {
		Selector EntrySelector
		Fields   []string
		Event    string
	}{selector, fields, approvedSHA})
	return LoggingDigest(string(raw))
}

func LoggingCheckPins(checks []Check) []LoggingCheckPin {
	var pins []LoggingCheckPin
	for _, c := range checks {
		if c.LoggingPrivacy != nil && c.Kind == LoggingPrivacyKind {
			fields := slices.Clone(c.Fields)
			slices.Sort(fields)
			pins = append(pins, LoggingCheckPin{c.ID, loggingPolicyDigest(c.NormalizedSelector(), fields, LoggingDigest(c.LoggingPrivacy.ApprovedEvent)), c.NormalizedSelector()})
		}
	}
	slices.SortFunc(pins, func(a, b LoggingCheckPin) int { return cmp.Compare(a.ID, b.ID) })
	return pins
}

func (s AppliedRunScope) isLoggingCheck(id string) bool {
	_, found := slices.BinarySearchFunc(s.LoggingPrivacy, id, func(pin LoggingCheckPin, id string) int { return cmp.Compare(pin.ID, id) })
	return found
}
