# Audit 19 plan — runtime lifecycle and Python upgrade evaluation

Plan for the owner's [Audit 19 specification](19-runtime-lifecycle.md), which remains the authority for the outcome, the decisions and A1–A10. Slice contracts: [19A](19a-schedule-provenance.md), [19B](19b-lifecycle-discovery.md), [19C](19c-maintenance-rows.md), [19D](19d-python-projection.md), [19E](19e-php-visibility.md), [19F](19f-lifecycle-reporting.md).


# Branch, PR and sequencing

Audit 19 ships on its own branch stacked on `audit-improvements-again` (Audit 18). It uses the
checkout the lead assigns under the existing container and has its own draft PR with base
`audit-improvements-again`. When Audit 18 merges, the PR is retargeted to `stage`.

- 19A code and tests may start now.
- Any 19 commit that regenerates `report.html`, `summary.md`, compare or query goldens waits
  until Audit 18 is complete. 18B-3 (HTML and chains) is in progress.
- Each slice's byte invariants compare against the slice's base commit, recorded in the run log.
  They never compare against `stage`.

# Why this work

Audit pins three support schedules, reads some runtime declarations and evaluates Node and
Composer recommendations on a supported line. A reviewer still cannot answer these questions for
Node.js, Python and PHP alike, without package advisories:

- Which runtimes are declared or used?
- Which have lost support, or lose it within twelve months?
- Do the proposed dependency changes work on the recommended runtime?

# What exists and what is missing

| Need | Already in code (file:line) | Missing |
| --- | --- | --- |
| Node declarations | `freshness.NodeEvidence` reads engines, `.nvmrc`, `.node-version`, the project's own `Dockerfile` and `.github/workflows` `setup-node` (`audit/internal/freshness/runtime.go:35-78`, `124-160`). It runs only with `--package-freshness`, for npm and pnpm (`audit/cli/freshness.go:40-53`). | `ending` in maintenance rows (`audit/internal/report/maintenance.go:103-107`). Nothing on a normal run. |
| Python and PHP declarations | Root `requires-python`, captured only with `--remediation-facts` (`audit/cli/recommendation_inputs.go:32-35`; `recommendation_runtime.go:180-201`). `.python-version` for driver rows (`audit/internal/platform/inventory.go:281-292`). `composer.DeclaredPHP` (`audit/internal/parse/composer/copy_graph.go:275-299`). `--php-runtime-evidence` (`audit/cli/platform.go:26-73`). | Inventory, CI `setup-python`/`setup-php`, container lines, lock metadata, conflicts. `DeclaredPHP` lets `config.platform` silently win (`copy_graph.go:286-292`). |
| Containers and CI | `platform.Discover` walks the whole target with caps. It reads Dockerfile stages with `build`/`final` roles, `ARG` defaults and `stage_alias` (`audit/internal/platform/discover_docker.go:147`), Compose, and workflow `container`/`services` (`discover.go:41-85`, `discover_docker.go:17-101`, `discover_yaml.go:171-202`). `raw/platform.json` is bound (`audit/cli/platform.go:168-183`). | Tag-to-line mapping. Workflow `setup-*` steps. The stage a `stage_alias` names is not recorded. |
| Schedules | Three embedded files `{source, lines{start,end}}`. Python month ends are stored as the month's last day. `RuntimeLine` gives status (`runtime_schedule.go:67-86`); `RecommendedRuntimeFrom` gives the move target (`99-135`). The `schedules` cache source is unused (`audit/internal/cachedir/cachedir.go:47`). | Provenance, precision, prerelease phases, validation, staleness, refresh procedure, lines older than 3.8 for Python. |
| Replay identity | Baseline at the candidate assessment time (`recommendation_runtime.go:56-62`). Evaluator 10 gate (`recommendation_inputs.go:23`, `audit/cli/ingest.go:500-509`). | The schedule is not saved. Replay reads the embedded tables in four places: the baseline, `digestInput` (`audit/cli/digest_output.go:71`), `newestPythonMinor` (`recommendation_runtime.go:167`) and `NodeEvidence`. |
| Move and impact | `buildBaseline` (`recommendation_runtime.go:68-90`), `runtime-upgrade` first (`203-214`), impact (`216-316`), `RecommendationRuntimeOption` (`audit/internal/facts/recommendations.go:316-319`), eligibility (`recommendation_routes.go:357-371`). | Python is never moved (`recommendation_runtime.go:200`). A disabled PHP platform drops the baseline (`147-149`). |
| Python constraints | PEP 440 (`audit/internal/model/python_version.go:188-282`), markers (`python_requirement.go:69-198`), binding (`200-212`), lock `requires-python` (`audit/internal/parse/python/copy_graph.go:239-258`), PyPI `requires_python` as `Engines["python_full_version"]` (`audit/internal/freshness/candidate_registries.go:197-234`). | `.0` sampling (`recommendation_runtime.go:190-197`; digest `everyLine`/`lineVersion` in `audit/internal/digest/targets.go:94-128`). No proposed environment. |
| Reporting | Baseline lines (`audit/internal/report/recommendations.go:114-160`), the digest `runtime` record and `runtime_status` (`audit/internal/digest/types.go:226-235`, `ids.go:112-115`), the digest image condition (`header.go:201-251`). | No lifecycle view without `--remediation-facts`, no query, no zero-package view, no availability statements. |

