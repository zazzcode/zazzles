package planpage

import plan "github.com/zazzcode/zazzles/internal/remediationplan"

// This file is the catalog of the page: every statement that depends on the plan, and nothing else. page.html has
// what stands on every page, such as headings. The other files choose a statement and give the names and numbers for
// its places. A statement is a whole sentence, or a name or phrase that fills a place of one. A test refuses words of
// the page in any other Go file.

// The statements that stand once, or that more than one part of the page prints.
const (
	tradeOfForced = "Another library asks for the old version. We force the fixed one and test it. No pull request if the tests fail."
	// ownUpgrade follows one of the two for each forced version that the project declares itself.
	ownUpgrade    = "This also upgrades your own dependency: %s."
	tradeOfUnread = "Whether a library accepts the fixed version is not known. We force it and test it. No pull request if the tests fail."
	noKnownWay    = "No known step. Left for a follow-up."

	notInRecord   = "Not in this record."
	notAtThisTime = "Not known at this stage."
	restNotKnown  = "The rest is not known at this stage."
	noStatedLines = "The versions of this project state no line, so the plan cannot say which step is likely to need a code change."
	pinsAreSome   = "It has only the packages for which Audit found a release with a fix. A package without one can be the most severe."
	nothingOpen   = "Nothing of what Audit found, %s. Run Audit again after the work to confirm."
	nothingElse   = "Nothing else of what Audit found, %s. Run Audit again after the work to confirm."
	onlyIfYouStop = "Only if you stop after Phase 1. Leave it out if you go on to Phase 2."
	affectedOpen  = "how many are affected today was not worked out"
	moreThanToday = "more is counted as cleared than is affected today"
	// listNotWhole holds when nobody asked the list, when it answered for some advisories only, and when nothing
	// that is saved shows that it answered.
	listNotWhole = "The list of known-exploited advisories is not known to have answered for every advisory of this project, so one that is not named here can still be on it."
	// exploitedOtherName stands where the list of what stays open has no package by the name that the advisory's report gave.
	exploitedOtherName = "The list of what stays open has no package of this name and version. It can stand there under the name of the installed copy."
	// Values that can be open without an entry of their own, or that say more than their reason.
	exploitedNotKnown = "Where the state is not known, the saved data does not say whether that version stays open."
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
	plan.ReasonCanBeRefused:               "The package manager can refuse this step, because two packages do not go together.",
	plan.ReasonJudgedWithWholePlan:        "Judged with all steps of the plan in place, also those that leave their line.",
	plan.ReasonRangeNotRead:               "Whether a library accepts this version is not known: its range could not be read.",
	plan.ReasonListCut:                    "The saved list is cut, so this is not complete.",
	plan.ReasonBesideNotBalanced:          "Severity, open entries and dates are left out for this project: their sums did not hold.",
	plan.ReasonRangeJudgedBeforePlan:      "Compared with what the libraries accept today, not after the plan.",
	plan.ReasonCommandCoversMore:          "The printed command changes more than this step.",
	plan.ReasonDeclarationCovers: "There is no command: the package manager refuses to force a version on copies that your own declaration covers, " +
		"and Audit does not write that declaration. Change it by hand, so that it no longer covers the old version.",
	plan.ReasonCountNotWorkedOut: "Not worked out for this part alone.",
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

// forkWords is the recommendation for a fork, by the place that the rule names.
var forkWords = map[string]string{
	plan.PlaceOptionB: "Option B, if its tests pass. Option A if they do not.",
	plan.PlaceOptionA: "Option A, if its tests pass.",
}

// Why there is no recommendation.
const (
	nothingCompared = "The rule compares what the parts fix, and Audit has not worked that out."
	notJudged       = "The rule for two plans compares two ends that were each judged with all their steps in place, and here at least one was not."
	creditsDiffer   = "What Audit credits to Phase 2 and the counts at the two ends do not agree."
	noSeverities    = "The rule for two plans compares the severities of what stays open at the end of each, and this record does not hold them."
)

const (
	ruleOfPhases = "A fixed rule makes this sentence. It compares what fixes advisories, without the forced versions. " +
		"It does not know how much work a major upgrade is."
	ruleOfFork = "A fixed rule makes this sentence. It compares what stays open at the end of each plan, the worst severity first. " +
		"It does not know how much work a major upgrade is."
)

// reasonWords says in a sentence why something stays open. The record does not close this set, so a reason
// that is not here is printed as the record has it.
var reasonWords = map[string]string{
	"no_clearing_release":            "The package has no release with a fix.",
	"no_clearing_release_deprecated": "The package has no release with a fix, and it is no longer maintained.",
	"higher_step_available":          "The planned version still brings it in. A higher version would not.",
	"selected_again":                 "A planned upgrade installs it again.",
	"requires_resolution":            "Which version the package manager then installs is not known.",
	"affected_release":               "An advisory names the newer version too.",
	"release_not_listed":             "An advisory names a fixed version that Audit's list of releases does not have. Run Audit again.",
	"set_ends_worse":                 "The versions that fit the fixed version would bring back a conflict or a vulnerable version of another package.",
	"set_search_limit":               "Another installed package does not accept the fixed version. Audit looked for versions that fit together, and stopped at its limit.",
	"advisory_range_unknown":         "An advisory does not say clearly whether the newer version is affected.",
	"conflicting_dependency":         "Another installed package does not accept the fixed version.",
	"runtime_unbound":                "Whether the runtime of the project is enough for the fixed version is not known.",
	"peer_context_unbound":           "Whether the packages beside it accept the fixed version is not known.",
	"child_routes_unverified":        "What the fixed version brings in was not verified.",
	plan.PinFixTooYoung:              pinTooYoung,
	plan.PinNoFixFound:               pinNoFix,
	plan.PinFixIncomplete:            "The new version fixes its other advisories. It is not known to fix these.",
	"not_in_set":                     "The set of versions does not move it. Audit did not check whether its fix fits.",
}

// reasonBeside are the sentences beside a release that removes some of the advisories. What it would change
// says itself that it has an advisory.
var reasonBeside = map[string]string{
	"affected_release":               "",
	"no_clearing_release":            "No release fixes all advisories.",
	"no_clearing_release_deprecated": "No release fixes all advisories, and the package is no longer maintained.",
}

// runtimeNames are the names that a person does not write with one capital letter.
var runtimeNames = map[string]string{"php": "PHP"}

// statusWords is the support of a line of a runtime, or of who publishes its build.
var statusWords = map[string]string{
	plan.StatusSupported: "supported",
	plan.StatusEnding:    "support ends soon",
	plan.StatusEOL:       "no longer supported",
	plan.StatusUnknown:   "support not known",
}

// checkoutWords is whether the revision is all that was audited, by the state that the run saved.
var checkoutWords = map[string]string{
	"clean":   "no uncommitted changes",
	"dirty":   "with uncommitted changes, so the revision is not all that was audited",
	"no_git":  "the folder has no Git",
	"unknown": "not known whether there were uncommitted changes",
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

var countWords = map[string]noun{
	plan.OfAffectedCopies: {"vulnerable package copy", "vulnerable package copies"},
	plan.OfPackages:       {"vulnerable package", "vulnerable packages"},
}

var (
	stepNoun    = noun{"step", "steps"}
	everyStep   = noun{"step, forced versions included", "steps, forced versions included"}
	forcedNoun  = noun{"forced version", "forced versions"}
	updateNoun  = noun{"update", "updates"}
	majorNoun   = noun{"major upgrade", "major upgrades"}
	removalNoun = noun{"package to remove", "packages to remove"}
	fixNoun     = noun{"fix", "fixes"}
	pinNoun     = noun{"pinned package", "pinned packages"}
	fileNoun    = noun{"file", "files"}
	packageNoun = noun{"package", "packages"}
	releaseNoun = noun{"release", "releases"}
	reasonNoun  = noun{"reason", "reasons"}
	partNoun    = noun{"part", "parts"}
	factNoun    = noun{"fact", "facts"}
)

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

// ---- names ----

const (
	phaseOne     = "Phase 1"
	phaseTwo     = "Phase 2"
	optionA      = "Option A"
	optionB      = "Option B"
	thePlan      = "the plan"
	firstRequest = "the first pull request" // an Option A without a step

	ownUpdates  = "Updates only"
	ownUpgrades = "Upgrades" // the versions do not say whether one is a major upgrade
	ownMajor    = "Major upgrades"
	ownForced   = "Updates and forced versions" // a forced version can leave its line

	cardPlan  = "The plan"
	cardMajor = "The plan · Major upgrade"

	labelRework   = "Rework"
	labelRuntime  = "Runtime"
	labelReview   = "To review"
	labelDecision = "Decision required"
	labelStop     = "If you stop"
	labelOpen     = "Still open"

	rootDirectory    = "Root directory"
	directoryOf      = "%s directory"
	projectAtTop     = "the project at the top of the repository (.)" // the folder "." alone would read as a full stop
	projectIn        = "project %s"
	requestOf        = "Pull request %d of %d"
	requestShortly   = "pull request %d"
	requestInBoth    = "Pull request %d, in both options"
	requestInOne     = "%s, %d of %d"
	requestOfProject = "%s of %s" // of another project of the page
	requestShared    = "%s, also for %s"
	stateShownAt     = "See its state at %s"
	stepNumber       = "Step %d"
	andLast          = "%s and %s"
	andMore          = "%s and %d more"
	withKind         = "%s (%s)" // two parts can stand in one directory
	partHeading      = "%s · %s"
	allOf            = "All %s"
	savedCutMore     = "and %d more, which the saved list left out"
	advisoriesMore   = "%s, and %d more, which the saved list left out"
)

var (
	requestNoun     = noun{"pull request", "pull requests"}
	moreRequestNoun = noun{"more pull request", "more pull requests"}
	advisoryNoun    = noun{"advisory", "advisories"}
	minuteNoun      = noun{"minute", "minutes"}
	hourNoun        = noun{"hour", "hours"}

	thisOne = plural{"this %s", "these %s"}
	thatOne = plural{"that one", "those"}
	themAll = plural{"it", "them"}
)

// How a line about one part of the plan begins.
const (
	saysBoth    = "In both options: "
	saysForStop = "Only for a stop after Phase 1: "
	saysPart    = "%s: "
)

// ---- the head of the page and of a part ----

const (
	revisionOf       = "Revision %s"
	runNotSaved      = "Evidence assessed, scope: not in this record"
	assessedNotKnown = "evidence assessed: not known"
	assessedAt       = "evidence assessed %s"
	scopeOf          = "scope %s"
	auditRun         = "Audit run %s"
	runMade          = "made %s"
	notAudited       = "not audited"
	todayCount       = "%s today"
	todaySeverities  = "%s today (%s)"
	isMonorepo       = "%s is a monorepo."
	partsByDirectory = "%d directories have their own dependencies, and each has its own part below:"
	partsInOne       = "%s has %d kinds of dependencies in one directory."
	eachPart         = "Each has its own part below:"
	partsMixed       = "Its dependencies stand in %d parts below:"
	ofSeverity       = "%d %s"
	ofUnknown        = "%d of unknown severity"
	notKnownInText   = "not known"
	notKnown         = "Not known."
	notKnownBecause  = "Not known: %s."
	notWorkedOut     = "not worked out"
	notBegins        = "Not " // a statement of openWords with it goes on in small letters after a colon
)

// ---- the opening ----

var (
	leadPlan   = words2{"One plan.", "There is nothing to choose between."}
	leadMajor  = words2{"One plan, and it is a major upgrade.", "The plan has no smaller step."}
	leadPhases = words2{"One plan, in two phases.", "Phase 2 builds on Phase 1. All pull requests are prepared. You decide how far to merge."}
)

const (
	leadFork = "Two separate plans. Both are prepared, and you merge one of them."
	// whyOneOnly is why only one option is merged.
	whyOneOnly = "Both write %s, each in another version."
)

// What a phase, an option or the plan fixes.
const (
	fixesNotKnown    = "How much it fixes was not worked out"
	planFixesOpen    = "how much the plan fixes was not worked out"
	ofAll            = "%d of %d"
	fixedCount       = "%s fixed"
	fixesCount       = "Fixes %s"
	fixesAll         = "Fixes all %d"
	fixesTheOne      = "Fixes the one %s"
	fixesMore        = "Fixes %d more: %s"
	bothPhasesFix    = "Both phases fix %s"
	stopOpenNotKnown = "How much stays open was not worked out."
	nothingFound     = "Nothing that Audit found."
	noFixIsMissing   = "No fix of the plan is missing."
)

// The share that a phase or a step has. It stands at the start of a sentence and inside one.
const (
	shareSaid   = "%s."
	shareInBoth = "%s in both options"
	shareSome   = "%d of %s's %s"
	shareOne    = "%s's one fix"
	shareAll    = "all of %s's %d fixes"
)

// What the counts take for fixed although it is not certain stands beside them.
const (
	undecidedOf   = "%s (%s)"
	undecidedStay = "%sThe plan moves %s to %s. The text of this advisory does not settle whether it names that version, and the counts take it for fixed. Severity %s:"
)

// What the best release would change for a package that stays open.
var (
	releaseRemoves = "%s would remove %d of %s."
	releaseAll     = plural{"%[1]s would remove the advisory of today's version.", "%s would remove all %d advisories of today's version."}
	releaseBoth    = "%s would remove both advisories of today's version."
	releaseStays   = plural{"This one stays: %s.", "These stay: %s."}
	releaseNamed   = plural{"It has one of its own: %s.", "It has these of its own: %s."}
	releaseUnsure  = plural{"Audit could not decide about this one: %s.", "Audit could not decide about these: %s."}
)

// What stays open at an end: a count, or a count with its severities.
const (
	openCount      = "%d."
	openSeverities = "%d (%s)."
)

var (
	stopOpen           = plural{"%d stays open.", "%d stay open."}
	stopOpenSeverities = plural{"%d stays open (%s).", "%d stay open (%s)."}
)

var phaseTwoMissing = plural{"The %s of Phase 2 is missing.", "The %s of Phase 2 are missing."}

// How many pull requests there are to review.
const (
	reviewFirst = "%s, the first one for tests."
	reviewMore  = "%s."
	reviewTotal = "%d total for both phases."
	reviewThere = "%s is also for this part, and counts there."
)

var reviewForStop = plural{"%d is only for a stop after Phase 1.", "%d are only for a stop after Phase 1."}

// How much rework to expect.
const (
	reworkLikely   = "Likely."
	reworkNotKnown = "Not known."
	reworkNone     = "None expected."
	reworkHowMuch  = "How much code must change is not known before it is tried."
	staysInside    = "Every package stays within its current major version."
)

const reworkByRaise = "The change to %s can need code changes."

var (
	majorMoves       = plural{"%d package moves to a new major version: %s.", "%d packages move to a new major version: %s."}
	forcedMoves      = plural{"%d forced version crosses a major version.", "%d forced versions cross a major version."}
	majorNotKnown    = plural{"The versions do not say whether %d step is a major upgrade.", "The versions do not say whether %d steps are a major upgrade."}
	moveAcrossInStep = plural{"%d package moves across a version line as part of a step.", "%d packages move across a version line as part of a step."}
	runtimeNeededToo = plural{"%s needs it too.", "%s need it too."}
	supportEndsIn    = plural{"%s, in %d month.", "%s, in %d months."}
)

// What happens to the runtime. The names of a runtime and of its change fill places of other statements.
const (
	runtimeLine        = "%s %s"
	runtimeNewBuild    = "the new build of %s"
	runtimeNew         = "the new %s"
	moveBuild          = "New build of %s"
	moveFromTo         = "%s %s → %s"
	moveTo             = "%s to %s"
	moveNewer          = "A newer %s"
	runtimeNeeded      = "%s," // the first words of the next one
	runtimeNeededBy    = "needed by %s."
	runtimeBecause     = "because %s."
	runtimeAllowed     = "because the project allows %s, and %s."
	runtimeFromFirst   = "Needs %s from Phase 1, for %s."
	runtimeNoChange    = "No change needed."
	runtimeNonePlanned = "No change is planned."
	runtimeUnverified  = "For %d of %d steps it is not known whether today's runtime is enough."
	runtimeNoToday     = "Which %s version the project uses today is not known."
	runtimeStays       = "Stays on %s %s."
	runtimeStaysEnded  = "Stays on %s %s, whose support has ended."
	runtimeStaysEndOn  = "Stays on %s %s, whose support ended on %s."
	runtimeStaysToday  = "Stays on the %s version of today."
	runtimeFrom        = "%s %s, from %s."
	runtimeLowest      = "%s %s is the lowest version that %s allows. Which one runs is not known."
	runtimeTheProject  = "the project"
	runtimeFilesDiffer = "These files name different versions, and Audit takes none of them: %s."
	runtimeMeasured    = "%s %s, from a measured release."
	runtimeOthers      = "Not used, and different: %s."
	runtimeOther       = "%s in %s"
	runtimeOtherSeen   = "%s (measured)"
	runtimeNotUsable   = "%s names %s, which is no exact version line."
	decisionMove       = "%s."
	decisionForced     = "%s: %s."
	supportSaid        = "%s."
	supportEndsOn      = "support of %s %s ends on %s"
	supportEndedOn     = "support of %s %s ended on %s"
	supportEndsSoon    = "%s %s only for a short time"
	supportNoLonger    = "%s %s no longer is"
	supportNew         = "%s is supported"
	supportNewUntil    = "%s is supported until %s"
	easierMaintenance  = "It also makes future upgrades and maintenance easier: %s, and %s."
	runtimeOfProject   = "remediation.json, the runtime of %s"
	releaseAgeOf       = "remediation.json, the release age of %s"
	dependencyRowsOf   = "dependencies.jsonl, the rows of %s"
)

// The recommendation, after the word that begins it.
const (
	recommended      = "Recommended:"
	noRecommendation = "No recommendation yet."

	recommendPlan       = "merge the plan in the order below, as far as its tests pass."
	recommendPhases     = "merge Phase 1 first. Then go on with Phase 2 as far as its tests pass."
	recommendLeaveOut   = "Leave out what Phase 1 marks for a stop there."
	recommendMajor      = "merge the major upgrade, if its tests pass."
	recommendStop       = "stop after Phase 1. Audit credits Phase 2 with no fix."
	recommendStopForced = "stop after Phase 1. Audit credits Phase 2 with no fix, apart from its forced versions."
	recommendNotMajor   = "do not merge the major upgrade. Audit credits it with no fix."
	recommendNotThePlan = "do not merge the plan. Audit credits it with no fix."
)

// The trade between two phases or two options.
const (
	tradePhaseNotKnown = "How much Phase 2 fixes was not worked out."
	tradePhaseFewer    = "With Phase 2 fewer are fixed: %d and not %d."
	tradePhaseFree     = "Phase 2 fixes %d more, and no code change is expected."
	tradePhase         = "Phase 2 fixes %d more, and costs %s."
	tradeOption        = "%s fixes %d more."
	tradeOptionsSame   = "Both fix the same number."
	tradeOptionsOpen   = "Which option fixes more was not worked out."
	costsNothing       = "For %s no code change is expected."
	costsThis          = "%s costs %s."
	costLikely         = "likely code changes"
	costPerhaps        = "perhaps code changes"
	costBuild          = "a new build of %s"
	costRuntime        = "a new %s version"
)

// ---- the path ----

const (
	dotToday      = "Today: %d open"
	dotTodayOpen  = "Today: " + affectedOpen
	dotChoose     = "Choose one option. Merge its pull requests, and close those of the other."
	dotStop       = "You can stop here"
	dotStopFixed  = "You can stop here: %s"
	dotStopNoFix  = "You can stop here: Audit credits %s with no fix."
	dotEnd        = "End of %s"
	dotEndFixed   = "End of %s: %s fixed"
	barOfPlan     = "The plan as a bar"
	barsOfOptions = "The two options as bars"
	barFixed      = "fixed"
	barOpen       = "open"
	barPart       = "%d %s"
	barShows      = "%s: %s"
	stepNoFix     = "Audit credits it with no fix."
	noStepNeeds   = "No step is known to need it."
)

// ---- on what a pull request stands ----

const (
	labelIndependent = "Independent"
	labelStacked     = "Stacked on" // before the link to that one

	// What the work changed below a pull request that is still open.
	belowMerged  = "%s below it is merged. Point this one at the main branch and bring it up to date, if your host did not do it."
	belowNotMade = "%s below it was not made."
	neededByPlan = "The plan says that this one needs it, so read there why."
	thatPull     = "That one"
	isClosed     = "%s was closed."
	mustClose    = "%s has to be closed."
	closeThis    = "Close this one too: it needs that one."

	stepRecommended  = "recommended" // beside the title of a step
	runtimeFindFirst = "First find out which %s version runs. Name it in a version file, or measure it and pass it with %s. Then run Audit again."
	evidenceOption   = "--runtime-evidence"
	runtimeIsEarly   = "It comes early, so problems with the new version show first."
	runtimeShared    = "%s also states the %s version of %s, so they share this pull request."
	runtimeAgain     = "%s also states the %s version of %s, which goes to %s first. Both change the same line, so this pull request is stacked on that one."
	runtimeAlso      = "This also changes the %s version of %s, which %s states too."
	changesHere      = "The %s version changes here too when %s is merged."
	changesHereFor   = "The %s version changes here too when %s is merged for %s."
	upgradeOfRuntime = "the %s upgrade"
	otherChange      = "the other change of %s"
	shareOneRequest  = "%s are linked, so they share one pull request."
	stackedOnTests   = "Stacked by choice of the plan: the tests of the application come first."
)

// Why a pull request stands on another one: a need, a precaution, one line for what comes later, or a choice.
var (
	stackedRuntime  = plural{"%s is stacked on %s, because it needs the new version.", "%s are stacked on %s, because they need the new version."}
	stackedNeed     = plural{"%s is stacked on %s, because it needs %s.", "%s are stacked on %s, because they need %s."}
	stackedUnsure   = plural{"%s is stacked on %s as a precaution: Audit does not know whether it needs %s.", "%s are stacked on %s as a precaution: Audit does not know whether they need %s."}
	stackedLine     = plural{"%s is stacked on %s by choice of the plan, so that a later pull request can stand on both.", "%s are stacked on %s by choice of the plan, so that a later pull request can stand on all of them."}
	stackedByChoice = plural{"Stacked by choice of the plan: it is tested together with the updates below it.", "Stacked by choice of the plan: each is tested together with the updates below it."}
	othersOnUpdates = plural{"The other one is stacked on the updates by choice of the plan.", "The others are stacked on the updates by choice of the plan."}
	othersOnTests   = plural{"The other one is stacked on the tests by choice of the plan.", "The others are stacked on the tests by choice of the plan."}

	areStackedOnIt     = plural{"%s is stacked on it.", "%s are stacked on it."}
	areStackedOn       = plural{"%s is stacked on %s.", "%s are stacked on %s."}
	nothingAbove       = plural{"Nothing is stacked on it, so you can close it alone.", "Nothing is stacked on them, so you can close each one alone."}
	nothingAboveOthers = plural{"Nothing is stacked on the other one, so you can close it alone.", "Nothing is stacked on the others, so you can close each one alone."}
)

// How the pull requests of a part are merged. The last two places are filled with one of the statements below them.
const (
	stackedAll       = "These are stacked branches and stacked pull requests."
	headAfterAnother = "All of these come after %s: %s states the %s version of %s, and the tests of each must pass when it changes."
	mergeThen        = "Then %s."
	mergeNow         = "Now %s."
	buildAbove       = "What is stacked on a closed one must be built again without it, before you merge it."

	mergeOption          = "merge those of the option you choose, each after the one that it names"
	mergeCommonAndOption = "merge the others of both options and those of the option you choose, each after the one that it names"
)

var (
	closeNeedy  = plural{"Close %s too: it needs that one.", "Close %s too: they need that one."}
	buildThis   = plural{"Merge this one only after it was built again without that one.", "Merge this one only after it was built again without those."}
	mergeTrunk  = plural{"Merge pull request %s.", "Merge pull requests %s, in this order."}
	mergeFirst  = plural{"Merge pull request %s first.", "Merge pull requests %s first, in this order."}
	mergeOthers = plural{"merge the other one", "merge the others in any order, each after the one that it names"}
)

// The title of a step.
const (
	titleTests    = "Tests"
	titleForMajor = "%s for the major upgrades"
	titleOnNew    = "%s on the new %s"
	titleForcedOf = "Forced version of %s"
	titleMajorOf  = "Major upgrade of %s"
	titleOneEach  = "%s, one pull request each"
)

// What a box says of the tests and of the change.
const (
	testsFirst    = "tests of the application"
	testsExisting = "existing tests"
	testsNew      = "new tests"
	testsPerhaps  = "new tests if code changes"

	versionMove      = "%s → %s"
	boxTests         = "Makes the tests of the application work, before anything changes."
	boxAcceptsUnread = "Whether a library accepts it is not known."
)

// A decision: what follows from each answer.
const (
	mergeForced        = "fixed, and the tests passed."
	mergeForcedOpen    = "the forced version is in place, and the tests passed. A new audit shows whether it is fixed."
	mergeForcedSome    = "the forced version is in place, and the tests passed. A new audit shows which ones are fixed."
	mergeForcedNoFix   = "the forced version is in place, and the tests passed."
	closeForced        = "it stays open."
	closeForcedOpen    = "the old version stays."
	closeForcedNoFix   = "no fix is missing."
	closeTogether      = "With %s, close %s too."
	buildWithout       = "Without %s, build %s again."
	tradeOfRuntime     = "Your builds and servers then run on %s. All tests of the application run on it first. No merge if they fail."
	mergeRuntime       = "the application runs on %s."
	mergeSupported     = "%s gets security fixes until %s."
	mergeNewest        = "%s gets them until %s."
	shareElsewhere     = "%s for %s"
	stayOnLine         = "you stay on %s %s."
	stayOnUntil        = "you stay on %s %s, without security fixes after %s."
	stayOnToday        = "you stay on the %s version of today."
	stayOnBuild        = "you stay on the %s build of today."
	stayOnLower        = "you stay on %s."
	stayIfMerged       = "if %s is merged, you stay on %s."
	stayIfNext         = "If not, and %s is merged, you stay on %s."
	stayIfNot          = "If not, %s"
	countsOnNew        = "Audit worked the counts of this part out for %s %s, so they can differ."
	countsOnNewNoToday = "Audit worked the counts of this part out for %s %s and does not know the version of today, so they can differ."
)

var (
	closeRuntime   = plural{"Close %s too: %s needs the new version.", "Close %s too: %s need the new version."}
	closeAllForced = plural{"All of them closed: %s is missing.", "All of them closed: %s are missing."}
	closeMissing   = plural{"%s is missing.", "%s are missing."}
)

// ---- what stays open ----

const (
	staysWhole         = "What the whole plan leaves open"
	staysTitle         = "What stays open"
	staysNotKnown      = "Which packages stay open, and why: %s"
	staysAfterBoth     = "Open after %s and after %s"
	staysOnlyAfter     = "Open only after %s"
	staysCopies        = "%s, %s"
	staysJudgedToday   = "What stays open was worked out for %s %s, the version of today."
	staysJudgedLowest  = "What stays open was worked out for %s %s, the lowest version that the project allows."
	staysWaitsRuntime  = "%sFor these the plan also has a step that waits for the change of %s:"
	countedLineMissing = "Audit worked these numbers out for %s, " + judgedLineMissing
	countedOtherLine   = "Audit worked these numbers out for %s %s, and not for the version that the project states today."
	countedNoToday     = "Audit worked these numbers out for %s %s. Which version the project uses today is not known."
)

// ---- what the two options, or the two phases, write differently ----

const (
	bothTitle  = "What %s and %s write differently"
	bothWrite  = "in %s: %s writes %s. %s writes %s." // after the name of the value
	bothToday  = "Today it is %s."
	bothForced = "This is a forced version and not a declaration."
)

// ---- a project without an ordered plan ----

const (
	pinsNone        = "No release with a fix is in the record"
	pinsCount       = "A release with a fix for %s"
	pinsOfAll       = "A release with a fix for %d of %s"
	pinsNotAll      = "This list is not everything."
	pinsLeftDetail  = "It can be the most severe. See the audit report."
	pinsLeftDetails = "They can be the most severe. See the audit report."
)

// A pinned package without a release that is known to fix all of it, by its reason.
const (
	pinTooYoung     = "A release that fixes more is younger than the minimum age."
	pinNoFix        = "Audit found no release with a fix."
	pinIncomplete   = "%s fixes the others. It is not known to fix:"
	pinNotConfirmed = "Audit names %s as the fix and could not confirm it."
)

// What must move together with the releases for the pinned packages.
const (
	pinsNoOrder    = "Audit found fixed releases for single pinned packages and no order for them."
	needsMove      = "%s needs %s. The pin of today is %s."
	needsNoVersion = "%s asks for %s. The line of today has no exact version."
	needsUndecided = "%s asks for %s. Whether the pin must move is not known: %s."
	needsNone      = "For these no other pin must move:"
	needsNotKnown  = "Whether other pins must move with these is not known, because %s:"
	needsNoOrder   = "This is no order. Audit did not ask what the moved packages need in turn, or whether the other pins accept the new releases."
)

// One set of versions for the pins. A cause is a phrase, and the statement around it ends the sentence.
const (
	setTheseFit     = "these versions fit together"
	setEachFits     = "the versions of each file that installs a new one fit together"
	setFits         = "%s on %s."
	setFitsAsRead   = "As far as Audit could read, %s on %s."
	setFitsSoFar    = "As far as Audit could read, %s on %s, but the package manager can refuse them because of %s, which Audit could not check."
	setApart        = "%s are not installed together, because they have different versions of %s."
	setApartOthers  = "Audit did not check whether the other files can be installed."
	setTogether     = "Take them together or not at all."
	setIfAccepted   = "%s, " + plan.IfSetAccepted
	setFixesIt      = "The plan fixes it, " + plan.IfSetAccepted + "."
	setAssumed      = "Where a part of a set can stop the install, they also assume that the package manager accepts the set."
	setBarFixed     = "fixed if accepted"
	setNotListed    = "The package manager chooses the packages that no file lists on the day of the install. Audit did not check them for advisories."
	setMoved        = "It moves because %s."
	setPastFix      = "Audit names an earlier release as the fix. The set has a later one, because %s."
	setNotCompared  = "Whether %s has advisories of its own is not known: %s."
	setAfterRuntime = "It can fit after the change to %s. Run Audit again then."
	setIsLarge      = "large step"
	setWithout      = "%s is not in the set: %s."
	setFitOpen      = "Audit does not know whether %s fits: %s."
	setInTheWay     = "In its way: %s."
	setNone         = "No set of versions fits together with any of the fixes."
	setBlocks       = "With %s no set fits together: %s."
	setNotKnown     = "Audit does not know whether a set fits together: %s."
	setIsIn         = "The set puts %s in %s."
	setFitThere     = "Audit does not know whether %s fits there: %s."
	setNoNeed       = "nothing there asks for another version"
	setStillOpen    = "%s counts as still open."
	needsAreNoOrder = "This is no order."

	setNeeds        = "%s needs %s %s"
	setNeedsRuntime = "%s needs %s %s, and Audit looked for a set on %s"
	setNeedsOwn     = "it needs %s %s"
	setRuntimeOwn   = "it needs %s %s, and Audit looked for a set on %s"
	setNoLater      = "Audit found no later release that can be taken."
	setProblem      = "%s cannot be taken: %s"
	setCondition    = "%s under the condition %s, which Audit could not decide"
	setNoCause      = "it does not fit the other versions"
	setLine         = "line %d of %s"

	// What the warnings say of a set, in place of the shared sentences.
	setNoLines       = "The versions of this project state no line. The only hint at code changes is a new first version number: %s."
	setNoneLarge     = "no step has one"
	setLimits        = "Audit's recommendations for single packages are partial."
	setLimitsReasons = "Audit's recommendations for single packages are partial. Their reasons:"
	setNewClear      = "Each new version of a listed package has none that Audit knows. Nobody checked the packages that no file lists."
	setNewOpen       = "The plan names each new version of a listed package for which this is not known. The others have none that Audit knows. Nobody checked the packages that no file lists."
	setMinAge        = "Each new version of a listed package was at least %s old when Audit looked. Nobody checked the age of the packages that no file lists."
	setNoMinAge      = "Audit looked for the set without a minimum age. Nobody checked the age of its releases."
)

var (
	setSomeLarge = plural{"%d step has one", "%d steps have one"}
	setHashes    = plural{"%s has the hashes of today's version. Write those of the new one.", "%s have the hashes of today's version. Write those of the new one."}
	setLarge     = plural{"The first version number of one changes, so code can need changes: %s.", "The first version number of these changes, so code can need changes: %s."}
	setApartIn   = plural{"%s has different versions in these files:", "%s have different versions in these files:"}
	setKeeps     = plural{"%s keeps %s.", "%s keep %s."}
	setKeepsWhy  = plural{"%s keeps %s, because %s.", "%s keep %s, because %s."}
	setBuilds    = plural{"Audit read what %s needs, but the package manager has to build it on %s, which can fail.", "Audit read what %s need, but the package manager has to build them on %s, which can fail."}

	// In the details, each part with its reason.
	setPartUnread = plural{"Audit does not know what %[2]s needs: %[1]s.", "Audit does not know what these need. The reason for each: %[1]s."}
	setPartBuilds = plural{"Audit read what %[2]s needs, but the package manager has to build it: %[1]s.", "Audit read what these need, but the package manager has to build them. The reason for each: %[1]s."}
)

// asksFor names a library that keeps out a forced version, and the ranges that it asks for.
const asksFor = "%s asks for %s."

var pinsLeft = plural{"%d more has no release with a fix in this list.", "%d more have no release with a fix in this list."}

// ---- the details: each pull request ----

// forcedHolds follows the credit of a forced version that can leave an old copy.
const forcedHolds = "This holds only when no old copy is left after the install: the package manager can leave one and report success. " +
	"The check at the end of the commands, where there is one, lists every copy at a version that Audit does not know to be good. " +
	"Such a copy can also be a newer one that no advisory names. " +
	"Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. " +
	"A copy that is still there counts as open until the next audit."

const (
	numbersCount    = "Every number here counts %s that Audit found, where it names nothing else."
	leavesItsLine   = "leaves its line"
	onToday         = "On the code of today"
	onRequest       = "On %s"
	fixesNothing    = "Nothing by itself."
	rowTests        = "Working tests for the application, so that a later pull request can fail them. Audit did not look for tests."
	sizeOfTests     = "Not known until they are written."
	sizeAtLeast     = "At least %s. " + restNotKnown
	creditJudged    = "%s fixed, judged with all steps of the plan in place."
	creditInOrder   = "Audit credits %s with %s, in Audit's own order."
	creditOfForced  = "Audit credits %s with %s, in Audit's own order. The count at the end includes that."
	creditedStep    = "it"
	needsSteps      = "Needs %s."
	needsRuntime    = "Needs the change of %s first."
	asksForRuntime  = "The release asks for the runtime %s."
	publishedAt     = "Published %s:"
	movesNotKnown   = "What it moves: %s"
	moveKnown       = "%s to %s"
	moveOpen        = "%s to a version that is not known"
	moveAcross      = "%s, across a version line"
	moveByStep      = "%s (by %s)"
	entriesOf       = "%s (%d entries)"
	fileNotKnown    = "a file that is not known"
	removesToday    = "Removes %s (today %s) from %s"
	removes         = "Removes %s from %s"
	adds            = "Adds %s to %s: %s"
	changes         = "%s in %s: %s to %s"
	changesUnread   = "%s in %s: to %s"
	entryForces     = "the entry that forces %s"
	entryForcesHead = "The entry that forces %s"
	declarationToo  = "Your own declaration changes too, because the package manager does not force a version on copies that the declaration covers."
	releaseBehind   = "%s (release %s)"
	releaseByTool   = "release %s; the package manager writes the text"
	releaseNotKnown = "a release that is not known"
	concernsSome    = "For %d of %s: %s This concerns %s."
	concernsOne     = "For this %s: %s This concerns %s."
	lookAt          = "%s: look at %s"
)

var stepsWait = plural{"%s%d step waits for it:", "%s%d steps wait for it:"}

// ---- the warnings ----

const (
	warnAcross     = "Across a line"
	warnRuntime    = "Runtime"
	warnLimits     = "Limits of this plan"
	warnSetParts   = "What can stop the install"
	warnSetApart   = "Files that are not installed together"
	warnNotSeen    = "What the plan cannot see"
	warnTests      = "Tests"
	warnAdvisories = "New advisories"
	warnAToB       = "A does not lead to B"
	warnForced     = "Forced versions"
	warnExploited  = "Known to be exploited"
	warnYoung      = "Under the minimum age"
	warnSize       = "Size"
	warnVersions   = "Other versions than asked for"

	runtimeChange        = "%s."
	runtimeInNoPlan      = "%s: in no plan, so no pull request is planned for it."
	runtimeRaisedByParts = "%d parts of this page raise it. Whether that is one change is not in the saved data."
	runtimeRaisedKnown   = "%d parts of this page raise it. The path of each says whether they share one pull request."
	runtimeNoMove        = "No change of %s is planned."
	runtimeKeepsLine     = "Change the build, keep the line."
	runtimeKeepsLineOf   = "Change the build, keep the line: line %s of %s, %s."
	runtimeToday         = "Today: %s, %s."
	runtimeEndNotKnown   = "The end of its support: %s"
	runtimeBuildToday    = "Its build today is from %s, %s."
	runtimeBuildNew      = "The new build is from %s."
	supportToday         = "Today"
	supportLowest        = "Lowest allowed"
	supportSuggested     = "Suggested"
	supportFallback      = "Another supported line"
	supportOfLine        = "%s: %s, %s (end of support: %s)."
	supportNoToday       = "Which line of %s the project uses today is not in the saved data."

	limitsPartial        = "Audit's search for repairs is partial."
	limitsPartialReasons = "Audit's search for repairs is partial. Its reasons:"
	notSeenText          = "The plan is made from saved dependency data. " +
		"It does not say that the project installs, builds or runs, and it does not see an API that moved to another name."
	testsNotLooked = "Audit did not look for tests."
	advisoriesNew  = notAtThisTime + " A new version can have advisories that the project does not have today."
	aToBNotChecked = "Not checked: whether Option B can still be reached after Option A is merged."
	sizeNotKnown   = "The size of each pull request is not known at this stage."

	exploitedStays      = "The plan does not fix it."
	exploitedStaysBoth  = "No option fixes it."
	exploitedFixedBoth  = "Both options fix it."
	exploitedFixed      = "The plan fixes it."
	exploitedFixIn      = "The fix is in %s: %s."
	exploitedNoState    = "Whether the plan fixes it is not known."
	exploitedEntry      = "%s." // a version of which no state is saved
	exploitedStates     = "%s, %s."
	exploitedAfter      = "after %s: %s"
	exploitedAt         = "%s: %s."
	exploitedPhaseOpen  = "After Phase 1: not worked out for this part alone."
	exploitedNoneListed = "None of the advisories that Audit found for this project is on the list."

	ageNotApplied  = "Audit applies no minimum age here. Nobody checked the age of a target."
	ageMinimum     = "The minimum age of a release is %s. Its source: %s."
	ageMinimumOpen = "The minimum age of a release is not known. Its source: %s."
	ageNonePassed  = "No release was passed over as too young."
	ageNewOpen     = "Nobody checked the age of the packages that an upgrade newly brings in."
	ageHours       = "%s (%s)"

	versionsDoNotFit = "What Audit saved about versions that do not fit together:"
)

var (
	stepsLeaveLine  = plural{"%s%d step leaves its version line, so code changes are likely (a hint from the version numbers):", "%s%d steps leave their version line, so code changes are likely (a hint from the version numbers):"}
	forcedLeaveLine = plural{"%s%d forced version leaves its version line:", "%s%d forced versions leave their version line:"}
	movesAcross     = plural{"%s%d package moves across a version line as part of a step:", "%s%d packages move across a version line as part of a step:"}
	forcedAre       = plural{"%s%d forced version:", "%s%d forced versions:"}
	filesName       = plural{"%d file names %s:", "%d files name %s:"}
	agePassedOver   = plural{"%d release was passed over as too young:", "%d releases were passed over as too young:"}
	forcedNotAsked  = plural{"%s%d forced version. It gives at least one library another version than it asks for.", "%s%d forced versions. Each gives at least one library another version than it asks for."}
	forcedUnread    = plural{"%sWhether a library accepts %d forced version is not known, because its range could not be read.", "%sWhether a library accepts %d forced versions is not known, because its range could not be read."}
)

// ---- the references ----

const (
	scheduleRead        = "The schedule of support of %s, read on %s:"
	scheduleReadOpen    = "The schedule of support of %s, read on a day that is not known:"
	scheduleNoAddress   = "The schedule of support of %s, read on %s: its address is not known."
	scheduleNothing     = "The schedule of support of %s, read on a day that is not known: its address is not known."
	publishedNotKnown   = "Not known"
	releasesWritten     = "%sThe releases that the steps write"
	noStepWritesRelease = "No step writes a release."
	releasesNotListed   = "%sSteps that write a release which the list of this record does not have: %d of %d."
)

// ---- about this page ----

const (
	countsAre        = "Counts are %s"
	countsOf         = "Counts of %s are %s"
	countsCopies     = "installed copies: a package that is installed in two vulnerable versions counts twice."
	countsPackages   = "packages: each vulnerable package counts once."
	countsAssume     = "They assume that every planned pull request passes its tests."
	shareWithPlan    = "A share such as “4 of the plan's 51 fixes” is counted with the whole plan merged. When you merge only a part, a new audit gives the exact number."
	shareWithOption  = "A share such as “4 of the plan's 51 fixes” is counted with the whole option merged. When you merge only a part, a new audit gives the exact number."
	shareWithBoth    = "A share such as “4 of the plan's 51 fixes” is counted with the whole plan or option merged. When you merge only a part, a new audit gives the exact number."
	whatForcedMeans  = "A forced version is installed although the library that uses it asks for another one."
	whatMajorMeans   = "Below 1.0, a new second number counts as a major version, such as 0.2 to 0.3."
	sourceMade       = "What the plan was made from"
	sourceMadeText   = "Audit's saved data alone. Nothing was installed, built or tested."
	sourceRecord     = "The plan's record"
	sourceRecordText = "%s, written by Audit %s."
	sourceRules      = "The plan's evaluator"
	sourceRulesText  = "Version %s."
	sourceData       = "Data hash"
	sourceNoRun      = "The run: Audit's version, advisory sources, limits"
	sourceRun        = "The run"
	sourceRunText    = "Made by Audit %s."
	sourceRunOpen    = "Made by Audit of a version that is not known."
	sourceLists      = "Advisory sources, with the states that Audit saved"
	sourceList       = "%s: %s"
	sourceListsOpen  = "no state is saved for this run's advisories"
	sourceLimits     = "Limits of the run"
	sourceNone       = "None is saved."
	buildRevision    = "%s, revision %s"
	buildModified    = "%s, with changes that are not in that revision"
)

// What Write says when it refuses a record.
const (
	recordDoesNotHold = "the record does not hold: %w"
	partsDoNotFit     = "its parts do not fit together"
	listNotFound      = "another tool changed the page, and its list cannot be read. Write what became of the pull requests into remediation-work.json"
	listNotKept       = "the list of pull requests was not kept: %w"
	workDoesNotFit    = "the record of the work does not fit the plan: %w"
	noWordsFor        = "the page has no words for the %s %q"

	setUnit      = "unit of a count"
	setShape     = "shape"
	setCheckout  = "state of the checkout"
	setNoPlan    = "reason for no plan"
	setCheck     = "failed check"
	setReason    = "reason"
	setRecommend = "place of the recommendation"
	setRule      = "rule of the recommendation"
	setRequest   = "kind of pull request"
	setStatus    = "status"
	setState     = "state"
	setSeverity  = "severity"
	setWork      = "state of a pull request"
	setTests     = "result of the tests"
	setEarlier   = "reason for a pull request of an earlier plan"
)

// ---- after the work ----

// What the top says after the work.
const (
	workAllTested = "Every pull request of this plan was made and tested."
	workFinished  = "The work on this plan is finished: %d of %d pull requests were made."
	workYouDecide = "You decide which ones to merge."
	workDecided   = "Each of them is decided."
	workRead      = "The states were read on %s, and this page does not follow the pull requests by itself. All counts are planned, and “today” is the day of the audit. Run Audit again to see what is fixed."
)

var (
	workGoesOn   = plural{"The remediation still works on this plan: %d of %d pull requests is finished.", "The remediation still works on this plan: %d of %d pull requests are finished."}
	workNoneMade = plural{"The pull request of this plan was not made. Its box says why.", "No pull request of this plan was made. The boxes say why."}
	workNotMade  = plural{"The box of the other one says why.", "The boxes of the others say why."}
)

// ---- the list of pull requests ----

// How to change the list. Its text is JSON, so the last sign of the first one is printed as the list needs it.
const (
	listAbout = "This list has the form of remediation-work.json. Without that file, change only state, url, tests and note here. The states are planned, open, ready, merged, closed and not_made. " +
		"A planned or not_made pull request keeps the url 'not created yet' and the tests not_run. Any other one has its plain https address, and its tests are passed, failed or not_run. If the address does not end with the number, add the key number. " +
		"A not_made one says why in its note. In this file, write the less-than sign as a backslash and u003c."
	listAboutWork = "This list is filled from remediation-work.json. Change that file and draw the page again, not this list."
)

const (
	listMerged = "N of %d merged" // the script puts the number of the merged ones in the place of N
)

// Sentences of the plan that are no longer true after the work.
const (
	leadPhasesAfter   = "Phase 2 builds on Phase 1. You decide how far to merge."
	leadForkAfter     = "Two separate plans. You merge one of them."
	fixedPlanned      = "%s planned to be fixed"
	dotEndPlanned     = "End of %s: %s planned to be fixed"
	barPlanned        = "planned"
	labelDecided      = "Nothing left to decide"
	mergeForcedTested = "the forced version is in place. Its box shows the result of its tests."
	sourceMadeAfter   = "Audit's saved data alone. Audit itself installed, built and tested nothing."
	sourceRequests    = "The pull requests"
)

var sourceRequestsRead = code("remediation-work.json") + ", read on %s. The remediation wrote it, and Audit did not check it."

// fewerFixed goes on from the mark of an end that lacks a pull request.
var fewerFixed = plural{"%s. %d of its pull requests was closed or not made, so fewer can be fixed.", "%s. %d of its pull requests were closed or not made, so fewer can be fixed."}

// exploitedMayMiss goes on from what fixes an exploited package.
const exploitedMayMiss = "At least one pull request of %s was closed or not made, so it may not be fixed there."

// What a box says of its pull request.
const (
	statePlanned  = "planned"
	requestReal   = "PR #%d"
	requestShort  = "#%d"
	boxMerge      = "review and merge"
	boxClose      = "close this one"
	boxNotMade    = "Not made: %s"
	choiceMade    = "You chose %s."
	choiceNothing = "%s has no pull request, so there is nothing to choose."
	notChosen     = "Not chosen."
	closeThisOne  = "Close this pull request without merging, to clean up:"
	closeTheseAll = "Close these %d pull requests without merging, to clean up:"
)

// Which decisions the chosen option still has.
const (
	stillForced  = "Each forced version is still a decision of its own: see \"Decision required\" at its step."
	stillRuntime = "The %s change is still a decision of its own: see \"Decision required\" at its step."
	stillBoth    = "Each forced version and the %s change is still a decision of its own: see \"Decision required\" at its step."
)

// stateWords is what became of a planned pull request.
var stateWords = map[string]string{
	plan.WorkOpen:    "open",
	plan.WorkReady:   "ready for your decision",
	plan.WorkMerged:  "merged",
	plan.WorkClosed:  "closed",
	plan.WorkNotMade: "not made",
}

var testWords = map[string]string{
	plan.TestsPassed: "tests passed",
	plan.TestsFailed: "tests failed",
	plan.TestsNotRun: "tests not run",
}

// earlierWords says why a pull request of an earlier plan is not in this one.
var earlierWords = map[string]string{
	plan.EarlierDone:      "Its work ended with an earlier plan. If the plan below asks for the same, it is needed again.",
	plan.EarlierReplaced:  "The plan below has other changes in its place.",
	plan.EarlierDuplicate: "Another pull request of the plan below makes the same change.",
	plan.EarlierNotNeeded: "The plan below does not need it.",
	plan.EarlierNoOrder:   "Audit has no order for this project now, so whether it is still needed is not known.",
}

// What stays open with the chosen option.
const (
	chosenOpen         = "After all its pull requests are merged, so many stay open: %s"
	chosenNothingOpen  = "Nothing of what Audit found stays open after all its pull requests are merged. Run Audit again to confirm."
	chosenOpenNotKnown = "How much stays open after all its pull requests are merged is not known: %s."
	staysAfterOne      = "Open after %s"
)

var (
	chosenOpenListed = plural{"This stays open after all its pull requests are merged: %s", "These stay open after all its pull requests are merged: %s"}
	moreOpenThanList = plural{"%d pull request of %s was closed or not made, so more can stay open than this list shows. Run Audit again for the exact number.",
		"%d pull requests of %s were closed or not made, so more can stay open than this list shows. Run Audit again for the exact number."}
	moreOpen = plural{"%d pull request of %s was closed or not made, so more can stay open. Run Audit again for the exact number.",
		"%d pull requests of %s were closed or not made, so more can stay open. Run Audit again for the exact number."}
)
