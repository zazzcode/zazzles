# Resolve missing requirements

## Intake / interview model

If the Deliverable Owner's initial prompt does not provide enough information to produce a specification that
a fresh Contributor Agent can execute, conduct a focused interview. Do not silently
fill critical gaps with guesses.

Ask in small batches, usually 1-4 questions at a time. Prefer proposing a default and
asking for confirmation when the codebase or methodology makes one likely.

Before presenting a near-final specification, the spec-builder agent must be able to state:

- **Deliverable boundary** — what single deliverable this specification owns.
- **Context and milestone** — link the relevant project decision or initiative.
  Use a capability document only when maintained. Name the current milestone
  in the project tracker or note that the deliverable is unscheduled.
- **Delivery topology** — single-deliverable branch, milestone branch, sibling branch,
  or stacked review lane.
- **Review artifact** — one PR for this specification, one milestone PR with multiple specifications,
  separate sibling PRs, or stacked PRs.
- **Decomposition rationale** — why this review shape is correct, what alternatives were
  rejected, and which review units, stack branches, or sibling specifications are owned
  by this specification.
- **Integration branch** — the branch all PRs target (e.g. `dev`, `main`, `master`).
  Confirmed with the Deliverable Owner; never assumed.
- **Merge policy** — whether agents may merge directly or all integration requires human
  PR review.
- **Run-log shape** — run-log path/location and whether it is
  single-specification, shared milestone, or stacked-lane.
- **Documentation operating model** — whether `<DOCS_ROOT>/specifications/` is tracked,
  ignored, mirrored, or promoted; where RUN_LOG files, durable feature/architecture
  docs, roadmap, and project milestones live.
- **Execution tracking system** — none/local run log only, Zazz Board, Jira, or another
  tracker; include authoritative IDs/URLs, required status updates, and companion skills
  the implementation prompt must load.
- **Implementation coordination model** — Lead Agent working alone, or Lead Agent
  delegating bounded phases or tasks to Contributor Agents; include delegation
  boundaries, integration and evidence responsibilities, and how ordered work prevents
  file conflicts.
- **Scope and non-goals** — paths likely in scope, paths explicitly out of scope, and
  service boundary.
- **Public/user-visible contracts** — APIs, CLI behavior, schemas, filenames,
  permissions, migrations, compatibility guarantees.
- **Acceptance criteria** — testable outcomes, each with verifying evidence.
- **Reference/test data** — existing fixture path, golden source, synthetic fixture
  plan, or Deliverable Owner-provided evidence.
- **Standards** — applicable `<DOCS_ROOT>/standards/` entries based on expected file paths and
  activity.
- **Open questions** — unresolved items that must block implementation until answered.

If any of these are unknown, either interview the Deliverable Owner or mark them explicitly as Open
Questions. Do not write an implementation prompt that invites a coding agent to proceed
while these are unresolved.

### Interview prompts to use when needed

Use these as prompts, not a rigid questionnaire:

- "What is your integration branch — the branch all feature PRs target? (e.g. `dev`,
  `main`, `master`, `trunk`)"
- "Must all changes reach that branch through PR review, or may agents merge directly?"
- "What is the approved review shape: one PR, one milestone PR, separate sibling PRs,
  stacked PRs, or a large exception?"
- "What decomposition rationale should the specification record — why this shape over
  the alternatives?"
- "Is this one deliverable/specification, or are there multiple deliverables inside the
  milestone?"
- "What documentation operating model should this repo use for this deliverable:
  GitHub-only committed specs, GitHub plus GitHub Wiki, Zazz Board execution records
  plus repo/wiki docs, Jira plus Confluence, or a hybrid?"
- "Should `<DOCS_ROOT>/specifications/` be tracked in Git, ignored locally, mirrored to
  Zazz Board/Jira, or promoted to GitHub Wiki/Confluence after merge?"
- "What must be true for you to call this deliverable done?"
- "What test, fixture, legacy output, or manual evidence proves each outcome?"
- "What execution tracking system should implementation use: local run log only, Zazz
  Board, Jira, or another tracker?"
- "Should the implementation prompt have one Lead Agent working alone, or a Lead Agent
  delegating bounded phases or tasks to Contributor Agents?"
- "If Contributor Agents are allowed, which bounded slices may they perform — tests,
  service layer, frontend, QA verification, docs, or another slice — and what must the
  Lead Agent integrate and evidence?"
- "Are there file areas or phases that must be serialized because multiple agents could
  otherwise edit the same files?"
- "Should QA run as separate fresh-context agents for functionality, performance, code
  hygiene, or another quality dimension?"
- "Which files or service boundary should be strictly out of scope?"
- "Should the Contributor Agent be allowed to adapt internals if ACs and public
  contracts stay fixed?"
- "What should make the Contributor Agent stop and ask you instead of continuing?"
