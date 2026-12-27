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

// ClearsID reports whether the release clears an advisory.
func (t TooNew) ClearsID(id string) bool { return slices.Contains(t.Clears, id) }

// YoungClears reports whether a release that is too new clears an advisory.
func (f Fix) YoungClears(id string) bool {
	return slices.ContainsFunc(f.TooNew, func(t TooNew) bool { return t.ClearsID(id) })
}

// OnlyYoungClears reports whether a release that is too new clears an advisory that the target leaves open. An
// advisory whose ranges end in different ways can be unresolved though they do not hold the target.
func (l Library) OnlyYoungClears(a Advisory) bool {
	if !l.Fix.YoungClears(a.IDs[0]) || !slices.Contains(l.Fix.Unresolved, a.IDs[0]) {
		return false
	}
	inside, understood := MavenMatchRange(l.Fix.Target, a.Affected)
	return l.Fix.Target == "" || inside || !understood
}

// maxNamedAdvisories bounds the IDs that a text about a release names.
const maxNamedAdvisories = 5

// TooNewRows are the rows of the list of fixes that are too new to install.
func TooNewRows(l Library) []string {
	var rows []string
	for _, t := range l.Fix.TooNew {
		rows = append(rows, fmt.Sprintf("%s was published %s and can be installed from %s (%s%s; %s)", codeSpan(l.Name+" "+t.Target), codeSpan(t.Published), codeSpan(t.InstallableAt),
			stepSize(t.Change, "%s; "), clearsText(l, t), besideText(l, t)))
	}
	return rows
}

// FixAgeText says beside a package what is known about the age of its fix, "" when there is nothing to say.
func FixAgeText(l Library) string {
	var texts []string
	for _, t := range l.Fix.TooNew {
		texts = append(texts, fmt.Sprintf("Too new to install: %s%s was published %s and can be installed from %s. It %s; %s.", codeSpan(t.Target), stepSize(t.Change, " (%s)"),
			codeSpan(t.Published), codeSpan(t.InstallableAt), clearsText(l, t), besideText(l, t)))
	}
	switch {
	case l.Fix.AgeReason == "":
	case l.Fix.Target != "":
		texts = append(texts, unknownAge)
	default:
		texts = append(texts, unknownWithoutTarget)
	}
	return strings.Join(texts, " ")
}

const (
	unknownAge           = "The publish time of the target is not known, so the target can be younger than the minimum release age."
	unknownWithoutTarget = "The publish time of a release that clears a part of the advisories is not known. If it is younger than the minimum release age, an older release can be the fix target."
)

// stepSize writes the size of a step, "" when it is not known.
func stepSize(change, format string) string {
	if change == "" || change == "unknown" {
		return ""
	}
	return fmt.Sprintf(format, change)
}

func clearsText(l Library, t TooNew) string {
	noun := "advisories"
	if len(l.Advisories) == 1 {
		noun = "advisory"
	}
	return fmt.Sprintf("clears %d of %d %s", len(t.Clears), len(l.Advisories), noun)
}

// besideText compares a release that is too new with the fix target.
func besideText(l Library, t TooNew) string {
	f := l.Fix
	if f.Target == "" {
		return "no older release is a fix target"
	}
	target := "the fix target " + codeSpan(f.Target) + stepSize(f.Change, " (%s)")
	var open []string
	for _, a := range l.Advisories {
		if id := a.IDs[0]; t.ClearsID(id) && l.OnlyYoungClears(a) {
			open = append(open, codeSpan(id))
		}
	}
	if len(open) == 0 {
		return target + " clears the same"
	}
	if more := len(open) - maxNamedAdvisories; more > 0 {
		open = append(open[:maxNamedAdvisories], fmt.Sprintf("%d more", more))
	}
	return "of these, " + target + " leaves open " + strings.Join(open, ", ")
}

func codeSpan(s string) string { return "`" + strings.ReplaceAll(CleanText(s), "`", "'") + "`" }
