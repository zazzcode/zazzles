package model

import (
	"cmp"
	"strings"
	"time"
)

// PinSet is one set of versions for the pins of a project's requirements files: it takes the fixes
// that Audit names, and every release in it accepts the others. It is information and changes no
// recommendation.
type PinSet struct {
	// Inputs are the requirements files whose pins the set is for.
	Inputs []string `json:"inputs"`
	// Python is the version or line on which the releases fit together, empty when it is unknown.
	// It is a newer line than the project's when only that line has a set.
	Python string `json:"python,omitempty"`
	// Status is found, none or not_known. None is said only after a complete search.
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	// Package and Release name the release behind Reason; File and Line name the line.
	Package string `json:"package,omitempty"`
	Release string `json:"release,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	// Changes are the pins that get another version, those with a fix first.
	Changes []PinChange `json:"changes"`
	// LeftOut are the fixes with which no set was found. Releases between today's and the fix were not
	// tried.
	LeftOut []PinLeftOut `json:"left_out"`
	// Apart are the packages because of which the files are not one environment. Each file that no other one
	// includes then has to fit by itself. It is absent when the files are one environment.
	Apart []PinApart `json:"apart,omitempty"`
	// NotChecked are the parts of the set because of which pip can refuse it: those of which Audit does not know
	// what they need, and with PinNoWheelForPython and PinSourceNeeds those that pip has to build.
	NotChecked []PinNotChecked `json:"not_checked"`
}

// PinApart is a package with different versions in several files. Files are the names of these files. The line
// can stand in a file that one of them includes.
type PinApart struct {
	Package string   `json:"package"`
	Files   []string `json:"files"`
}

// Plans says whether the set moves a package, so that it can be the plan of a project.
func (s *PinSet) Plans() bool { return s != nil && s.Status == PinSetFound && len(s.Changes) > 0 }

// Searched says whether Audit searched for a set, and did not end before that for want of a fact.
func (s *PinSet) Searched() bool {
	return s != nil && (s.Status != PinSetNotKnown || len(s.LeftOut) > 0)
}

// PinChange is a pin that gets another version.
type PinChange struct {
	Package string `json:"package"`
	From    string `json:"from"`
	To      string `json:"to"`
	// Why is fix or needed.
	Why string `json:"why"`
	// Clear says that To was compared with the published advisories of the package and has none. Otherwise
	// Reason says why that is not known. Only a fix that Audit names is taken without it.
	Clear  bool   `json:"clear"`
	Reason string `json:"reason,omitempty"`
	// At are the lines that state the version of today.
	At []PinLine `json:"at,omitempty"`
	// By says why the version of today, or the fix that Audit names, does not fit.
	By []PinBlock `json:"by,omitempty"`
}

// PinLine is a line of a requirements file. With Hashes it also has the hashes of the version.
type PinLine struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Hashes bool   `json:"hashes,omitempty"`
}

// Compare orders lines by file and number.
func (l PinLine) Compare(o PinLine) int {
	return cmp.Or(cmp.Compare(l.File, o.File), cmp.Compare(l.Line, o.Line))
}

// PinLeftOut is a fix that is not in the set, with what blocked it.
type PinLeftOut struct {
	Package string `json:"package"`
	From    string `json:"from"`
	// To is the fix. It is empty for lines that Audit has no fix for, when the set changes the same version in
	// another file.
	To string `json:"to"`
	// At are the lines that keep From, when the files are not one environment. The set can change it in others.
	At []PinLine `json:"at,omitempty"`
	// Reason says why Audit does not know whether the fix fits: condition_unknown when only something
	// that it cannot decide keeps the fix out, such as a condition, a range, an age or an advisory, address when another line installs the package from an
	// address, a limit, or the answer that is missing. It is empty when a complete search found no set.
	Reason string     `json:"reason,omitempty"`
	By     []PinBlock `json:"by"`
}

// PinBlock is a requirement that does not hold, or a problem of a release. A requirement comes from
// a release or from a line of a file.
type PinBlock struct {
	Package string `json:"package,omitempty"`
	Release string `json:"release,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Range   string `json:"range,omitempty"`
	// Of is the package that the range is for, empty for the package of the entry itself. OfPython
	// stands for the Python version; no package has a name with a capital letter.
	Of string `json:"of,omitempty"`
	// Condition is the condition of the requirement when Audit cannot decide it and counted it as true.
	Condition string `json:"condition,omitempty"`
	// Problem says why the release itself cannot be taken.
	Problem string `json:"problem,omitempty"`
}