# Conflicts between the owner spec, the code and Audit 18

1. **Silent day substitution.** Month-only Python ends are stored as the month's last day. 19A
   records month precision.
2. **Replay reads the current tables** at the four call sites above. 19A saves the snapshot and
   passes it to every call site.
3. **Python `.0` sampling and floor-as-current.** 19D evaluates intervals and records a floor as a
   floor.
4. **Audit 10's "Python reports status only"** (`10-real-target-recommendations.md`, "Supported
   runtime first"; `docs/audit/rules.md:611-618`) is superseded by A4. 19D records the amendment.
5. **Disabled PHP is hidden.** 19E makes it visible and keeps eligibility unchanged.
6. **Silent conflict resolution.**
   - `readNodePin` (`audit/cli/recommendation_node_platform.go:19-30`) drops both pins when
     `.nvmrc` and `.node-version` disagree. `readNodeTarget` (`65-115`) then falls back to an
     ancestor pin or to the engines floor.
   - `DeclaredPHP` lets `config.platform` win over the lock override.

   Binding stays as it is. Lifecycle reports the conflict.
7. **Two Node discovery paths.** `rules.md:606-610` says `setup-node` is not read, but
   maintenance reads it. 19B fixes the documentation; behavior stays.
8. **Audit 18 byte invariants.** Bound raw files change `run.json`, so Audit 15 side IDs and the
   compare goldens change. Decision 9 records this as an amendment to 18B §7. It reverses one
   choice in 18A §5, for runtime files only.
9. **Invented patch.** `lineCeiling` (`recommendation_runtime.go:45-54`) stays for Node and
   Composer only. Python never reaches it (19D).
10. **Detector interpreter.** The marker environment is the auditor's interpreter
    (`audit/internal/run/python_tool.go:132-160`). It is kept as the current environment,
    reported as `audit_tool`, and never treated as project evidence.
11. **Term parity.** Maintenance rows gain `ending` (19C).

# Milestone

