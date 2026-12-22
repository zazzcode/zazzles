# Signed inputs

Use JSON objects. Supply full Git commit IDs, lowercase SHA-256 digests, sorted
unique IDs and paths. Use the physical repository root. Preserve raw evidence
in trusted storage for independent review.

- Config requires Repository, Baseline (inventory output), Artifacts (absolute
  directory with mode 0700), Feed (feed_fixture and feed_fixture_sha256 from the
  trusted frozen source), Environment and Policy
  digests, Keys (lead, reviewer, owner, verifier public keys), Approval
  (`all` refactors or `consequential`), ReviewLimit, Paths mapping each intake key
  to permitted files, and optional Requires mapping IDs to prerequisite IDs.
- An action requires Kind, IDs and the exact current Subject for the whole group.
  Supply Reason for decisions. The lead can submit `design` with Design containing
  Route, Proposal, Callers, APIs, Gaps and Consequential. Reviewer uses `review-design`.
  For gaps the lead uses `tests` with Checks. The lead submits `propose` with Plan.
- Plan requires Route, Spec, Paths, Checks, Trials, Selected (zero-based),
  Comparable and Consequential. Routes are patch, minor, major, refresh, parent,
  migrate, runtime, replace, remove, platform and owned. The latter six need design.
  The removal of an unused dependency, which applies without an owner decision,
  has no signed route yet
  ([issue 478](https://github.com/zazzcode/zazzles/issues/478)); run it on the
  [unsigned path](dependencies.md#signed-steps-and-a-real-capture).
  `Spec` is required text. Summarize a routine change inline. For a refactor,
  reference the [independently reviewed design](migration.md) and its exact revision.
  Each trial has Base, Commit, Version, Resolver, Runtime, Evidence, Outcome
  (`pass` or `fail`) and Option (`minimum`, `latest` or `alternative`).
  Each trial identity can occur once. Keep prior failures byte-identical when
  citing them alongside a new option. Verify external prerequisites before proposing.
  Resolver, Runtime and Evidence are digests. The commit must already exist locally.
- Checks contains Harness and Runner digests and Cases with ID, API, Kind
  (`success` or `error`), Before and After string values, and ChangeReason for changes.
  Reviewer uses `review` or `reject`, owner uses `approve` if required, lead uses
  `dispatch`, verifier uses `observe`. For `failed` or `absent` supply a Reason digest.
- Check evidence has Kind (`verify` or `finish`), IDs, Subject (empty for finish),
  Environment, Candidate (inventory output), BeforeID, AfterID and Behavior keyed
  by every ID. Each entry has Baseline and Candidate runs. Each run has Commit,
  Harness, Runner, Setup, Teardown, Log, Exit, Executed, Skipped, Failed, Actual
  and Control. Use digests for artifacts. Actual and Control map case IDs to
  observed string values. Controls must differ from the expected values.
  For `finish`, capture the integrated revision after the last journal event.
  Rerun both sides. Include JournalHead (the latest Head) and Capture
  (the integrated `bundles[0].manifest_sha256`) in each run and its retained log.
  Replaying an old capture preserves its old assessment time.
- For `block`, Blocker contains Owner, Obstacle, Next, Retry and Attempts (failed
  trials). Cite exact failed alternatives. A new blocker after resumption
  requires at least one new failure. Use `resume` with new evidence in Reason when the trigger is met.
- After finish use `packet` with Packet containing Destination, Branch, Base,
  BaseSHA, Head, Body digest and Paths. Reviewer uses `review-packet` and owner
  uses `grant-packet` with the delivery Subject. Host contains Observed, Error,
  Destination, Branch, Base, BaseSHA, Ref (SHA or empty), Draft (packet or null)
  and explicit RefStatus and DraftStatus (each present or absent).

## Collect evidence

Use one combined Audit run with both passes at each revision. Supply
`--comparison-context` with the original baseline commit, lineage, project roots,
runtime and resolver, and for a frozen fixture its real receipts. Project roots are the `dir` of
each inventory project, one per lockfile, never a workspace member. Preserve the
exact input files.
Audit's offline flag controls enrichment. Isolate the package manager separately.

A run against live registries needs only this declaration, with no receipts.
`audit query schema comparison-context` prints the whole format.

```json
{
  "schema": "zazzles.audit.comparison-context/v1",
  "kind": "declaration",
  "lineage": "accounts-service",
  "baseline_revision": "3f9a1c0e8b7d6a5f4e3d2c1b0a9f8e7d6c5b4a39",
  "project_roots": ["."],
  "resolver": {"executable": "npm", "version": "12.2.0"},
  "runtime": [{"runtime": "node 24", "platform": "linux/amd64"}],
  "evidence_origin": {"class": "public_registry"}
}
```

`lineage` is any fixed name for the project. `baseline_revision` is the full
commit ID of the original baseline in every capture, trials included.
`resolver` is the project's own package manager and its version, such as
`pnpm`, `yarn`, `uv`, `poetry` or `composer`. `runtime` lists each runtime and
platform the project targets, such as `python 3.13` or `php 8.4`. For an npm,
pnpm or Yarn capture, `project_roots` holds exactly the directories that
`inventory` lists, also when the repository has other projects. `inventory`
lists no Python or Composer project: for a capture of those, name the
directory of each project that run audits. The other origin classes are
`private_registry`, `frozen_fixture` and `saved_outputs`; `frozen_fixture` also
needs `feed_fixture` (its name), `feed_fixture_sha256`, `feed_fixture_file` and
the receipts of that run.

Use `retain` for all digest fields naming evidence, including resolver and runtime
records, runner and harness, setup, teardown, logs, blocker and recovery evidence.
Never retain credentials. Each trial's Evidence is a retained JSON object with the
same fields as the trial, omitting Evidence and adding Exit and the digest of
the resolver Log. Each behavior Log identifies the retained JSON observation with
the same fields as that Run, omitting Log. Use zero exit for success. Preserve
the raw logs externally for independent verification.
