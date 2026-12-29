package planpage

import (
	"fmt"
	"strings"

	plan "github.com/zazzcode/zazzles/internal/remediationplan"
)

// The sentences that stand once, or that more than one part of the page prints.
const (
	// agentIsBehind stands in an element of its own, so that it can be taken away as a whole.
	agentIsBehind = "The remediation Agent does not work from this page yet. It takes its steps and their order from Audit's other files, so " +
		"its pull requests can be grouped and ordered in another way than here. Read what each one says it stands on before you merge it."
	agentIgnoresMark = `The remediation Agent does not know the mark "needs your word" yet: see section 1.`

	notInRecord   = "Not in this record."
	notWorkedOut  = "Not worked out for this part alone"
	notAtThisTime = "Not known at this stage."
	restNotKnown  = "The rest is not known at this stage."
	noStatedLines = "The versions of this project state no line, so the plan cannot say which step is likely to need a code change."
	codeHint      = ", so code changes are likely. That is a hint from the version numbers."
	pinsAreSome   = "This table lists only the affected packages for which Audit's search found a release with a fix. " +
		"An affected package without one is not in it, and it can be the most severe of all."
	nothingOpen = "Nothing of what Audit found, when every planned pull request is merged and holds. Run Audit again after the work to confirm."
	derivedStop = "These are the steps of Audit's plan that stay inside their line. Audit did not search again with that limit, " +
		"so a smaller or a forced step inside a line can be missing."
	onlyIfYouStop = "Only if you stop here. Leave it out if you go on to the major upgrade."
	onlyIfYouGoOn = "Belongs to the second place to stop (Option B). Leave it out if you stop at the first."
	affectedOpen  = "how many are affected today was not worked out"
	moreThanToday = "more is counted as cleared than is affected today"
	mergeOnlyOne  = "Merge only one stack"
	markOfRaise   = "The mark comes from the change of the runtime that it stands on."
	markOfUpgrade = "The mark comes from the major upgrade that it stands on."
	unstatedMajor = "Treated as a major upgrade: whether its steps leave their version line is not known from the versions. You approve it by merging its pull requests."
	insideMajor   = "Treated as a major upgrade only because Option A does not have it: none of its steps leaves its version line. You approve it by merging its pull requests."
	noStepNeedsIt = "No step is known to need it, so it stands beside the stack."
	// listNotWhole holds when nobody asked the list, when it answered for some advisories only, and when nothing
	// that is saved shows that it answered.
	listNotWhole = "The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it."
	// exploitedOtherName stands where section 5 has no package by the name that the advisory's report gave.
	exploitedOtherName = "Section 5 has no package of this name and version. It can stand there under the name of the installed copy."
	// Values that can be open without an entry of their own, or that say more than their reason.
	exploitedNotKnown = "Where the state is not known, the saved data does not say whether that version stays open."
	todayNotKnown     = "Whether that is the runtime that the project uses today is not known: which line it uses today is not in the saved data."
	workedOutOnThat   = "What the plan clears was worked out on that line only."
	notForToday       = "It was not worked out for the runtime of today."
	judgedLineMissing = "on a line that is not known: Audit saved no version for it."
	ageNotKnown       = "Whether Audit applied a minimum age is not known: nothing is saved about it."
	staysOpenCut      = "The counts have all that Audit found, but the list does not: a package that stays open can be missing by name, or without its advisories."
)

// openWords says why a value is not known.
var openWords = map[string]string{
	plan.ReasonPackageManagerDecides:      "Not known before the package manager runs.",
	plan.ReasonValueNotRead:               "The text that stands in the file today is not in the saved data.",
	plan.ReasonLineNotStated:              "Whether this leaves the line is not known from the two versions.",
	plan.ReasonRuntimeNotStated:           "Which runtime the project uses today is not in the saved data.",
	plan.ReasonRuntimeRequirementUnknown:  "The runtime that the release needs was not read.",
	plan.ReasonRuntimeRequirementNotSaved: "Audit judged the release on the suggested runtime and saved nothing for today's.",
	plan.ReasonRuntimeAboveTarget:         "The release needs a newer runtime than the suggested one.",
	plan.ReasonPublisherNotRead:           "The publisher of the build is not read.",
	plan.ReasonClearsUnconfirmed:          "Not confirmed: an affected version can still be installed after the step.",
	plan.ReasonJudgedWithWholePlan:        "Judged with all steps of the plan in place, also those that leave their line.",
	plan.ReasonRangeNotRead:               "Whether a library accepts this version is not known: its range could not be read.",
	plan.ReasonListCut:                    "The saved list is cut, so this is not complete.",
	plan.ReasonBesideNotBalanced:          "Severity, open entries and dates are left out for this project: their sums did not hold.",
	plan.ReasonRangeJudgedBeforePlan:      "Compared with what the libraries accept today, not after the plan.",
	plan.ReasonCommandCoversMore:          "The printed command changes more than this step.",
	plan.ReasonCountNotWorkedOut:          "Not worked out for this part alone.",
}

