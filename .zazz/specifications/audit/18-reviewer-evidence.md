# Audit 18 — Reviewer evidence plan

Plan drafted 2026-12-12 from the container proposal *Dependency Audit reporting for remediation
verification* (December 12, 2026), including its two field notes of the same date. Develop the
milestone in the `audit-improvements-again` worktree on branch `audit-improvements-again`.
Review it in one draft PR into `stage`.

## Why this work

Audit already records inventory, production classification, advisory associations, controller
recommendations and a two-state comparison. After a candidate change, a reviewer still has to
reconstruct three answers from several files:

1. What changed in the dependency graph?
2. Which sources support the conclusion?
3. What still prevents the reviewer from accepting it?

Remediation verification hit each case below. They motivate general behavior only. No application
names, special cases or private run artifacts enter the product.

- **A pinned feed matched what the registry missed.** The registry reported zero affected copies,
  while a separately pinned feed matched an installed transitive dependency. Both sides of the
  registry comparison stayed at zero.
- **Unresolved history behind zero matches.** A run with zero current matches still had unresolved
  historical comparisons. One invalid advisory interval left a relationship unqualified.
- **Unreconciled units.** Fourteen affected development copies carried 34 advisory associations
  from two direct roots. The native manager counted 20 records.
- **An install that hid an invalid constraint.** A clean installation succeeded with an invalid
  parent constraint.
- **Field note: workspace member with its own lock.** This is first priority for coverage. A
  workspace member kept its own npm lock and served as a separate build context. Audit correctly
  flagged incomplete discovery. Auditing the member alone showed a different graph, and the
  member's clean install failed on a declaration its stale lock lacked.
- **Field note: partial repair within one copy.** This is first priority for comparisons. A
  production dependency moved within its major. One of three associations cleared and two
  remained on the replacement. Two plans produced the same counts and detector response digests
  across all and production scopes.

## What exists and what is missing

Inventory taken at `stage` `d2304629`. The two specifications cite the owning code.

| Need | Already recorded | Missing |
| --- | --- | --- |
| 1. Exposure by unit and scope | Affected copies by `prod`, `dev` and `unknown` in the digest and `audit query summary`. `totals` gives records, advisories and occurrences for production and development only. Copies carry `paths[]`, `dependents[]` and version in `remediation.json`. `audit query summary --units` reads the native total from the saved pass. | No advisory × copy count. No overlap statement. No native reconciliation. The report's "native tool count" shows Audit's recount. Records have no unknown scope, and a production-only run labels everything production. No single view of each location's root, parents and version. |
| 2. Source coverage | Detector pass `exit`, `reason` and response SHA-256. Tool versions. Enrichment `SourceStatus` and per-CVE status. Cache hit ages. Project status with free-text reasons. | No closed code for no matches, missing input, stale or failed. No acquisition window. No feed identity. Enrichment responses have no digest. Gaps are prose only. |
| 3. Exact comparison | `audit compare`: binding, side IDs, transition tallies, reason codes, movement rows, lock digests as movement values, coverage | No view of both commits and lock digests together. No added, replaced, removed or unchanged counts. No per-unit outcome linking a replacement to all original advisories. No mapping from an inconclusive reason to the evidence that resolves it. Reason codes are string literals. |
| 4. Source disagreement | Copy reasons `advisory_conflict` and `advisory_range_unknown`. Fix-version warning. Compare alias and predicate drift. | No tuple-level claims per source. Invalid interval and bad syntax are not told apart. No view of identical locks under two feeds. |
| 5. Parent and full stack | Two-bundle comparison only | Chains, zero-to-zero explanation, no-sum rule |
| 6. Installed-behavior links | Lock graphs. Native locations used as a cross-check. | Per-fact origin. Lock consistency (a range that excludes the resolved version, a declaration missing from the lock). Explicit evidence needs. |
| Field note: member lock | Audit 16 audits the owner and names the member lock in a free-text limit. | No structured excluded lock beside the totals. No digest of the member lock. No way to link a separate observation of the member. |
| Field note: partial repair | Advisory rows per unit and advisory | A per-unit result (partial vs full vs removal). Separate receipts when all and production bytes match. The candidate engine constraint beside declared and observed runtimes. |
| Owner request: has this CVE or library been remediated? | Advisory rows keyed by `<primary ID>@<ecosystem>/<package>`. Enrichment aliases, including CVE IDs, in each side's findings. | No status per advisory or library, and no lookup by CVE or library name. A multi-run timeline stays out of scope. |

## Milestone

| Slice | Contract | Covers | Evidence for review |
| --- | --- | --- | --- |
| A | [Run evidence companion](18a-run-evidence.md): `evidence.json` (`zazzles.audit.evidence/v1`), `audit query evidence [--link DIR]`, a report section and a `summary.md` block | Rows 1, 2, 4 within one run, and 6. The member-lock field note. | Synthetic fixtures with hand-computed keys for every unit, state, reason and member-lock case. JSON and HTML parity. |
| B | [Comparison evidence](18b-comparison-evidence.md): `audit compare --format evidence\|html` (`zazzles.audit.comparison-evidence/v1`), `--parent` chains, and remediation tracking per CVE and library with `--advisory` and `--library` lookup | Rows 3, 4 across two bundles, and 5. The partial-repair field note. The owner's tracking request. | Audit 15 fixtures plus named new pairs and a chain. Existing compare goldens unchanged. |

Implement A, then B, on the same branch. B reads A's builder for each side. Inside each slice,
work in the proposal's order:

