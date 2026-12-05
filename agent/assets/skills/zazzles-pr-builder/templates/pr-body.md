# Draft pull request body

## Specification and work items

Link the specification in this branch. Name the work item, kind, tier and units. State whether the
PR is independent on the integration branch or stacked, and for a stacked PR name the parent
branch and commit, the reason, and that its checks ran on top of that parent. Summarize the spec review and resolutions. State the change's purpose.

## Decision rationale

- **Remediation route.** Identify the dependency or parent that controls the affected path.
  Cite the audit and release, preview or behavior evidence behind the selected upgrade,
  replacement or refactor. Explain why other viable candidates were set aside.
- **Approved changes.** Map each material change to its plan item, reason and verification.
  Include unexpected-looking lockfile metadata, new tests, configuration changes and
  any accepted contract revision that affects the diff. Keep the complete reasoning in
  the public body and linked tracked specification.
- **Scope and grouping.** Explain what the item can clear, why it is batched or standalone,
  and what owns each remaining path. Connect this item to the approved plan and evidence.
- **Base.** Explain why this work verifies on the integration branch or requires an unmerged
  parent. For a stack cite the prerequisite, checked parent commit and re-verification needed
  when the base changes.

Make the rationale understandable from the PR and its tracked specification. Link to evidence
the reviewer can access and summarize any local-only checks.

## Advisories and versions

| Unit | Package and workspace | Version before and after | Advisory IDs and aliases cleared or remaining |
| --- | --- | --- | --- |

| Package | Installed path | Version before | Version after | State | Controlling parent of any remaining copy |
| --- | --- | --- | --- | --- | --- |

List every installed copy of each targeted package, so a fixed copy and a still-affected copy are
both visible. Say plainly when a finding is only partially fixed and which item owns the rest.

List genuinely new advisories and the comparison scope. Give each count with its unit and keep
native and enriched audit results apart. Describe outstanding work or verification
limits next to any advisory whose clearance could not be established.

## Usage and test coverage

Summarize relevant call sites and behavior. List untested call sites as known gaps. For a
replacement refactor, link the approved design, name the selected option, and summarize the
observed before-and-after behavior, graph changes and rollback.

## Lockfile changes

State what changed beyond the targeted packages, with the reason, or explicitly record `none`.
For a parent-led change, state that the lockfile equals the reviewed preview and summarize the
candidates examined and rejected.

## Verification

| Acceptance check | Command and scope | Baseline result | After result | Evidence |
| --- | --- | --- | --- | --- |

Cite the baseline revision, lockfile digest and harness checksum. Include the build, test or
manual checks, and re-audit that actually ran. State any accepted
baseline and what is not verified. Name missing build, tests, audit coverage or evidence explicitly.

## Draft review and reviewer notes

- List remaining author-side verification, review or sign-off.
- Name what the reviewer should inspect, the checks to repeat, and the expected results.
- Name target conventions already checked and validation that still needs a human.