// noPlanWords says why a project has no ordered plan.
var noPlanWords = map[string]string{
	plan.NoPlanProjectNotAudited:          "Audit did not audit this project.",
	plan.NoPlanEvaluationUnsupported:      "Audit cannot work out recommendations for this project.",
	plan.NoPlanRecommendationsNotComputed: "This run has no recommendations. Run Audit with " + code("--remediation-facts") + " to ask for them.",
	plan.NoPlanDigestUnbalanced: "Audit wrote no rows for this project: a count did not add up, or a record was too large. " +
		"The smaller plan in " + code("remediation.json") + " is not shown in its place.",
	plan.NoPlanNothingAffected: "No affected dependency was found, so there is nothing to plan.",
	plan.NoPlanPinsWithoutOrder: "Audit found fixed releases for single pinned packages and no order for them. " +
		"What must move together is not known.",
	plan.NoPlanNoStepFound: "Audit looked for repairs and found none.",
	plan.NoPlanNotPlaced: "Audit found steps for this project and could not put them into an order that holds. " +
		"This concerns this project only.",
	plan.NoPlanEvidenceIncomplete: "The saved data was not enough for a plan.",
}

// checkWords names the check that failed when a plan could not be placed.
var checkWords = map[string]string{
	plan.CheckInput:   "A step is not complete.",
	plan.CheckRuntime: "Steps need two different runtimes.",
	plan.CheckUnits:   "A step needs two pull requests that do not stand on each other.",
	plan.CheckNeeds:   "A step would stand where something that it needs is missing.",
	plan.CheckBalance: "A step or a count is missing or was counted twice.",
}

// markText is what the page shows for a mark. AsksForWord decides the tag and the line below the tree.
type markText struct {
	Tag, Class  string
	Sentence    string
	AsksForWord bool
}

var markWords = map[string]markText{
	plan.MarkRuntime: {"Needs your word", "word",
		"Today the remediation Agent does not ask before it raises a runtime, unless stricter instructions apply. Its pull request does not carry this mark.", true},
	plan.MarkForcedVersion: {"Needs your word", "word",
		"Today the remediation Agent does not ask before it applies a forced version, unless stricter instructions apply. Its pull request does not carry this mark.", true},
	plan.MarkMigration: {"Major upgrade", "b",
		"A major upgrade: at least one step leaves its version line. You approve it by merging its pull requests.", false},
}

// formWords is the first line of a project: which form its plan has.
var formWords = map[string]string{
	plan.ShapeOneStack:       "One recommended plan.",
	plan.ShapeMigrationAlone: "One recommended plan.",
	plan.ShapeMigrationOnTop: "One recommended plan with one option: a place to stop below the major upgrades.",
	plan.ShapeFork:           "Two separate plans that share their first pull requests. You merge one of them.",
	plan.ShapeNone:           "No plan.",
}

// decideWords says what is to decide where there is a plan. A stack with a mark that asks for a word has something to
// answer, so it gets stackWithWord instead.
var decideWords = map[string]string{
	plan.ShapeOneStack:       "Nothing to decide: there is one stack.",
	plan.ShapeMigrationAlone: "One decision: whether the major upgrade is merged.",
	plan.ShapeMigrationOnTop: "No option to choose: you decide how far up to merge.",
	plan.ShapeFork:           "One decision: which option stack is merged.",
}

const stackWithWord = "No option to choose: there is one stack."

// lettersOfStops says what the two letters are where one stack has two places to stop.
const lettersOfStops = "Option A and Option B name the two places to stop on this one stack, not two stacks."

// ruleWords is the recommendation. Without a plan there is none. Two rules give another sentence by what they found: majorAlone and
// forkWords.
var ruleWords = map[int]string{
	plan.RuleOneStack:        "Merge the stack from the bottom, as far as its trials hold.",
	plan.RuleGoUp:            "Go up as far as the trials hold: first the upgrades inside their line, then the major upgrade.",
	plan.RuleStopFirst:       "Stop at the first place, if its trial holds. Audit credits the major upgrade with nothing.",
	plan.RuleNothingCompared: "No recommendation at this stage. The rule compares what the parts clear, and Audit has not worked that out.",
}

// majorAlone is the sentence of RuleMigrationAlone by the place that it names.
var majorAlone = map[string]string{
	plan.PlaceOptionB: "Merge the major upgrade, if its trial holds.",
	plan.PlaceOptionA: "Stop at the first place, if its trial holds. Audit credits the major upgrade with nothing.",
	"":                "Do not merge the major upgrade. Audit credits it with nothing.",
}

// notJudged is the sentence of RuleNothingCompared for a fork with an end whose count adds up credits, or
// is not known.
const notJudged = "No recommendation at this stage. The rule for two plans compares two ends that were each judged with all their steps in place, " +
	"and here at least one was not."

// noSeverities is the sentence of RuleNothingCompared for a fork whose two ends were judged.
const noSeverities = "No recommendation at this stage. The rule for two plans compares the severities of what stays open at the end of each, " +
	"and this record does not hold them."

