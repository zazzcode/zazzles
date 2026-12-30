package digest

import (
	"path"
	"regexp"
	"strings"
)

// Action classes in the canonical order.
const (
	ClassRuntime  = "runtime-prerequisite"
	ClassRemove   = "remove-unused"
	ClassRefresh  = "refresh-in-range"
	ClassBump     = "bump"
	ClassMajor    = "major"
	ClassParent   = "parent-led"
	ClassOverride = "override"
	ClassReplace  = "replace"
	ClassNone     = "none"
)

// ClassOrder is the canonical class order of digest rows.
var ClassOrder = []string{ClassRuntime, ClassRemove, ClassRefresh, ClassBump, ClassMajor, ClassParent, ClassOverride, ClassReplace, ClassNone}

func classRank(class string) int {
	for i, c := range ClassOrder {
		if c == class {
			return i
		}
	}
	return len(ClassOrder)
}

// Bands, worst first.
var Bands = []string{"critical", "high", "moderate", "low", "unknown"}

func bandRank(band string) int {
	for i, b := range Bands {
		if b == band {
			return i
		}
	}
	return len(Bands) - 1
}

// normalBand maps an ordering band or tool severity to one of the five bands.
func normalBand(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "critical":
		return "critical"
	case "high":
		return "high"
	case "moderate", "medium":
		return "moderate"
	case "low", "info", "none":
		return "low"
	default:
		return "unknown"
	}
}

func worse(a, b string) string {
	if a == "" {
		return b
	}
	if b != "" && bandRank(b) < bandRank(a) {
		return b
	}
	return a
}

// Note codes, the closed list of specifications 01 to 05.
const (
	NotePartialReplace        = "partial_replace"
	NoteUsageInconclusive     = "usage_inconclusive"
	NoteToolingOnly           = "referenced_by_tooling_only"
	NoteInstallScriptUnknown  = "install_script_unknown"
	NoteNoWithinLineCandidate = "no_within_line_candidate"
	NoteNoWithinLineEvaluated = "no_within_line_evaluated"
	NoteAlternativeLeaves     = "alternative_leaves_unknown"
	NoteStepsDropped          = "residual_steps_dropped"
	// NoteProjectedTree marks a row whose target rests on a projected tree.
	NoteProjectedTree = "projected_tree"
	// NoteIntroducesAffected marks a row chosen over, or offering, a projected release that
	// introduces affected package versions.
	NoteIntroducesAffected = "introduces_affected"
	// NoteClearsUnconfirmed marks a row whose cleared count must be checked; clears.unconfirmed
	// says what.
	NoteClearsUnconfirmed = "clears_unconfirmed"
	// NoteDependencyUndated marks a row that installs a new package without a publish time;
	// ecosystem_detail.undated_dependencies names it.
	NoteDependencyUndated = "dependency_undated"
)

// CommandDeclared is the reason of an override without a command: the project's own declaration is in its way.
const CommandDeclared = "declaration_covers_override"

// Builder reason codes.
const (
	ReasonHigherStep    = "higher_step_available"
	ReasonContradicts   = "route_contradicts_plan"
	ReasonUnattributed  = "unattributed"
	ReasonOther         = "other"
	ReasonNotEvaluated  = "not_evaluated"
	reasonAdmitsLower   = "admits_lower_release"
	commandNoClass      = "no_command_for_class"
	commandNotImpl      = "template_not_implemented"
	commandUnverified   = "template_unverified"
	commandOpaque       = "opaque_declaration"
	commandConflict     = "command_conflicts_earlier_row"
	basisPlan           = "plan"
	basisStep           = "step"
	basisUsage          = "usage"
	setRefresh          = "refresh"
	setParent           = "parent"
	setOverride         = "override"
	groupSelection      = "selection-package"
	groupShared         = "shared-package"
	groupVendored       = "vendored-owner"
	groupUnattributed   = "unattributed"
	usageNotAssessed    = "not-assessed"
	runtimeNeeds        = "needs_recommended"
	runtimeMet          = "met_by_current"
	runtimeExceeds      = "exceeds_recommended"
	runtimeUnknown      = "unknown"
	predictedClears     = "clears"
	predictedAffected   = "affected"
	predictedUnknown    = "unknown"
	hintLikely          = "likely"
	hintUnlikely        = "unlikely"
	hintUnknown         = "unknown"
	changeMajor         = "major"
	changeUnknown       = "unknown"
	changeNone          = "none"
	alternativeWithin   = "within-line"
	alternativeMinimum  = "minimum"
	alternativeFull     = "full-coverage"
	coverageUnknown     = "unknown"
	reasonCodeMaxLength = 64
)

var reasonCode = regexp.MustCompile(`^[a-z0-9_]+$`)

// code reduces an evaluator reason to a code: cut at the first ":" (and at a space), lower
// case, and anything outside [a-z0-9_] replaced, so no version or package text survives.
func code(reason string) string {
	reason, _, _ = strings.Cut(reason, ":")
	reason, _, _ = strings.Cut(strings.TrimSpace(reason), " ")
	reason = strings.ToLower(reason)
	if strings.HasPrefix(reason, "admits_") {
		return reasonAdmitsLower
	}
	var b strings.Builder
	for _, r := range reason {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if len(out) > reasonCodeMaxLength {
		out = out[:reasonCodeMaxLength]
	}
	if out == "" || !reasonCode.MatchString(out) {
		return "unknown"
	}
	return out
}

var pythonSeparators = regexp.MustCompile(`[-_.]+`)

// NormalizeName normalizes a package name for a record ID: npm and pnpm keep the name as
// written, scope included; Python follows PEP 503; Composer is lower-case vendor/name.
func NormalizeName(ecosystem, name string) string {
	switch ecosystem {
	case "python":
		return pythonSeparators.ReplaceAllString(strings.ToLower(name), "-")
	case "composer", "php":
		return strings.ToLower(name)
	default:
		return name
	}
}

// DependencyID is dep:<manifest path>:<normalized name>; the manifest path is relative to the
// repository root with / separators.
func DependencyID(ecosystem, manifestPath, name string) string {
	return "dep:" + manifestPath + ":" + NormalizeName(ecosystem, name)
}

// ManifestPath joins the project directory with a route's project-relative manifest. A route without
// one has the default manifest of the ecosystem; without a default the path is the directory.
func ManifestPath(ecosystem, dir, manifest string) string {
	if manifest == "" {
		manifest = manifestName(ecosystem)
	}
	return path.Join(dir, manifest)
}

func runtimeID(dir, runtime string) string { return "rt:" + dir + ":" + runtime }
func setID(dir, name string) string        { return "set:" + dir + ":" + name }
func packageID(dir, set, ecosystem, name string) string {
	return "pkg:" + dir + ":" + set + ":" + NormalizeName(ecosystem, name)
}
func sharedGroupID(dir, name string) string    { return "res:" + dir + ":shared:" + name }
func vendoredGroupID(dir, owner string) string { return "res:" + dir + ":vendored:" + owner }
func unattributedID(dir string) string         { return "res:" + dir + ":unattributed" }
