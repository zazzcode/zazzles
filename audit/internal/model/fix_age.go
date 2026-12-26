package model

import (
	"fmt"
	"slices"
	"strings"
)

// ReleaseAgeUnknown is the reason of a release whose age cannot be told.
const ReleaseAgeUnknown = "release_age_unknown"

// TooNew is a release that clears advisories and is younger than the minimum release age.
type TooNew struct {
	Target string `json:"target"`
	// Change is the step from the installed version.
	Change string `json:"change"`
	// Published is a time at or after the publication, and InstallableAt when the release has the minimum age.
	Published     string `json:"published"`
	InstallableAt string `json:"installable_at"`
	// Clears has the first ID of each advisory that the release clears.
	Clears []string `json:"clears"`
}

// ClearsID reports whether the release clears an advisory. No release clears none.
func (t *TooNew) ClearsID(id string) bool { return t != nil && slices.Contains(t.Clears, id) }

// maxNamedAdvisories bounds the IDs that a text about a release names.
const maxNamedAdvisories = 5

// TooNewRow is one row of the list of fixes that are too new to install, "" when the library has none.
func TooNewRow(l Library) string {
	t := l.Fix.TooNew
	if t == nil {
		return ""
	}
	return fmt.Sprintf("%s was published %s and can be installed from %s (%s; %s)", codeSpan(l.Name+" "+t.Target), codeSpan(t.Published), codeSpan(t.InstallableAt), clearsText(l), besideText(l.Fix))
}

// FixAgeText says beside a package what is known about the age of its fix, "" when there is nothing to say.
func FixAgeText(l Library) string {
	if t := l.Fix.TooNew; t != nil {
		text := fmt.Sprintf("Too new to install: %s was published %s and can be installed from %s. It %s; %s.", codeSpan(t.Target), codeSpan(t.Published), codeSpan(t.InstallableAt), clearsText(l), besideText(l.Fix))
		if l.Fix.AgeReason != "" {
			text += " " + unknownAge
		}
		return text
	}
	if l.Fix.AgeReason != "" {
		return unknownAge
	}
	return ""
}

const unknownAge = "The publish time of the target is not known, so the target can be younger than the minimum release age."

func clearsText(l Library) string {
	noun := "advisories"
	if len(l.Advisories) == 1 {
		noun = "advisory"
	}
	return fmt.Sprintf("clears %d of %d %s", len(l.Fix.TooNew.Clears), len(l.Advisories), noun)
}

// besideText compares the release that is too new with the fix target.
func besideText(f Fix) string {
	if f.Target == "" {
		return "no older release is a fix target"
	}
	var open []string
	for _, id := range f.Unresolved {
		if f.TooNew.ClearsID(id) {
			open = append(open, codeSpan(id))
		}
	}
	if len(open) == 0 {
		return "the fix target " + codeSpan(f.Target) + " clears the same"
	}
	if more := len(open) - maxNamedAdvisories; more > 0 {
		open = append(open[:maxNamedAdvisories], fmt.Sprintf("%d more", more))
	}
	return "of these, the fix target " + codeSpan(f.Target) + " leaves open " + strings.Join(open, ", ")
}

func codeSpan(s string) string { return "`" + strings.ReplaceAll(CleanText(s), "`", "'") + "`" }