| Slice | Scope in one line | Covers |
| --- | --- | --- |
| 19A Schedule provenance | Snapshot generated from pinned sources; offline validation; one boundary rule; staleness; saved snapshot passed to every call site; legacy snapshot; evaluator 11 | A7, A8 (replay identity) |
| 19B Lifecycle discovery | Bounded inventory for npm, pnpm, Python and PHP roots on every run; inline `runtime_lifecycle` in `raw/run.json`; `findings.runtimes` (`audit-lifecycle-1`); replay marker; side-ID control | A1–A3, A8, A9, A10 |
| 19C Maintenance rows | `--package-freshness` runtime rows for Python and PHP; Node rows on the saved snapshot with `ending` | A1 (freshness), Node regression |
| 19D Python projection | Bound current line, interval evaluation, second projected assessment, prerequisite-linked actions, digest terms | A4, A5, A9 (provider failure) |
| 19E PHP visibility | Disabled and conflicting PHP baselines, server evidence, Node and Composer ordering controls | A3 (disabled), A6 |
| 19F Reporting | HTML, `summary.md`, digest condition, `audit query runtime`, validation, comparison control, docs | A1, A8, A9, A10 rendered |

Order: 19A, 19B, 19C, 19D, 19E, 19F. 19C and 19E depend on 19B. 19D depends on 19A and 19B.

## Rollout matrix

| Spec case | Slice and AC |
| --- | --- |
| A1 EOL Node, Python, PHP with zero findings; Node freshness works | 19A AC 5, 19B AC 1, 19C AC 1–2, 19F AC 2 |
| A2 CI line, older floor, final image separate; nested roots, multi-stage | 19B AC 2 |
| A3 Missing, indirect, floating, disabled, conflicting | 19B AC 3, 19E AC 2 |
| A4 EOL Python first; conditional eligibility; higher minimum blocks | 19D AC 2 |
| A5 Patch minimum, excluded minor, cap, marker, extra, groups; missing metadata | 19D AC 3 |
| A6 PHP pin and range vs proposed line; server evidence; ordering kept | 19E AC 1, 3 |
| A7 Fixed dates, twelve months, month precision; stale, malformed, unknown, new, future | 19A AC 1–5 |
| A8 Replay after clock and schedule change; fresh may differ; swapped digest or companion rejected | 19A AC 6–7, 19B AC 5, 19F AC 6 |
| A9 Scopes, mixed, no enrichment, partial provider failure, pre-change bundles, counts | 19B AC 4, 6; 19D AC 6; 19F AC 4 |
| A10 No network, no execution or writes, hostile strings, oversized, symlinks | 19A AC 8, 19B AC 7, 19F AC 5 |

# Decisions

1. **Lifecycle is not a finding.** It has no advisory, library, copy, count or exit-code effect.
   Lifecycle facts leave `totals`, `counts`, `--fail-on`, `evidence.json` units and comparison
   transitions unchanged. Because the spec forbids synthetic advisories.
2. **Outside the Audit 18 evidence sections.** `evidence.json` keeps `audit-evidence-1` and its
   sections. Its bytes change only through `bundle.findings_sha256` and
   `bundle.remediation_sha256` (`audit/internal/evidence/types.go:22-24`), so 19A, 19B and 19D
   change it only indirectly. There are no evidence goldens (`audit/testdata/evidence` holds
   inputs). Because evidence units describe advisory exposure.
3. **Deterministic Go only**: `CGO_ENABLED=0` and the existing YAML and TOML parsers; no model,
   network, package manager, interpreter or target command. Because replay must reproduce the
   same bytes on any machine, and Audit never executes the target.
4. **Network boundary unchanged.**
   - Audit makes no product fetch, and the `schedules` cache source stays unconsulted.
   - `--package-freshness` still means npm metadata, and `--remediation-facts` still owns
     registry-backed recommendations.
   - Refreshing the schedules is a maintainer edit of the pinned sources.

   Because a fetch during a run would make results depend on when and where the audit ran, and a
   refresh then becomes a diff that can be reviewed.