1. The contract, answer keys and failing tests for rows 1 to 4 and the field notes.
2. The smallest builder and export changes.
3. Rendering.
4. Rows 5 and 6.

### Rollout matrix

| Proposal check | Slice and AC |
| --- | --- |
| Nested roots, shared children, development-only copies, invalid installed edge | A AC 1, 7 |
| Unchanged control, moved copy, changed parent, genuinely new finding | B AC 1 |
| Two disagreeing sources on the same locks | A AC 6 (detector vs OSV range), B AC 4 (two feeds) |
| Unavailable source, unordered interval, stale digest; each reason with a recovery step; no zero from a failed source | A AC 4, 6, 11 |
| Zero to zero; positive to zero with unresolved transitions; clean on one frozen feed | B AC 3 |
| JSON and HTML parity, ordering, escaping, no secrets or local paths; size and time on a multi-workspace fixture | A AC 9, 10; B AC 7 |
| Compatibility before adding fields; an independent reviewer reproduces each decision | A AC 8, 12; B AC 6, 8 |
| Field note: excluded member lock and a linked separate observation | A AC 11 |
| Field note: partial repair, scope receipts, runtime floor | B AC 9; A AC 4 (receipts) |
| Owner request: CVE and library remediation status and lookup | B AC 10, 11 |

## Decisions

- **New companions, not new fields in existing outputs.** `findings.json`, `remediation.json`,
  `dependencies.jsonl` and `comparison/v1` keep their bytes. Their readers reject unknown fields,
  and Framework 11 consumes `comparison/v1`.
- **One narrow capture.** `raw/run.json` gains two optional entries, each written only when its
  case occurs: `excluded_locks`, when discovery excludes a member lock, and a project's
  `manifest_drift`, when a manifest declares a name its lock lacks. Root manifests are not saved,
  so drift cannot be derived later. Every other bundle writes the same `run.json` bytes as before,
  so comparison side IDs and goldens hold. No other capture is added, including per-pass times,
  enrichment response digests and run phases. Those gaps are reported with explicit bases and
  reasons.
- **Deterministic Go only.** Everything in Audit 18 is pure Go on the standard library and builds
  with `CGO_ENABLED=0`, like the rest of `audit/`. Every fact, status and claim comes from fixed
  rule tables applied to saved bundle files. Audit 18 makes no model or provider call, network
  request or clock read, and runs no package manager. The same saved inputs give the same bytes on
  any machine and in any folder, and tests check that by rebuilding from a relocated copy. No
  judgment step is involved. Where evidence cannot decide, the output says `unverified`,
  `inconclusive` or `null`, with a reason.
- **One fact set for every view.** JSON, HTML and `summary.md` render one in-memory struct, and a
  parity test checks them.
- **No count from a failed source.** Counts the source cannot support are `null` with a reason.
  Zero is measured only.
- **Units are never added together.** Each unit carries its label, and the overlap section
  explains the differences.
- **A complete clearance claim needs one frozen feed.** This follows the proposal's third rollout
  check strictly. Live-feed clears stay clears, but the claim is `partial`.
- **Read-only and offline.** No network call, install, test or hosted check is added. Missing
  installed-behavior evidence and the deployment gap remain open needs owned by the Framework.
- **Digest unchanged.** The plan amends 13.09's report and `summary.md` content lists only.
- **One PR in this worktree.** The proposal suggested a separate worktree for the renderer. This
  worktree is the assigned one, and AGENTS.md rules out extra worktrees for steps of one task.

## Implementation and independent review

The lead works in this worktree and owns integration and the combined gates. Contributors get
disjoint files inside one slice. Run fresh reviewers one at a time, and fix and commit before the
next pass:

1. A specification review, recorded in each change log.
2. A correctness review per slice against its answer keys.
3. A standards review of the full PR.

Reviewers reproduce the decisions named in A AC 12 and B AC 8 from saved inputs alone. Record
findings in the ignored run log `.zazz/ephemeral/audit-18-reviewer-evidence-run.md`.

**Gates.**

- `go test -race ./audit/... -count=1`
- `go vet ./audit/...`
- `CGO_ENABLED=0 go build ./audit/...`
- `gofmt -l` on changed Go files only
- The schema mirror test
- The Framework consumer check:
  `go test ./agent/internal/comparison/... ./agent/internal/intake/... -count=1`

Before committing or pushing, verify the path and branch, that `git config user.name` is
`zazzcode`, and the zazzcode `gh` profile.

Owner-target runs are optional, offline replays of saved bundles. A live audit needs the owner's
word.

## Owner decisions (2026-12-12)

The three open questions were answered with their recommended default. Decision 4 was added at
the owner's request.

1. **Supplied installed inventory.** A separate Audit bundle of a member is linked by lock digest
   (18A §4.4). A fact's origin is `lockfile` or `native_report`. `installed_inventory` stays a need
   owned by the Framework, and no inventory input is added in Audit 18.
2. **First screen.** A compact evidence block of at most 8 lines follows the run conditions,
   inside 13.09's 60 KB budget. `summary.md` carries the same block (18A §4.8).
3. **Enrichment response digests.** These are reported as `response_not_captured` and deferred to a
   follow-up specification, which will capture them and regenerate the comparison goldens in one
   reviewed step.

4. **Tracking scope.** Each advisory and library gets a remediation status with its strength, and
   lookup by CVE, tool ID or library name is added (18B §4.10). A timeline over many runs is out
   of scope for Audit 18.

No open question remains.

The [audit series](README.md#dependency-audit-specifications) tracks delivery state.
