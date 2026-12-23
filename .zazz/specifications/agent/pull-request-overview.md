# The pull request tells the team everything

## 1. Capability

Most remediation runs are unattended, and the pull request is the only thing that the team reads. The cards told the
agent to ask the owner, to tell the owner, or to write something first in a report. Such facts got lost, and an open
finding could look like a fixed one. The owner decided on 2026-12-23 that each pull request starts with an overview of
what is fixed, what is not and why. This deliverable changes the installed `remediate` skill and the user guide.

## 2. Required reading

- [Proof that an attack is stopped, and required follow-ups](proof-and-follow-up.md).
- [Look up the publishers' own advisories](publisher-advisories-lookup.md).

## 3. Rules

- The agent never waits for an answer. What needs an approval is not done and stands in the pull request with the reason.
- What the team must know stands in full in the pull request, never only in a report.
- The overview has a table "Fixed" and a table "Not fixed, and why", then required follow-ups, questions, packages that
  could not be checked and other things to know, each only if there is one.
- An advisory with an open required follow-up is not fixed. A Code Scan item is fixed only when a verifier accepted the
  repair; every other item stands under "Not fixed" with its state.
- A draft that is not meant to fix a finding says so in one sentence. The last draft always has the tables.
- In a run with several drafts, each covers its own part and links the last one, which covers the whole run. A run without
  a draft opens an issue with the overview when that is allowed.
- Permissions stay as they are. The pull request holds no secrets, private data or working attacks.

## 4. Decisions

**Decision.** What is undecided or was not checked counts as not fixed. **Why.** A reader must not take it for done.

**Decision.** A missing or damaged review log still stops the Code Scan work. The question goes into the overview and other
work continues. **Why.** Only the owner can say what happened to the log, but nobody answers during the run.

**Decision.** The place of a private design stays out of the pull request. **Why.** An existing rule forbids links and local
paths there; the draft states the decision and its reasons.

## 5. Acceptance criteria

1. Both installed copies hold the overview, the rule not to wait, the rule for several drafts and the rule for a run
   without a draft. `TestInstallPullRequestOverview`.
2. Every card that sends a fact or a question to the team leads to the overview, and the seeded standards name the pull
   request. `TestInstallPullRequestOverview`, `TestStandardsNamePullRequest`.
3. The required follow-ups stand in full in the pull request. `TestInstallPullRequestOverview`.
4. The user guides say how each draft starts and that a question does not stop the run.
   `TestGuideNamesPullRequestOverview`.

Not proved here: that an agent fills the overview completely.

## 6. Out of scope

Sections for forced versions, replaced libraries and packages that Audit cannot audit. They come with their own rules.
