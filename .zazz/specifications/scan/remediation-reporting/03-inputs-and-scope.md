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
| `cli/{main,analysis,checks,discovery}.go`, new `cli/{target,target_commit}.go` | Record normalized options, external check bytes and read-only Git observations |
| `internal/analysis/{run,inputs,saved_wire}.go` | Extend manifest types and run-local recorded observations. Reuse the typed wire counter for scope references. |
| `internal/pipeline/pipeline.go`, `internal/walk/{walk,walk_test}.go`, `internal/parse/{inventory,text_sources,stored_census,assemble}.go` | Pass through one walk and collect actual reads, limits and runner selection |
| `internal/langjs/{analysis,modules,graphql_schema,grpc_proto,configuration,directory_artifacts,discovery_verify,next_practice,next_project,package_origin,tsconfig_paths,xss_templates}.go` | Observe JS/TS reads, including existing auxiliary and template inputs |
| `internal/langphp/{configuration,modules,project_resolution,sql_facts,symfony_project,symfony_yaml,twig}.go`, `internal/langpy/{modules,package_versions}.go`, `internal/judge/followup.go` | Include existing PHP, Python and late evidence reads |
| `internal/report/run.go`, new `internal/report/run_inputs.go`, and `docs/scan/findings-schema.md` at repo root | Validate and document the new profile. Extend `docs/scan/schema/zazzles.scan.run.v1.schema.json` with the inputs branch |
| `cli/target_test.go`, `cli/target_commit_test.go`, `cli/target_tracked_test.go`, `internal/analysis/inputs_test.go`, `internal/pipeline/inputs_test.go`, `internal/report/run_test.go`, language `acquisition_test.go` files, `internal/langpy/package_versions_test.go`, `internal/judge/followup_test.go` and, at repo root, the test-only `agent/internal/codescan/inputs_test.go` | Acquisition, concurrency, scope and predecessor-profile parity |

Use the shared helper allowance for the named existing acquisition sites and
same-package validation and tests. Preserve ordinary reads, late reads and
runner decisions. Track separately an excluded root and any bytes already
consumed there by an existing analysis helper.

Exclude route-only mode, additional filesystem crawls, changes to selection, parser logic
and model content. Tree identity reads of tracked files the walk already listed are not a crawl. Inventory all actual analysis read paths before promising completeness.

## Observations

- `target` contains optional opaque `repository_id`, full `revision`, `tree` and
  `object_format`, `worktree` (`clean`, `dirty`, `unknown`, `changed`),
  `inputs`, `inputs_sha256`, root directory membership in `root_children`
  and separate `before` and `after` observations. Use null plus a reason for
  unavailable values. Root membership is null with `directory_inventory_unrecorded`
  when it cannot be recorded.
  Take read-only head, tree and working-state observations before acquisition and
  after the last evidence read, before output. Use passive local plumbing
  with a controlled environment. Disable hooks, filters, fsmonitor, external
  configuration, replacement objects, optional index writes and lazy fetching.
  Never run target callbacks or inspect excluded contents. If safe observation
  is unavailable report unknown with `git_observation_unavailable`. Linked Git
  directories, delta-encoded packed commits and unsafe metadata leave pins unavailable.
  The scanner reads a bounded loose commit or a whole commit record located
  through a version 2 pack index. It verifies object framing and digest,
  and observes a checked copy of index metadata in an isolated Git view. Compare
  tracked object IDs and modes to bytes and modes captured at acquisition time
  and compare membership with the existing walk. Exclude Git administrative
  paths from bindable membership only for the target root's `.git`. Compare resolved directory ancestry by
  filesystem identity before choosing a Git executable or temporary location,
  and decline unavailable or target-local locations. Never derive repository identity from a path
  or expose remotes. Before the final observation, read each tracked regular
  file that analysis did not read once with role `tree_identity`. Skip
  excluded paths, paths outside the observed walk and files over 16 MiB.
  Skip all of them when more than 20,000 files or 512 MiB in total remain.
  A present tracked file left unread leaves `worktree_unrecorded`. An omitted or redacted declaration has limit
  `repository_id_unrecorded`. Accept an optional opaque `--repository-id` only
  with manifest output. Treat it as a declaration until independently verified.
