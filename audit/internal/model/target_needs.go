package model

import (
	"fmt"
	"slices"
	"strings"
)

// TargetNeeds says which pins of a Python input exclude what a recommended release requires, by
// the list that PyPI states for the release. It is information and changes no recommendation.
type TargetNeeds struct {
	// Inputs are the requirements files or Pipfile.lock that pin the package this way.
	Inputs  []string `json:"inputs"`
	Package string   `json:"package"`
	Version string   `json:"version"`
	// Extras are the extras the pin requests; what they need counts too.
	Extras []string `json:"extras,omitempty"`
	Target string   `json:"target"`
	// Python is the project's Python on which the conditions were decided, empty when unknown.
	Python string `json:"python,omitempty"`
	// Status is known, partial or unknown. Only known with no move says that no listed pin has to move.
	Status string      `json:"status"`
	Reason string      `json:"reason,omitempty"`
	Moves  []NeedsMove `json:"moves,omitempty"`
}

// NeedsMove is one requirement of the release that a pin excludes, or that could not be decided.
type NeedsMove struct {
	Package string `json:"package"`
	Range   string `json:"range"`
	// Pinned is the exact version in the input, empty when the line has none.
	Pinned string `json:"pinned,omitempty"`
	// Constraint is the constraints file that holds the pin, empty for the input itself.
	Constraint string `json:"constraint,omitempty"`
	// Marker is the condition PyPI states for the requirement.
	Marker string `json:"marker,omitempty"`
	// Reason says why it is unknown whether the pin has to move. Empty means that it has to.
	Reason string `json:"reason,omitempty"`
}

// Values of TargetNeeds.Status.
const (
	NeedsKnown   = "known"
	NeedsPartial = "partial"
	NeedsUnknown = "unknown"
)

// Reasons of TargetNeeds. The metadata reasons of the saved answer are passed on as they are.
const (
	NeedsNotPublic       = "not_public"
	NeedsTargetLimit     = "target_limit"
	NeedsTargetTime      = "target_time"
	NeedsNotStated       = "requirements_not_stated"
	NeedsUnreadable      = "requirements_unreadable"
	NeedsInputIncomplete = "input_incomplete"
)

// Reasons of NeedsMove.
const (
	MoveConditionUnknown = "condition_unknown"
	MovePinUnknown       = "pin_condition_unknown"
	MoveNoExactVersion   = "no_exact_version"
	MoveNotComparable    = "not_comparable"
)

var needsReasonTexts = map[string]string{
	NeedsNotPublic:                "the package is not proven to come from the public PyPI, so PyPI was not asked",
	NeedsTargetLimit:              "the limit of PyPI requests for one run was reached",
	NeedsTargetTime:               "the time limit for these PyPI requests was reached",
	NeedsNotStated:                "PyPI states no list for this release, which can also mean that the list is missing",
	NeedsUnreadable:               "PyPI's list has an entry that Audit cannot read",
	NeedsInputIncomplete:          "the input has a line whose package, version or condition Audit cannot read for certain",
	"release_identity_unverified": "PyPI's answer names another release",
	"metadata_missing":            "PyPI's answer is not saved and the run was offline",
	MoveConditionUnknown:          "it is unknown whether its condition holds",
	MovePinUnknown:                "it is unknown whether the condition of the pin holds",
	MoveNoExactVersion:            "the line has no exact version",
	MoveNotComparable:             "the version and the range cannot be compared",
}

// NeedsReasonText is a reason of TargetNeeds or NeedsMove in words, without a full stop. The report and the
// record of the remediation plan both take it from here.
func NeedsReasonText(reason string) string {
	if text := needsReasonTexts[reason]; text != "" {
		return text
	}
	return "PyPI's answer could not be read"
}

// NeedsIntro says what the list is and what it cannot show.
const NeedsIntro = "Pins of the same file that exclude what a recommended Python release requires. The requirements are the list PyPI states for that release. " +
	"This is information: it changes no recommended version. Unknown does not mean that nothing has to move. " +
	"An installed package whose own requirements exclude the recommended release is not found by this."

// NeedsText is one project's requires_moves in words.
type NeedsText struct {
	Dir string
	// Moves, Unknown and Free have one entry per recommended release: with pins to move or to
	// check, with nothing known, and with no listed pin to move.
	Moves, Unknown, Free []string
}

// needsMovesShown bounds the moves one line names; findings.json has them all.
const needsMovesShown = 10

// NeedsTexts words the requires_moves of every project that has them. code marks a name or version.
func NeedsTexts(projects []Project, code func(string) string) []NeedsText {
	var out []NeedsText
	for _, p := range projects {
		if len(p.RequiresMoves) == 0 {
			continue
		}
		t := NeedsText{Dir: p.Dir}
		for _, n := range p.RequiresMoves {
			name := n.Package
			if len(n.Extras) > 0 {
				name += "[" + strings.Join(n.Extras, ",") + "]"
			}
			label := code(name) + " " + code(n.Version) + " → " + code(n.Target) + " (" + code(strings.Join(n.Inputs, ", "))
			if n.Python != "" {
				label += ", Python " + code(n.Python)
			}
			label += ")"
			switch {
			case n.Status == NeedsUnknown:
				t.Unknown = append(t.Unknown, label+": unknown, "+NeedsReasonText(n.Reason)+".")
				continue
			case n.Status == NeedsKnown && len(n.Moves) == 0:
				t.Free = append(t.Free, label)
				continue
			}
			var must, check []string
			for _, m := range n.Moves {
				if text := m.text(code); m.Reason == "" {
					must = append(must, text)
				} else {
					check = append(check, text)
				}
			}
			line := label + ":"
			if len(must) > 0 {
				line += " needs " + limited(must) + "."
			}
			if len(check) > 0 {
				line += " Unknown: " + limited(check) + "."
			}
			if n.Reason != "" {
				line += " Not complete: " + NeedsReasonText(n.Reason) + "."
			}
			if n.Python == "" && slices.ContainsFunc(n.Moves, func(m NeedsMove) bool { return m.Reason == MoveConditionUnknown || m.Reason == MovePinUnknown }) {
				line += " The project's Python is unknown."
			}
			t.Moves = append(t.Moves, line)
		}
		out = append(out, t)
	}
	return out
}

func (m NeedsMove) text(code func(string) string) string {
	text := code(m.Package) + " " + code(m.Range)
	if m.Range == "*" {
		text = code(m.Package) + " in any version"
	}
	if m.Marker != "" {
		text += " if " + code(CleanText(m.Marker))
	}
	if m.Pinned != "" {
		text += ", pinned " + code(m.Pinned)
	}
	if m.Constraint != "" {
		text += " in " + code(m.Constraint)
	}
	if m.Reason != "" {
		text += " (" + NeedsReasonText(m.Reason) + ")"
	}
	return text
}

func limited(texts []string) string {
	shown := texts[:min(len(texts), needsMovesShown)]
	text := strings.Join(shown, "; ")
	if rest := len(texts) - len(shown); rest > 0 {
		text += fmt.Sprintf("; and %d more", rest)
	}
	return text
}

// NeedsCollapsed is the one-line form for a report without room for the list.
func NeedsCollapsed(texts []NeedsText) string {
	moves, unknown := 0, 0
	for _, t := range texts {
		moves, unknown = moves+len(t.Moves), unknown+len(t.Unknown)
	}
	return fmt.Sprintf("Recommended Python releases with other pins to move or to check: %d. With unknown requirements: %d, which does not mean that nothing has to move.", moves, unknown)
}