// PinNotChecked is a pin that stays, a package that no file lists, or a line. Its own needs are not known. With
// PinNoWheelForPython and PinSourceNeeds Audit read and used them, and only the build by pip is open.
type PinNotChecked struct {
	Package string `json:"package,omitempty"`
	Version string `json:"version,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Reason  string `json:"reason"`
	// Source says with PinNoWheel why the source archive does not give the needs either.
	Source string `json:"source,omitempty"`
}

// NeedsRead says that Audit knew what the part needs, and that pip has to build it.
func (n PinNotChecked) NeedsRead() bool {
	return n.Reason == PinNoWheelForPython || n.Reason == PinSourceNeeds
}

// Text is the reason in words, without a full stop.
func (n PinNotChecked) Text() string {
	text := PinReasonText(n.Reason)
	if n.Source != "" {
		source := PinReasonText(n.Source)
		text += ". " + strings.ToUpper(source[:1]) + source[1:]
	}
	return text
}

// Values of PinSet.Status and PinChange.Why.
const (
	PinSetFound    = "found"
	PinSetNone     = "none"
	PinSetNotKnown = "not_known"
	PinFix         = "fix"
	PinNeeded      = "needed"
)

// OfPython is PinBlock.Of for a range of Python versions.
const OfPython = "Python"

// Reasons of a PinSet. A release or index that could not be read passes on the reason of its fact.
const (
	PinNoFixFits        = "no_fix_fits"
	PinPythonUnknown    = "python_unknown"
	PinIncludeUnread    = "include_unread"
	PinInputUnread      = "input_unread"
	PinLineUnread       = "line_unread"
	PinLineContinued    = "line_continued"
	PinTwoVersions      = "two_versions"
	PinConditionUnknown = "condition_unknown"
	PinTries            = "set_tries"
	PinLookups          = "set_limit"
	PinTime             = "set_time"
	PinDigest           = "metadata_digest"
	PinAdvisories       = "advisories_not_checked"
	PinAdvisoryRange    = "advisory_not_compared"
)

// Reasons of a PinNotChecked and problems of a PinBlock.
const (
	PinNoWheel          = "no_wheel"
	PinNoWheelForPython = "no_wheel_for_python"
	PinSourceNeeds      = "source_needs"
	PinAddress          = "address"
	PinNoPins           = "no_pins"
	PinWithdrawn        = "withdrawn"
	PinTooNew           = "too_new"
	PinAgeUnknown       = "age_unknown"
	PinNoRelease        = "no_release"
	PinAffected         = "known_advisory"
)

// Why the source archive of a release without a wheel does not give its needs.
const (
	PinSourceUnclear  = "source_unclear"
	PinSourceUnread   = "source_unreadable"
	PinSourceLimit    = "source_limit"
	PinSourceUnproven = "source_unproven"
)

var pinReasonTexts = map[string]string{
	PinNoFixFits:        "no fix fits together with the other versions",
	PinPythonUnknown:    "the Python version of the project is not known",
	PinIncludeUnread:    "a file that this line includes was not read",
	PinInputUnread:      "the file could not be read",
	PinLineUnread:       "the line could not be read",
	PinLineContinued:    "Audit does not read hashes on lines of their own yet",
	PinTwoVersions:      "the package has two versions in the files",
	PinConditionUnknown: "it depends on something that Audit could not decide",
	PinTries:            "the search reached its limit",
	PinLookups:          "the search reached its limit",
	PinTime:             "the search reached its time limit",
	PinDigest:           "the metadata file does not have the digest that PyPI states",
	PinAdvisories:       "the advisories of its releases were not checked",
	PinAdvisoryRange:    "one of the advisories could not be compared with it",
	PinNoWheel:          "it has no wheel",
	PinNoWheelForPython: "it has no wheel for this Python version",
	PinSourceNeeds:      "it has no wheel, and a build can need something else than its source states",
	PinAddress:          "a line installs it from an address or a path",
	PinNoPins:           "it has no exact versions",
	PinWithdrawn:        "it was withdrawn",
	PinTooNew:           "it is younger than the minimum age",
	PinAgeUnknown:       "its age is not known",
	PinNoRelease:        "it has no release that fits",
	PinAffected:         "it has a known advisory",
	PinSourceUnclear:    "its source archive does not have one clear list of its needs",
	PinSourceUnread:     "its source archive has something that Audit does not read",
	PinSourceLimit:      "its source archive is larger than Audit reads",
	PinSourceUnproven:   "nothing proves that its source archive is the one that PyPI states",

	"advisories_offline":     "the advisories of its releases are not saved and the run was offline",
	"advisories_unavailable": "the source of the advisories gave no answer that could be read",
	"advisories_limit":       "the limit for reading its advisories was reached",
	"metadata_unavailable":   "PyPI gave no answer that could be read",
	"metadata_timeout":       "PyPI did not answer in time",
	"metadata_limit":         "the limit of PyPI requests for one run was reached",
}

// PinReasonText is a reason or a problem of a PinSet in words, without a full stop. A value without words
// blames nobody.
func PinReasonText(reason string) string {
	return cmp.Or(pinReasonTexts[reason], needsReasonTexts[reason], "the reason is not known")
}

// PythonRelease is what PyPI states of one release, as far as a set of versions needs it.
type PythonRelease struct {
	Fetched time.Time `json:"fetched,omitzero"`
	// Needs are the requirements of the release, sorted; nil when they are unknown.
	Needs *[]string `json:"needs,omitempty"`
	// Python is the range of Python versions that the release allows, empty for all.
	Python string `json:"python,omitempty"`
	// Wheels are the tags of PythonWheelTags for the files that are not withdrawn.
	Wheels    []string `json:"wheels,omitempty"`
	Published string   `json:"published,omitempty"`
	Withdrawn bool     `json:"withdrawn,omitempty"`
	// Reason says why Needs is unknown. An entry of an index has neither.
	Reason string `json:"reason,omitempty"`
	// Source says with PinNoWheel why the source archive of the release does not give its needs either.
	Source string `json:"source,omitempty"`
}
