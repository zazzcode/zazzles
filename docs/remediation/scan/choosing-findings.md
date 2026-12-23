# Choosing findings

[How the remediation agent works](../README.md) · [Your own code](README.md)

## Work in the order of the report

**What the agent does.** It works on the findings that Code Scan reported and that you asked for. It
follows the [order of repair](../../scan/interpreting-results.md#the-order-of-repair) in the report.
Vulnerable and Exposed come first, then Poor practice. Among equals, the place that affects the most
routes comes first.

**Why.** One repair in shared code can help many routes. An order that the agent invented would differ
in every run.

**Example.** One function builds the query for ten routes. It comes before a weakness of the same kind
in a single route.

**In the pull request.** You see the finding, the place in the code and the routes that use it. The report
lists findings outside your selection as skipped and not as done.

**Can you change it?** You choose what the agent works on, for example only some findings. The order
inside your selection stays.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#plan-and-select)

## Look into open questions

**What the agent does.** Code Scan marks a finding as Review when it cannot settle it. For some of these
findings the agent reads the code and decides whether a repair is needed. Today these are database
operations of MongoDB and Mongoose that the decision model has already examined. Every other Review
finding stays open.

**Why.** Review does not mean "probably safe". It means that the scan could not decide.

**Example.** A MongoDB query uses a value that a helper function checks. The agent reads the helper and
finds that it also lets an object through. It repairs the query.

**In the pull request.** A repair comes with its test. If the code was already safe, the test shows the
protection, and a short text explains it.

**Can you change it?** No setting adds other kinds of findings. A new scan can settle a finding that was
not examined yet.

[Which findings qualify](../../agent/code-scan-evidence.md#triage-investigation-items) ·
[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#triage-investigation-items)

## Take over follow-ups from upgrades

**What the agent does.** The package work can leave a
[required follow-up](../audit/checking-an-upgrade.md#report-what-an-upgrade-does-not-fix). If the agent may
change your code, it makes the part that belongs in the code. It does not start a
[replacement of a package](../audit/choosing-an-upgrade.md#replace-a-package-that-has-no-safe-version) that
the package work left out.

**Why.** An unsafe use of a package is a weakness in your own code. Audit cannot repair it.

**Example.** The application accepts short signing keys. The agent adds a check that refuses them at the
start. Creating the new key stays with you.

**In the pull request.** The follow-up has a draft of its own, with a test that failed before. It is not a
Code Scan finding and is counted separately.

**Can you change it?** You decide whether the agent may change your code. A request that names your code or its
Code Scan findings allows it. A request to fix only packages does not: the agent then changes your code only as far as
an upgrade, a removal or a replacement needs it, and the follow-up stays open for your team.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#select-work-from-scan-evidence)
