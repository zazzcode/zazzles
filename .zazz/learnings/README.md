# Learnings

What the project has learned from research, probes and experiments, kept so that a later session can read it cold. These
are learnings, not specifications: nothing here approves work. Each topic has its own directory with a `README.md` that
states the verdicts first.

| Topic | Read it for |
|---|---|
| [Detection generalization](detection-generalization/README.md) | Detecting with general patterns and the decision model instead of an analyzer per driver, ORM, validator and version: an index by question, what was tried, which strategies were accepted, and the evidence behind the [scan design](../standards/scan-design.md) and [request](../standards/decision-model-requests.md) standards |
| [Middleware and shared code](report-shared-code-middleware/README.md) | Why the report groups weaknesses by function, why a registration line gives no route, and what two paid tests with the decision model showed. A good first read for the history of Code Scan, with an example before and after |
| [Remediation framework](remediation-framework/README.md) | Turning scan findings into verified repairs: outcomes of the pilots, why repairs stay incomplete, reviews, stacks, isolation and unattended runs |
| [Held-back findings](held-back-findings/README.md) | Asking the decision model about findings that our own code kept in Review: designs for helper functions and pages, and which ones failed and why |
| [Page calls](page-calls/README.md) | Template XSS without a framework list, and where it stopped: view objects that are filled first and rendered later. Five static rules, a question to the model, why right answers still confirmed safe sinks, and why counting took the place of two lists |
| [PR slices and file counts](pr-slices/README.md) | What the first file-class counts of merged pull requests show about the limits chosen for counted files |

## How to add to this

- **A new topic gets a directory** named for the goal, in lower case with hyphens, and a `README.md` that opens with what
  was accepted and what was not. Where a specification series exists for the goal, use its name:
  `.zazz/specifications/scan/detection-generalization/` and this topic share one.
- **A learning shows why; a standard says what to do.** An owner decision, a result confirmed in several runs or on more than one
  model, and a rule that protects users from a hidden finding belong in a [standard](../standards/README.md). A result of one run, one
  model or one application, its numbers, and a failed experiment stay here. The page links the rule it supports, and the rule links the
  page. When a new measurement contradicts a rule, change the rule, with the date (owner, 2026-12-15).
- **Mark what is outdated** where it stands, with a link to what replaced it. Do not delete the measurement.
- **A finding gets its own page** when a later decision will turn on it and it is longer than a table row. State the finding
  first, then the evidence, then what is not measured. Other pages link to it and do not repeat its tables.
- **Evidence stays where it is owned.** Tables of runs belong in `.zazz/evaluation/`; a learnings page links to them and gives
  the reading.
- **Say how firm a statement is**: how many runs, which model, which application, and whether the application was read
  during development.
- Working logs of a session belong in `.zazz/ephemeral/` and are not committed. Summarize them here when the work ends.