5. **Replay versus fresh. One clock read.**
   - **Fresh.** A fresh assessment is a new `audit run` or an external `ingest`. It uses the
     embedded snapshot and one clock read: the instant passed to `newBundle`. That instant
     becomes `generated_at`, the lifecycle `assessed_at` and the candidate fetch time.
     `run.go:88` and `ingest.go:151` set `rc.fetchedAt` to that instant, so `fetchTime`
     (`run_record.go:276-281`) never reads the clock a second time.
   - **Replay.** Every raw replay re-derives lifecycle from the saved declarations, snapshot and
     `assessed_at`. That covers `ingest --raw`, `report`, `query`, and `enrich` of a raw bundle.
   - **`enrich` (lead default, former OQ 2).** `enrich` of a raw bundle is a replay for
     lifecycle. The candidate companion follows rule B1 (19A §4.7).
   - **Replay marker.** It is the explicit manifest field `lifecycle_replayed_by`, set by
     `ingest --raw` and `enrich` (19B §4.4). It is never inferred from timestamps.

   Because one read means the lifecycle status and the baseline status can never disagree across
   a boundary that falls between two reads. With the fixed test clock no golden moves.
6. **Capture breadth (lead default, former OQ 1).** Lifecycle is recorded for every recognized
   npm, pnpm, Python or PHP project, even one with no declarations. Absence is then explicit
   (`no_declaration`) and never confused with an older bundle. Projects excluded by
   `--ecosystems` are skipped with a limit.
7. **Snapshot identity and staleness.**
   - Identity is `id` plus the SHA-256 of the exact bytes, because an `id` alone could be reused
     for different bytes.
   - A snapshot is stale more than 90 days after its top-level `retrieved`, because each runtime
     publishes new lines at least once a year (Node in April and October, Python in October, PHP
     in November). A quarter allows one refresh per release season.
8. **Precision is never upgraded.**
   - A month end stays `YYYY-MM`.
   - The earliest instant decides "twelve months left"; the latest instant decides `eol`.

   Because inventing a day would move a status boundary by up to a month on a date the source
   does not state.
9. **Byte churn in named steps; amendment to 18B §7.**
   - **What changes.** `raw/run.json` gains the inline objects `runtime_schedules` (19A, with a
     baseline; 19B, every recognized project) and `runtime_lifecycle` (19B) (decision 16). Compare goldens
     first move in 19B, because compare fixtures run without `--remediation-facts`.
   - **Proof.** `TestCompareGoldensModuloSideIDs` compares each compare golden with a committed
     normalized copy of its pre-19 bytes (19B §4.5).
   - **What this reverses.** 18A §5 left `evidence.json` unbound so that side IDs would not
     change. Audit 19 records the two runtime captures in `raw/run.json` anyway, because they are captured inputs,
     not derived outputs. The declarations come from target files that are not saved, and the
     snapshot comes from the build, so neither can be validated by rebuilding. Exactly what
     changes:
     - New bundles with a recognized project, or with a baseline, get new side IDs.
     - The side IDs of saved and pre-19 bundles keep their bytes.
     - `evidence.json` stays unbound.
     - Comparison results are unchanged apart from the IDs.
   - **Record.** The 18B change log records the amendment.
10. **One evaluator bump.** Evaluator 11 covers the companion changes of 19A, 19D and 19E. It
    lands in 19A and is extended before the PR leaves draft. Because each bump forces
    `--reevaluate` on every saved bundle; one bump per PR keeps that to one migration.
11. **Binding policy kept.** Node and PHP binding and the move policy are unchanged (Audit 10
    owner decisions). Lifecycle observes more than binding uses.
12. **Vendor support is not inferred.** Distribution names never extend or shorten upstream
    support, and vendor backports are documented as out of scope. Because no pinned source states
    a vendor backport window, and a guess would hide or invent risk.
