# 03 — Record actual inputs and effective scope

## Capability and required reading

Populate the `inputs` profile from real acquisition events. Read [02](02-run-manifest.md#public-contract),
[entry selection](../../../../docs/scan/running-scans.md#common-entry-selection-and-tagged-checks),
[the runner pipeline](../../../../scan/internal/pipeline/pipeline.go) and
[the shared inventory](../../../../scan/internal/parse/inventory.go).

## Scope and review shape

One acquisition PR. Modify only the following paths for observation and propagation.

| Files under `scan/` unless stated | Change |
| --- | --- |
| `cli/{main,analysis,checks,discovery}.go`, new `cli/target.go` | Record normalized options, external check bytes and read-only Git observations |
| `internal/analysis/{run,inputs}.go` | Extend manifest types and add a per-run recorder |
| `internal/pipeline/pipeline.go`, `internal/walk/walk.go`, `internal/parse/{inventory,text_sources,stored_census,assemble}.go` | Pass through one walk and collect actual reads, limits and runner selection |
| `internal/langjs/{analysis,modules,graphql_schema,grpc_proto,configuration,directory_artifacts,discovery_verify,next_practice,next_project,package_origin,tsconfig_paths}.go` | Observe JS/TS reads, including auxiliary inputs |
| `internal/langphp/{modules,project_resolution,sql_facts}.go`, `internal/langpy/{modules,package_versions}.go`, `internal/judge/followup.go` | Include PHP, Python and late evidence reads |
| `internal/report/run.go`, `docs/scan/findings-schema.md` at repo root | Validate and document the new profile. Extend `docs/scan/schema/zazzles.scan.run.v1.schema.json` with the inputs branch |
| New `cli/target_test.go`, `internal/analysis/inputs_test.go`, `internal/pipeline/inputs_test.go` | Acquisition, concurrency and scope tests |

Exclude route-only mode, additional filesystem crawls, changes to selection, parser logic
and model content. Inventory all actual analysis read paths before promising completeness.

## Observations

- `target` contains optional opaque `repository_id`, full `revision`, `tree` and
  `object_format`, `worktree` (`clean`, `dirty`, `unknown`, `changed`),
  `inputs` and `inputs_sha256`. Use null plus a reason for unavailable values.
  Take read-only head, tree and working-state observations before acquisition and
  after the last evidence read, before output. Use passive local plumbing
  with a controlled environment. Disable hooks, filters, fsmonitor, external
  configuration, replacement objects, optional index writes and lazy fetching.
  Never run target callbacks or inspect excluded contents. If safe observation
  is unavailable report unknown with a limit. Never derive repository identity
  from a path or expose remotes. Accept an optional opaque `--repository-id` only
  with manifest output. Treat it as a declaration until independently verified.
- For each input record target-relative slash path, sorted roles, state, byte
  length and SHA-256 of the bytes consumed. States are `read`, `missing`,
  `unreadable`, `partial`, `changed` and `excluded`. Preserve reasons for
  excluded roots, symlinks, truncated lists, directory observations and bounded
  reads. Missing observations get null digests. Never read excluded data to hash it.
  Collapse identical repeated reads. Distinct hashes for one path retain both
  observations, flag instability and prohibit qualification.
- Hash the sorted distinct full-read tuples `(path, lowercase digest)` ordered
  bytewise by path then digest. Frame each UTF-8 field with its unsigned 64-bit
  big-endian byte length. Prefix the stream with framed `scan-inputs/v1`.
  Never include timestamps, worker order or checkout root. A partial inventory
  still has a subset digest and an explicit limit. It cannot establish a full tree.
- `scope` stores `requested` and `applied` selectors for registration file, route,
  entry kind and ID, check IDs and exact check file digest, discovery mode and cap,
  selected runners, eligible and selected entry IDs, excluded paths or IDs with
  reasons, and applied family settings. Preserve intersections and unselected
  entries before destructive filtering. The requested policy object uses the
  keys `entry`, `route`, `entry_kind`, `entry_id`, `checks_sha256`, `check_ids`,
  `only_families`, `skip_families`, `discover_routes` and `discovery_limit`.
  Use null for absent scalar selectors and sorted arrays for sets. Hash this
  canonical object for the scope pin in 06. Capture declarations even if unmatched. Include resolved family defaults
  from the environment in applied scope without emitting raw values.
  External checks are separate policy inputs, never target paths.

### Qualification limits

Use `target.inputs` ordered by path, state, digest then role set. Bind directory
membership where it affects selection with a sorted list of observed child names
and types, or report incomplete scope. Keep missing distinct from unreadable.
Capture head and tree at both ends and retain differences. Check path identity
and changes around reads. Require an immutable trusted target snapshot for binding.
A clean status twice cannot exclude a transient edit. Treat missing-then-read and changed-then-restored inputs as unstable.
A dirty, mixed, unknown,
partially observed or inconsistent tree cannot bind. No additional discovery pass.
Record each cut where it happens, including runner and early registration filters
before the final selector. Never invent excluded callers that were never enumerated.
Expose unknown inventory with its limiting reason. A deliberate bounded selection
can bind as such. Its omissions still hold affected claims in 07.

Allow only clean slash-relative paths with no empty, dot, parent, drive, backslash
or NUL components. Preserve case and exact UTF-8 bytes. Reject aliases on the
target filesystem. Use approved opaque repository labels. Replace unsafe selector
or input values with null and a redaction limit that prevents binding. Hash external
checks at consumption and retain only their digest and approved IDs. Keep policy
expectations outside the bundle. Compare the separately pinned requested object
with the recorded one and verify applied entries and exclusions against the
independent objective in 06. A matching requested hash alone is insufficient.

## Decisions and invariants

A walk lists files that may never be read. Report evidence can omit files used for
resolution. Record bytes at read sites, including late reads, to prevent a later
filesystem state from silently becoming the scan input. Preserve the normal analysis
path when disabled. Do not use process-global state or infer coverage from a clean Git
status. Missing Git, unknown identity or unstable inputs allow inspection with limits.

## Acceptance criteria

1. **AC1** — `TestObservedInputSet` independently computes the framed digest for a
   mixed-language fixture including a referenced file, auxiliary metadata and an
   unread exclusion. A changed consumed byte changes the digest. An untouched
   excluded file contributes no bytes. Sequential and parallel results agree.
2. **AC2** — `TestInputDrift` changes one file between reads and moves HEAD during
   capture via test hooks. Assert an inert callback canary stays untouched
   and the index remains byte-identical. Include same-length replacement, changed directory
   inventory, late follow-up reads and a change restored before the final Git check. Both events remain unqualified. Dirty, untracked,
   non-Git and missing-file cases record the correct state without absolute paths.
3. **AC3** — `TestEffectiveScope` intersects entry, route and kind, supplies a
   zero-match check and changes only the check bytes. Preserve both selections
   and every observable exclusion. Assert unknown at an unmeasured cut. Empty selection retains the existing error exit.
4. **AC4** — `TestInputProfile` verifies moved bundle validation, redaction,
   unchanged findings bytes and model payloads, and acceptance of a 02 report
   whose inputs remain unknown. A forged subset hash fails validation.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code scan-run-manifest...HEAD -- scan/cli/export.go scan/internal/analysis/saved.go audit agent` and inspect
   `git diff --name-status scan-run-manifest...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestObservedInputSet` with a red read-set assertion on a small fixture built from
   `scan/internal/pipeline/testdata/` plus synthetic configs and a temporary Git tree.
   Inspect direct reads and exercise auxiliary and judge follow-up paths with stubs.
2. Implement `(*InputRecorder).Observe(path, role string, data []byte)` and
   `(*InputRecorder).Snapshot() InputSet` plus explicit failure states.
   Pass a run-local recorder through the existing options and inventory. Finalize
   only after all workers and any follow-up requests return.
3. Implement `observeTarget(root string) TargetState`, selectors and validation.
   Run the race detector and compare disabled and enabled output on the same tree.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `scan-input-scope` on `scan-run-manifest` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
If a read cannot be bound, record the limit. Never silently label that inventory complete.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./scan/cli ./scan/internal/... -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/03-inputs-and-scope.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on scan-input-scope. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Early filtering and auxiliary reads limit what Git status can prove. Retest mixed runners, scope drift, passive Git, redaction and 06 binding.