// forkWords is the sentence of RuleFork by the place that it names.
var forkWords = map[string]string{
	plan.PlaceOptionB: "Option B, if its trial holds. Option A if it does not.",
	plan.PlaceOptionA: "Option A, if its trial holds.",
}

const (
	ruleOfClears = "A fixed rule makes this sentence from the plan's numbers. It compares what clears advisories. " +
		"It does not count being on a newer version as a benefit, it counts no forced version, and it does not know how much work a major upgrade is."
	ruleOfFork = "A fixed rule makes this sentence from the plan's numbers. It compares what stays open at the end of each plan, " +
		"forced versions included. It does not count being on a newer version as a benefit, and it does not know how much work a major upgrade is."
)

// statusWords is the support of a line of a runtime, or of who publishes its build.
var statusWords = map[string]string{
	plan.StatusSupported: "supported",
	plan.StatusEnding:    "support ends soon",
	plan.StatusEOL:       "no longer supported",
	plan.StatusUnknown:   "support not known",
}

// exploitedWords is what becomes of an advisory that is known to be exploited.
var exploitedWords = map[string]string{
	plan.ExploitedCleared:  "cleared",
	plan.ExploitedOpen:     "still open",
	plan.ExploitedNotKnown: "not known",
}

// severityWords are the labels of the severities.
var severityWords = map[string]string{
	plan.SeverityCritical: "Critical",
	plan.SeverityHigh:     "High",
	plan.SeverityModerate: "Moderate",
	plan.SeverityLow:      "Low",
	plan.SeverityUnknown:  "Unknown",
}

// noun is what a number counts.
type noun struct{ one, many string }

func (n noun) count(value int) string {
	if value == 1 {
		return "1 " + n.one
	}
	return fmt.Sprintf("%d %s", value, n.many)
}

var countWords = map[string]noun{
	plan.OfAffectedCopies: {"affected copy", "affected copies"},
	plan.OfPackages:       {"affected package", "affected packages"},
}

var (
	stepNoun    = noun{"step", "steps"}
	everyStep   = noun{"step, forced versions included", "steps, forced versions included"}
	forcedNoun  = noun{"forced version", "forced versions"}
	requestNoun = noun{"planned pull request", "planned pull requests"}
	fileNoun    = noun{"file", "files"}
	packageNoun = noun{"package", "packages"}
	releaseNoun = noun{"release", "releases"}
	reasonNoun  = noun{"reason", "reasons"}
	factNoun    = noun{"fact", "facts"}
)

// names are what a statement lists, with the noun that counts them when the list is folded.
type names struct {
	Of    noun
	Items []string
}

func (n names) Title() string { return "All " + n.Of.count(len(n.Items)) }

// identifierMark stands before and after each technical identifier in a text of the page: a path, a
// version, a package, an ID. The template "text" sets what stands between two of them in code.
const identifierMark = "\x01"

func code(identifier string) string {
	if identifier == "" {
		return ""
	}
	return identifierMark + strings.ReplaceAll(identifier, identifierMark, "") + identifierMark
}

func codes(identifiers []string) []string {
	var out []string
	for _, identifier := range identifiers {
		out = append(out, code(identifier))
	}
	return out
}

// span is a piece of a text, in code or not.
type span struct {
	Code bool
	Text string
}

func spans(text string) []span {
	var out []span
	for i, piece := range strings.Split(text, identifierMark) {
		if piece != "" {
			out = append(out, span{i%2 == 1, piece})
		}
	}
	return out
}

// projectAt names a project by its folder. The folder "." alone would read as a full stop.
func projectAt(dir string) string {
	if dir == "." {
		return "the project at the top of the repository (.)"
	}
	return "project " + dir
}

// aboutWords names an open field for a person. The record does not close this set, so a field that is
// not here is printed as the record has it.
var aboutWords = map[string]string{
	"forced":                 "whether a library accepts it",
	"line":                   "its version line",
	"edits.file":             "the file",
	"edits.before":           "the text that stands there today",
	"edits.after":            "the text that is written",
	"edits.target":           "the release",
	"moves":                  "what else moves",
	"moves.line":             "the version line of what it moves",
	"installed_after.file":   "the lockfile",
	"installed_after.digest": "what is installed afterwards",
	"runtime":                "whether today's runtime is enough",
	"runtime.requires":       "the runtime that it needs",
	"clears":                 "what it clears",
}

// words finds the sentence for a word of the record. A word without one is an error of the page: it
// must not be drawn with a hole.
type words struct{ err error }

func (w *words) missing(set string, word any) {
	if w.err == nil {
		w.err = fmt.Errorf("the page has no words for the %s %q", set, fmt.Sprint(word))
	}
}

func say[K comparable, V any](w *words, set string, from map[K]V, word K) V {
	text, ok := from[word]
	if !ok {
		w.missing(set, word)
	}
	return text
}