- For each input record target-relative slash path, sorted roles, state, byte
  length and SHA-256 of the bytes consumed. States are `read`, `missing`,
  `unreadable`, `partial`, `changed` and `excluded`. Preserve reasons for
  excluded roots, symlinks, truncated lists, directory observations and bounded
  reads. Missing observations get null digests. Never read excluded data to hash it.
  Collapse identical repeated reads. Distinct hashes for one path retain both
  observations, flag instability and prohibit qualification. Bind original
  stored-census reads and existing PHP type probes to the observation semantics
  of each read site. Require stability around actual reads and preserve
  the PHP analyzer's original type-probe behavior.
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
  External checks are separate policy inputs. `requested_sha256` binds the
  exact canonical requested policy. Discovery retains its existing option
  boundary. It permits registration-file selection and excludes route, kind,
  ID and tagged-check selections. Applied family sets must equal the saved
  findings' effective judge options.

### Ingress and verification

Organize candidate lookup by ingress plus caller context. Use HTTP method and
exact route pattern, GraphQL operation and qualified `Type.field`, gRPC
qualified service and method, or browser category, target and event. Keep
distinct application instances and registrations for matching ingress labels.
A route selector can retain two `GET /users` registrations. A single gRPC
method can retain two contextual uses. An ingress fingerprint is a temporary
lookup key. Work identity stays with the original report digest and Finding ID,
joined by Use ID to the saved invocation and claim.

The CLI assembles its inventory before applying kind, exact snapshot ID and
route cuts. Registration-file selection can narrow acquisition earlier.
Retain zero-use entries that were observed and distinguish them from
unmatched declarations. A disappeared ingress, ambiguous caller match or
narrowed rescan holds the original work. An authorized retirement needs
independent behavior evidence and a later full-scope check on the final tree.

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
before the final selector. Record observed deployment/configuration cap
exclusions and registration-file cuts at the sites that remove them. Recognized
Go and Java paths have an inventory-only `runner_unsupported` cut.
`runner_not_selected` describes an available language runner omitted by the
registration selection. Final `entry_selection` cuts require a route, kind
or exact entry ID filter. File-only and unfiltered runs leave that stage
without cuts.
Unseen membership in skipped directories, including nested `.git`
directories, leaves `directory_inventory_unrecorded`. Only the target
root's `.git` has the administrative exemption. Never invent excluded callers that were
never enumerated. Project canonical path exclusions from the recorded input
observations for both emission and validation. Eliminate parallel mutable
exclusion state. Sort and compare with one shared comparator. Keep the
specific reason for each cut and suppress a redundant generic reason for
the same cut. Require the limits implied by recorded registration, redaction,
skipped-directory and acquisition-cap evidence. A registration-file cut
requires `entry_inventory_unrecorded` even when the path was redacted.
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
Keep `worktree_unrecorded`, `uncommitted_worktree` and `git_target_changed`
with their corresponding final states. Preserve the 02 `report` branch.
Continue to apply the approved 16 MiB manifest ([128 MiB later](../run-manifest-limit.md)), 512 MiB findings, depth 80
and 1,000,000 indexed records or references ceilings. Count
`eligible_entries`, `selected_entries` and each typed `check_ids` occurrence
against that same aggregate wire budget. Retain the 01 handling of opaque
metadata and the protected `saved.go` boundary. Bound observation and
validation work within the ceilings and measure observation
costs at delivery. Keep original captures and independently supplied pins with
the private operator. Later acceptance history remains append-only.

## Acceptance criteria

1. **AC1** — `TestObservedInputSet` independently computes the framed digest for a
   mixed-language fixture including a referenced file, auxiliary metadata and an
   unread exclusion. A changed consumed byte changes the digest. An untouched
   excluded file contributes no bytes. Cover stable stored-census probes and
   PHP-compatible type probes. Sequential and parallel results agree.
2. **AC2** — `TestInputDrift` changes one file between reads and moves HEAD during
   capture via test hooks. Assert an inert callback canary stays untouched
   and the index remains byte-identical. Include same-length replacement, changed directory
   inventory, late follow-up reads and a change restored before the final Git check. Both events remain unqualified. Dirty, untracked,
   non-Git and missing-file cases record the correct state without absolute paths.
   Retest packed whole, delta and corrupt commit records in both object
   formats, linked metadata, unsafe root aliases, index and
   loose commit digests, tracked files analysis did not read, physically target-local temporary and Git executable
   paths under case aliases, unknown skipped membership and executable mode changes.
   Verify sibling and ancestor paths remain available.
