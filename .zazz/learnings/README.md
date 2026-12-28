# Learnings

What the project has learned from research, probes and experiments, kept so that a later session can read it cold. These
are learnings, not specifications: nothing here approves work. Each topic has its own directory with a `README.md` that
states the verdicts first.

**Before you propose something new, read [what we tried and dropped, and why](tried-and-dropped.md).** It lists the ended attempts of all
topics on one page.

| Topic | Read it for |
|---|---|
| [Detection generalization](detection-generalization/README.md) | Detecting with general patterns and the decision model instead of an analyzer per driver, ORM, validator and version: an index by question, what was tried, which strategies were accepted, and the evidence behind the [scan design](../standards/scan-design.md) and [request](../standards/decision-model-requests.md) standards |
| [Competitor scanners](competitor-scanners/README.md) | Semgrep CE, OpenGrep, Bearer and CodeQL: a summary of each, why scanners built on rules need tuning to keep false positives down, what that work takes, and why Code Scan does not ask it of its users |
| [Middleware and shared code](report-shared-code-middleware/README.md) | Why a weakness in middleware is hard to place, how we chose to name the function and not its routes, and which tradeoffs we accepted and refused. A good first read for the history of Code Scan, with an example before and after |
| [Remediation framework](remediation-framework/README.md) | Turning scan findings into verified repairs: outcomes of the pilots, why repairs stay incomplete, reviews, stacks, isolation and unattended runs |
| [Held-back findings](held-back-findings/README.md) | Asking the decision model about findings that our own code kept in Review: designs for helper functions and pages, and which ones failed and why |
| [Page calls](page-calls/README.md) | Template XSS without a framework list, and where it stopped: view objects that are filled first and rendered later. Five static rules, a question to the model, why right answers still confirmed safe sinks, and why counting took the place of two lists |
| [Adding a language to Code Scan](scan-adding-new-language/README.md) | Java integration failures, the tests that exposed them and the improvements to make before trying Go |
| [Sharing a rule across language readers](argument-use-containment/README.md) | How one byte comparison replaced three copies, why sorting matters and what to check when adding another language |
| [PR slices and file counts](pr-slices/README.md) | What the first file-class counts of merged pull requests show about the limits chosen for counted files |
| [PR reviews and fixes](pr-review-fix-loop/README.md) | Why reviews continued after fixes, how authors and separate fixers responded, and what the PR record can establish |
| [Dependency Audit for Java](audit-java/README.md) | Where the versions of a Java project come from when there is no lockfile: what OSV-Scanner, Google's Maven resolver, the CycloneDX plugins and a built WAR each gave against a real build, which tools were weighed and not used, and why Audit does not run Maven or Gradle |

See also [the Java runtime review](audit-java/shared-decisions.md) for the difference
between reading a declaration and deciding a support status.

## How to add to this

- **[Page calls](page-calls/README.md) is the example for the structure of a topic** (owner, 2026-12-23). Write for a senior software or security engineer who does not know the project, as a technical account and not as a story:
  1. The verdict in a few sentences, then a table of the designs: accepted or not, and why.
  2. The setting and the problem, with the smallest code that shows it.
  3. The attempts in order, each with its hypothesis, the counterexample and a number.
  4. Where it stands, what it costs, and the result on code that nobody had tuned for, also when it misses the goal.
  5. Threats to validity, what we would do again and what not, and questions for a later reader.
  6. A record with dates and links to the reviews.

  Wording, single runs and the way to repeat them go on pages of their own beside the `README.md`.
- **A new topic gets a directory** named for the goal, in lower case with hyphens, and a `README.md` that opens with what
  was accepted and what was not. Where a specification series exists for the goal, use its name:
  `.zazz/specifications/scan/detection-generalization/` and this topic share one.
- **A learning shows why; a standard says what to do.** An owner decision, a result confirmed in several runs or on more than one
  model, and a rule that protects users from a hidden finding belong in a [standard](../standards/README.md). A result of one run, one
  model or one application, its numbers, and a failed experiment stay here. The page links the rule it supports, and the rule links the
  page. When a new measurement contradicts a rule, change the rule, with the date (owner, 2026-12-15).
- **Mark what is outdated** where it stands, with a link to what replaced it. Do not delete the measurement.
- **An attempt that ends gets a row in [what we tried and dropped](tried-and-dropped.md),** in the pull request that ends it: what was
  tried and why it was abandoned (owner, 2026-12-23), and when to look again. This holds for a closed pull request, a reverted change
  and a design that was refused on paper too. One number stands in the row, the tables on the topic's page. An idea that is tried
  moves out of "Not tried yet".
- **A finding gets its own page** when a later decision will turn on it and it is longer than a table row. State the finding
  first, then the evidence, then what is not measured. Other pages link to it and do not repeat its tables.
- **Evidence stays where it is owned.** Tables of runs belong in `.zazz/evaluation/`; a learnings page links to them and gives
  the reading.
- **Say how firm a statement is**: how many runs, which model, which application, and whether the application was read
  during development.
- Working logs of a session belong in `.zazz/ephemeral/` and are not committed. Summarize them here when the work ends.