13. **Pinned sources: commit what may be redistributed, transcribe the rest** (lead, 2026-12-12).
    The Python files (`python-releases.toml`, `pep-0790.rst`) are public domain or CC0 by their
    own headers and are committed under `audit/internal/freshness/testdata/schedule-sources/`.
    `nodejs/Release` and `php/web-php` carry no license file, so `schedule.json` and
    `branches.inc` are not copied. Instead the directory holds `node-schedule-facts.json` and
    `php-facts.json`: the dates and `$BRANCHES` override values transcribed as facts, with each
    upstream file's repository, path, commit, SHA-256 and byte count in `sources.json`. The PHP
    end-date rule is restated in our own words in the generator. Because:
    - The snapshot can still be rebuilt and checked offline, as A10 and decision 3 require.
    - A refresh shows up as a reviewable diff of the transcriptions plus the derived snapshot.
    - Copying unlicensed third-party files into the repo is avoided; dates are facts.
    - The maintainer refresh procedure fetches each upstream file at its pinned commit, checks
      its SHA-256, and re-transcribes; an optional test runs the full upstream comparison only
      when `AUDIT_SCHEDULE_SOURCES=<dir>` points at fetched copies (never in CI, never network).
14. **One boundary rule.** Every end date (Node `end`, Python `end-of-life`, PHP `security`)
    is the first unsupported day at 00:00 UTC. Because each source's own tooling reads it so: PHP
    `branches.inc` returns `eol` when `now >= security`, and the shipped Node and Python rules
    already did.
15. **Unbound runtimes are checked against every released line.** The digest's unbound check
    keeps the shipped rule: every listed line, now restricted to lines released at the
    assessment time. That includes Python 1.6 to 3.7 and EOL lines. Because an unbound project
    may run any released line, and dropping EOL lines would report a requirement as met on lines
    the project may still use.
16. **No new bound raw files** (lead, 2026-12-12). Lifecycle capture is inline in
    `raw/run.json`: `runtime_schedules` holds the snapshot object and the SHA-256 of its
    canonical bytes, and 19B's `runtime_lifecycle` holds the declarations. Because the Agent
    copier allowlists bound files and the owner spec forbids Agent changes, a new bound file
    would be dropped when the Agent copies a bundle.

# Implementation and independent review

The lead owns integration and the gates. Contributors get disjoint files inside one slice.
Reviews run one at a time, each by a fresh reviewer: specification and correctness for each
slice, then one standards review of the full diff. The run log is
`.zazz/ephemeral/audit-19-runtime-lifecycle-run.md` and records each slice's base commit.

**Gates.**

```sh
go test -race ./audit/... -count=1
go vet ./audit/...
CGO_ENABLED=0 go build ./audit/...
gofmt -l <changed Go files>
go test ./audit/internal/schema -run TestPublishedSchemasMatchEmbedded -count=1
go run ./tools/mdlint -base "$(git merge-base stage HEAD)"
go test ./agent/internal/comparison/... ./agent/internal/intake/... -count=1
```

Before committing or pushing, check the path, the branch, `git config user.name` (`zazzcode`) and
the zazzcode `gh` profile. A live audit needs the owner's word.

# Open questions

None that block the work. Part 4 has one licensing check with a default.

## Open questions (closed)


1. **`branches.inc` license.** Committing `php/web-php` `include/branches.inc` redistributes a
   php.net website source file. The planner could not check its license offline.
   - **Default:** commit it, with the license that the `php/web-php` repository states recorded
     in `sources.json`.
   - **If the license does not allow redistribution:** commit only `sources.json` with its
     SHA-256 and the six override dates transcribed into `php-facts.json`. The generator then
     skips the file digest check for `branches.inc` and records `revision` and `sha256` from
     `sources.json`.

   The 19A implementer checks the license on its first commit and logs the result. No owner
   stop is needed unless the license forbids both options.

# Lead decisions on revision 3 (2026-12-12)

- Decision 13 revised: no license file in `nodejs/Release` or `php/web-php` (checked via `gh api`
  tree listing); only the public-domain/CC0 Python files are committed. Part 4's license question
  is closed.
- Node 23 release date: the pinned `schedule.json` (2024-10-16) wins over the README (2024-10-15);
  the snapshot follows the pinned data source and the difference is recorded in `sources.json`.
- Decision 15 accepted: an unbound range that admits an EOL line reports `needs_recommended`.
  The owner spec says an engine range can admit an EOL release without proving it runs.