3. **AC3** — `TestEffectiveScope` intersects entry, route and kind, supplies a
   zero-match check and changes only the check bytes. Preserve both selections
   and every observable exclusion. Retest capped deployment/config entries,
   early registration-file cuts and shared exclusion ordering. Check mixed
   Python/PHP with Go/Java paths, both unfiltered and file-only scopes.
   Retest unsupported versus unselected runner cuts, redacted registration
   and missing limits, discovery conflicts and phantom final-selection cuts.
   Assert unknown at an unmeasured cut. Empty selection retains the existing
   error exit.
4. **AC4** — `TestInputProfile` verifies moved bundle validation, redaction,
   unchanged findings bytes and model payloads, and acceptance of a 02 report
   whose inputs remain unknown. A forged subset hash fails validation.
   Reconcile selected entry IDs and selectors with the saved catalog and
   recorded scope. Join check matches to declarations and selected entries,
   verify runner applicability, and compare available whole-file source
   digests and size evidence, including retained bytes on changed input observations.
   Require observable parent and child membership
   for a clean inventory. Retest forged selectors, catalogs and digests with
   matching artifact binding. Reconcile applied family sets against the
   saved findings and retest exact and excess aggregate wire limits with
   eligible entries, selected entries and requested and applied check IDs.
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
If a read cannot be bound, record the limit. A deliberately failing red
check does not count toward the stop rule for three consecutive unexpected
failures of the same test.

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

2026-12-13 · Owner direction and inherited decisions · [Observations](#observations),
[ingress](#ingress-and-verification) and [decisions](#decisions-and-invariants).
Keep original limits and private retention with independent execution records.
Use typed ingress navigation, keep duplicate registrations and separate
zero-use entries, and hold omissions until verified on the final scope.
Retest 02 profiles, the original malformed and corrected evidence sets, and
the ingress fixtures with unchanged use IDs.

2026-12-13 · Implementation review · [Scope](#scope-and-review-shape) and
[qualification](#qualification-limits). Add observation-only hooks for
existing auxiliary reads, report profile validation, a same-package judge
follow-up regression and acquisition tests.
Keep actual worktree reads in the existing scanner lane and Git metadata in
a private isolated view so excluded contents and repository callbacks stay
out of the observation. Packed-only and linked targets carry explicit
unknowns when safe verification is unavailable. Retest passive
synthetic repositories, incompatible observations, unjudged byte parity and
the exact predecessor schema.

2026-12-13 · Preview review · [Observation](#observations),
[qualification](#qualification-limits) and [acceptance](#acceptance-criteria).
Check physical containment before choosing executables or scratch directories,
and retain uncertainty at skipped nonadministrative directories. Cover
cap and registration exclusions, probe stability and PHP type compatibility.
Reconcile applied selectors, saved catalog and overlapping whole-file
digests through bounded validation. Reuse the exclusion ordering rule.
Retest 02 compatibility, matched synthetic ingress, executable and scratch
case aliases, skipped membership, observation limits and rehashed negatives.

2026-12-13 · Preview follow-up · [Qualification](#qualification-limits) and
[acceptance](#acceptance-criteria). Use the same root-only Git administration
exemption at acquisition, target reconciliation and validation. A nested
skipped `.git` leaves unknown membership with its reason, without reading
it. Retest the ordinary root, an empty nested directory and other skipped
directories. Retain a specific exclusion over its redundant generic form,
reconcile retained changed bytes with saved evidence, and verify probe type
drift in both observation orders.


2026-12-13 · Independent r1 review · [Scope](#scope-and-review-shape),
[qualification](#qualification-limits) and [acceptance](#acceptance-criteria).
Preserve available-runner and unsupported-language distinctions across all
scopes. Reconcile selectors, family sets and discovery policy against saved
evidence and require the limits implied by observable cuts. Derive path cuts
once from recorded observations. Extend the shared typed wire counter to
scope IDs so a manifest cannot evade the aggregate reference budget.
Retest ordinary and opt-in Python/PHP with Go/Java neighbors, redacted or
early selection, discovery, false limits and family claims, predecessor
profiles and the reference ceiling in both readers.

2026-12-14 · Cloned repository binding · [Observations](#observations) and
[acceptance](#acceptance-criteria). Read whole packed commits after a clone
or repack, read unconsumed tracked files for tree identity, and complete the
JavaScript store package probe in receipt mode. New receipts no longer carry
`source_probe_truncated`; saved receipts with it stay valid. Retest packed,
delta and corrupt records, tracked document, asset and script changes, and
a cloned application end to end.
