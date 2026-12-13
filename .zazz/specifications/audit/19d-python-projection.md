# Audit 19D — Python projection

Size: large. Depends on 19A and 19B. Ships with 19G part 1 (§4.5).

## 0. Capability

For a Python project on an EOL, ending or unbound line, Audit runs a second, projected candidate
assessment on a proposed environment for the recommended line. It reports:

- which candidates become conditionally eligible;
- which stay blocked;
- which edges activate or drop;
- which files need regeneration.

All of this sits behind a `runtime-upgrade` prerequisite. The current assessment and the detector
environment are unchanged.

## 1. Required reading

- Plan decisions 1, 5, 10; owner spec §2; 19A §4.4 and §4.6; 19B §4.3.
- `audit/cli/{recommendation_runtime,recommendation_inputs}.go`.
- `audit/internal/parse/python/{copy_graph,lock_edges}.go`.
- `audit/internal/model/{python_version,python_requirement}.go`.
- `audit/internal/freshness/candidate_registries.go:197-234`.
- `audit/internal/facts/{recommendations,recommendation_routes,recommendation_plan,recommendation_types}.go`.
- `audit/internal/digest/{targets,records,classes,ids}.go`.
- [Audit 09 AC-5](09-candidate-recommendations.md); [Audit 10](10-real-target-recommendations.md).
- Plan decision 21; [19G §4.2](19g-agent-integration.md) (how the Agent keeps and honors
  `basis` and `prerequisite`); `agent/internal/intake/recommendations.go` (`recommendedAction`
  today drops both fields).

## 2. Invariants

1. The current assessment uses the original detector environment. Its bytes stay as they are
   apart from the fields below. Projection results never change copy status, counts or
   `covered`.
2. Python never reaches `runtimeMove` or `lineCeiling`. A line is an interval, never `X.99999` or
   `X.Y.0`.
3. Missing, uncertain or unavailable metadata never clears a finding or proves success.
4. An affected edge removed by a changed marker is reported, never dropped.
5. **Named byte changes (evaluator 11).**
   - Python `runtime`: `current` and `current_basis` (§4.1), and `projections[]`.
   - Plan: `runtime-upgrade` first, then the appended projected actions.
   - Digest: `runtime_status` for Python rows.

   Node and Composer are unchanged.

## 3. Scope

| Files | New or modified | Change |
| --- | --- | --- |
| `audit/internal/model/python_version.go` and tests | Modified | `PythonSpecifierOnLine` extended to unions, `~=`, `===` |
| `audit/internal/model/python_requirement.go` and tests | Modified | Marker comparison against a `line:X.Y` value of `python_full_version` |
| `audit/internal/parse/python/copy_graph.go` and tests | Modified | `CopyGraphIn`: prebuilt environment applied after lock binding |
| `audit/internal/lifecycle/python_projection.go` and tests | New | `ProjectedEnvironment` and the line-aware policy |
| `audit/cli/recommendation_runtime.go`, `recommendation_inputs.go` | Modified | Current line, projected assessment, prerequisite |
| `audit/internal/facts/{candidate_types,recommendation_types,recommendation_plan}.go` | Modified | Projection fields, `prerequisite`, `basis` |
| `audit/internal/digest/{targets,records,place}.go` | Modified | Line-basis current; `needs_recommended` for projected actions |
| `audit/internal/model/remediation.go`; remediation and dependency schemas and mirrors | Modified | Fields |
| `audit/testdata/runtime/{python-eol-plan,python-markers}/**` with local PyPI responses | New | Fixtures and keys |
| `docs/audit/{rules,findings-schema}.md`; Audit 10 change-log note | Modified | Amendment |

Out of scope: resolvers, installs, fresh graphs, new endpoints, and Node or Composer projection.

## 4. Contract

### 4.1 Current Python line

Binding reads the 19B `local` and `lock` rows:

1. **`local` exact or line governs** (`.python-version`). An exact value binds `current` to the
   full version (`current_basis: exact`). A line value binds `current` to the line
   (`current_basis: line`).
2. **Otherwise, `lock` exact or line governs** (for example `Pipfile.lock`
   `python_full_version`), the same way.
3. **Local and lock both present.** When they normalize to different lines, `current` is unbound
   (`current_basis: unbound`) with limit `python_current_conflict:<local>|<lock>`. When they
   share a line, `local` wins.
4. **Otherwise the `project` floor binds** (`current_basis: floor`). `current` is the
   specifier's inclusive lower bound as written, when the specifier is a single `>=`, `~=` or
   `==` bound (`>=3.9.2` → `3.9.2`, `>=3.9` → `3.9`). Otherwise it is the key of the lowest
   admitted line.

`current` is never padded with `.0`. `current_status` is the status of that line. The detector
interpreter never binds.

**Digest `runtime_status`.**

- For a 3-part `current` it uses `Match`.
- Otherwise it uses `PythonSpecifierOnLine` on the current line:
  - `all` → `met_by_current`;
  - any other result checks the recommended line, as in 19A §4.6.

### 4.2 `PythonSpecifierOnLine(spec, line)`

It returns `all`, `none`, `some` (with the admitted sub-range, such as `>=3.12.4,<3.13`) or
`unknown`. It covers the stable releases from `X.Y.0` up to `X.(Y+1).0`, over `==`, `!=`, `<`,
`<=`, `>`, `>=`, `~=`, `===`, `.*` forms and unions.

### 4.3 Mechanism: a second, projected assessment

This mechanism is chosen over extending `RecommendationRuntimeOption`, which:

- records one controller release only;
- applies only when the controller is itself affected and a root member;
- cannot re-evaluate marker edges, newly activated dependencies or blockers, which the spec
  requires.

How it works:

- **Environment.** `lifecycle.ProjectedEnvironment(env, line)` clones the current environment
  and sets `python_version` to the target line and `python_full_version` to the token
  `line:3.12`. The other bindings (`sys_platform`, `platform_machine`, `implementation_name`)
  stay as they are.
- **Graph.** `python.CopyGraphIn(input, data, declaration, workspace, publicDefaults, env,
  inputScope)` builds the graph with that prebuilt environment.
  - It overwrites the keys of any lock-level binding. Today `readPipenv` calls
    `BindPythonVersion` at `copy_graph.go:191`, which would otherwise replace the projected
    line.
  - `CopyGraph` becomes a wrapper that builds its environment from the markers, as now.
- **Marker inputs.** The Python parser retains the bound environment with an empty graph and
  records each conditional locked variant alongside the declaration that can select it. Edge
  comparison uses the same selector-compatible candidates and selected lock locations as the
  graph. Only a matching root package mirror is folded into its declaring manifest edge.
  Independent transitive edges keep their predicates. Requested extras and unknown affected
  edges remain visible even when the recorded state stays unknown.
- **Markers.** `model.PythonMarker` evaluates `python_full_version` comparisons against a `line:`
  value through `PythonSpecifierOnLine`: `all` → true, `none` → false, `some` → unknown.
- **Eligibility.** The engine runs with a Python version policy whose `Match` handles a line
  token. It reads each candidate's `Requires-Python` from `Engines["python_full_version"]`
  (`candidate_registries.go:214`) and evaluates it on the line: `all` → match, `none` → no
  match, `some` or `unknown` → unknown. Every other version is delegated to the base policy.
- **When it runs.** Only when the current line is `eol`, `ending` or unbound and a recommended
  line exists, within the existing per-project budgets.

`runtime.projections[]` holds one entry for the recommended line:

| Field | Content |
| --- | --- |
| `line`, `tested` | The line and `{kind: "range", admitted}` |
| `status` | `compatible`, `conditional`, `blocked` or `unknown` |
| `changes[]` | `{recommendation, current: {status, reason}, projected: {status, target, reason}, advisory_ids}` for each changed outcome and newly reached copy, including blocked or unknown outcomes |
| `blockers[]` | `{kind, package, version, file, requires}`: `project_requires_python`, `lock_requires_python`, `locked_release_requires_python`, `candidate_requires_python` |
| `edges[]` | `{from, to, marker, change, locked, affected, group}`; `change`: `activated`, `removed`, `unknown` |
| `regeneration[]` | `{file, reason}`: `lock_requires_python_excludes`, `marker_edges_changed`, `new_dependency_unlocked` |
| `limits[]` | `metadata_unavailable:<package>`, `marker_unbound:<variable>`, `patch_dependent`, `implementation_unknown`, `group_not_evaluated:<group>`, `project_requires_python_unknown`, `lock_requires_python_unknown:<file>`, `marker_change_unverified`, `extras_unbound:<package>`, `projected_action_unlinked:<package>`, `projected_graph_unavailable:<file>`, and the projected assessment's own non-runtime reasons and limits the current one lacks |

Intersect the project constraints, including their union arms. The admitted range and project
blocker come from the same match. Per lock, match the union of its alternatives. Partial
admission by a lock or a locked release adds `patch_dependent`. Oversized declarations add the
appropriate project or lock unknown limit. A locked release with no artifact adds
`artifact_unavailable:<package>`. An unreadable locked-release selector adds
`locked_release_requires_python_unknown:<package>`.

A candidate's projected status depends on its `Requires-Python`:

| `Requires-Python` on the line | Status |
| --- | --- |
| Admits the whole line | `conditional` |
| `some` | `conditional` with `patch_dependent` |
| `none` | `blocked` with `requires_newer_than_recommended:<line>`, `requires_unscheduled_line:<spec>` (no scheduled line admitted) or `excludes_recommended:<spec>` |
| Metadata absent | `unknown` |

### 4.4 Prerequisite and plan

When a projection exists:

- The plan's first action is `runtime-upgrade` (`package: python`, `target: 3.12.x`).
- The current actions follow, unchanged.
- Actions that exist only in the projected plan are appended with `basis: projected` and
  `prerequisite: runtime-upgrade`. They keep their original advisory IDs and map to digest
  `runtime_status: needs_recommended`.
- Evaluate each projected recommendation once. Compare copy locations and original advisory IDs
  before reusing a current recommendation. Newly reached copy evidence gets a separate change
  with current status `absent` and its own advisory IDs, even when the controller is unchanged.
  Actions use the resulting links.
- Both fields are optional on `plan.actions[]` (`PlanAction`). `basis` is absent for an action
  judged on the current environment; `prerequisite` names the `action` of the runtime action in
  the same plan. Current actions, and the `runtime-upgrade` action itself, carry neither.
  Projected actions stay in `plan.actions`; they are never moved to `excluded` or a separate
  list, so a consumer that reads only `plan.actions` still sees them in order.

### 4.5 Ordering with the Agent (plan decision 21)

A projected action is conditional on the runtime prerequisite. A consumer that drops `basis`
and `prerequisite` reads it as eligible now. The Agent's intake does that today, so 19D must not
ship without 19G part 1 (19G §4.2): the Agent keeps both fields and classes a projected action
`dependent`, never eligible now. 19G part 1 lands in the same commit series as 19D, before the
commit that appends projected actions is pushed.

## 5. Acceptance criteria

1. **Line evaluation.**

   | Specifier (on 3.12) | Result |
   | --- | --- |
   | `>=3.12.4` | `some` |
   | `!=3.12.*` | `none` |
   | `<3.12` | `none` |
   | `~=3.11` | `all` |
   | `>=3.9,!=3.12.1` | `some` |
   | `===3.12.0` | `some` |
   | garbage | `unknown` |

   - `current` for `>=3.9.2` is `3.9.2`; for `>=3.9` it is `3.9`.
   - `.python-version` 3.12 with `Pipfile.lock` 3.12.7 binds `3.12` (`line`).
   - `.python-version` 3.11.9 with `Pipfile.lock` 3.12.7 is unbound with
     `python_current_conflict`.

   Tests: `TestPythonSpecifierOnLine`, `TestPythonCurrentBinding`.
2. **EOL plan (A4).** The `runtime/python-eol-plan` fixture:
   - a uv project with `requires-python >=3.9` and `.python-version` 3.9.18;
   - the fake pip-audit reports `python_markers.version` 3.9.18, so the detector environment is
     fixed;
   - affected `zz-web` 1.0.0, with fix 2.0.0 requiring `>=3.10`;
   - affected `zz-tool` 1.0.0, with fix 3.0.0 requiring `>=3.13`;
   - affected `zz-easy` 1.0.0, with fix 1.0.1 declaring no `Requires-Python`.

   At 2026-12-12:
   - `runtime-upgrade` to `3.12.x` comes first.
   - The current `zz-easy` 1.0.1 action follows, with no `basis` and no `prerequisite`.
   - `zz-web` 2.0.0 is projected `conditional`, appended with the prerequisite, and
     `needs_recommended`.
   - `zz-tool` is `blocked` with `requires_newer_than_recommended:3.13`.
   - The current assessment bytes equal the slice base apart from the §2.5 fields.

   Test: `TestPythonProjectionPlan`.
3. **Markers, groups, metadata (A5).** `runtime/python-markers`, with one key row for each case:
   - a patch-only minimum;
   - an excluded minor;
   - a locked release capped `<3.12` (a blocker, and `uv.lock` regeneration);
   - affected `zz-backport` behind `python_version < "3.11"`, removed (affected flag kept,
     counts unchanged);
   - `zz-fast[speed]` with `extra == "speed" and python_version >= "3.12"`, activating a locked
     `zz-accel` (assessed) and an unlocked one (`new_dependency_unlocked`);
   - a `[dependency-groups] lint` edge `python_version < "3.12"`, removed with `group: lint`;
   - an unselected group, reported `group_not_evaluated`;
   - missing PyPI metadata (`unknown`; the finding stays);
   - `platform_python_implementation == "PyPy"` (`implementation_unknown`);
   - an unbound `sys_platform` (`unknown`);
   - a `Pipfile.lock` with `python_full_version` 3.9.18, whose projected graph still evaluates
     on 3.12 (`CopyGraphIn` overrides the lock binding).

   Test: `TestPythonProjectionMarkers`.
   `TestPythonProjectionEffectiveMarkerEdges` also checks variant markers, requested extras,
   independent transitive edges, selector mismatches and an empty bound flat graph.
4. **Replay.** `ingest --raw` reproduces the projection, with refusing transports. Asserted in
   AC 2–3.
5. **No invented patch.** No Python baseline or projection field holds `.99999` or a padded
   `.0`. Test: `TestPythonNoInventedPatch`.
6. **Partial provider failure (A9).** A local PyPI stub returning 500 for one candidate gives
   `metadata_unavailable` on that change only; the others are kept. Test:
   `TestPythonProjectionPartialProvider`.
   `TestPythonProjectionRecordsNewlyReachedEvidence` covers a controller reaching another
   affected copy, a new blocker, a provider failure and the only known projected outcome.
   `TestPythonProjectionConstraintEvidence` covers partial locks and locked releases, missing
   artifacts, unreadable selectors, oversized declarations and intersecting project clauses.
   `TestPythonLockSpecifierBindsRelease` covers exact and wildcard locked interpreters.
7. **Agent handling ships with the plan change (§4.5).** On the commit that first appends a
   projected action, `TestIntakePythonProjectionLayers` (19G AC 3) passes on the
   `python-eol-plan` bundle. Test: 19G AC 3.

TDD entry: `TestPythonSpecifierOnLine/patch-only minimum is some`.

Sequence:

1. AC 1 and the current-line binding.
2. `CopyGraphIn` and the marker line token.
3. Fixtures and keys.
4. The projected assessment.
5. The prerequisite and the digest, together with 19G part 1.
6. Docs and the amendment.

```go
package model
type LineMatch int // LineAll, LineNone, LineSome, LineUnknown
func PythonSpecifierOnLine(spec, line string) (LineMatch, string)

package python
func CopyGraphIn(input string, data, declaration []byte, workspace map[string][]byte,
	publicDefaults bool, env map[string]string, inputScope string) facts.Graph

package lifecycle
func ProjectedPolicy(base facts.VersionPolicy) facts.VersionPolicy // line-token aware Match
func ProjectedEnvironment(env map[string]string, line string) map[string]string
```

Halt on any of these:

- A case needs fresh resolution to decide. Report `unknown`; never resolve.
- A Node or Composer byte changes.
- The commit that appends projected actions would be pushed before 19G part 1 is green.

## Change log

- 2026-12-13. Sharded review SP-7–SP-12. §4 holds marker choices and the input environment
  next to the selected Python graph. Projection uses the parser's indexed selectors, retains
  variant evidence, distinguishes extra requests and preserves independent edges. AC 3 adds
  the resulting regression matrix.

- 2026-12-13. Sharded review SP-1 and SP-2. §4.4 separates newly reached copy evidence
  from current recommendations and records every projected outcome before linking actions.
  AC 6 tests blocked, unknown and conditional outcomes.

- 2026-12-13. Sharded review SR-2 and SP-3–SP-6. §4 reads the release operand and binding
  kind from the lock declaration, intersects project constraints and unions lock alternatives.
  It records uncertainty from truncated text, absent artifacts, unreadable selectors and
  patch-dependent admission. AC 6 names the regression evidence.

- 2026-12-12. Owner direction (plan decision 18) and plan decision 21: `basis` and
  `prerequisite` are specified as optional `plan.actions[]` fields, projected actions stay in
  `plan.actions`, and 19D ships with 19G part 1 (§4.5, AC 7). The gate is the plan's full
  `go test ./agent/... -count=1`.
- 2026-12-12. Implementation deviations and halts, with evidence:
  - AC 2 premise unreachable. Only a pip-audit project captures `python_markers`
    (`audit/internal/run/python.go:124`, `python_tool.go:61`, `audit/cli/python.go:101`); a uv
    project is audited by osv-scanner, so a fake pip-audit cannot fix its detector environment.
    The fixture is ingested with `--osv-python`. The current assessment stays `unknown`
    (`runtime_unbound`), and `zz-web` is projected `conditional` from there.
  - AC 3 extras row halted. A requirement with extras is `extra_unbound` in both graphs
    (`audit/internal/parse/python/lock_edges.go`, `addEdge`), and a locked release's own
    optional dependencies are not read as edges, so `zz-fast[speed]` cannot activate
    `zz-accel` without a new extras binding. The unselected-group row uses the project's
    `docs` optional-dependency group, because every dependency group is evaluated.
  - AC 3 removed edges. The current uv graph leaves a Python marker `marker_unbound`, so
    `zz-backport` and `zz-lint` are reported `removed` from an open state. The `Pipfile.lock`
    row's projected graph is asserted by `TestCopyGraphIn`; at the command level the row gives
    the `lock_requires_python` blocker and regeneration, because a Pipfile graph has no edges.
  - The digest does not compute copies for an osv-ingested Python project, so
    `needs_recommended` for a projected action is asserted in `TestPythonLineRuntimeStatus`.
  - The projection runs only for a project with at least one recommendation. A clean project
    makes no registry lookup for it (`TestRuntimeCurrentBasis`, refusing transports).
  - A `none` candidate is `requires_newer_than_recommended:<line>` only when it admits no
    older line; `!=3.12.*` is `excludes_recommended`.
  - `TestRuntimeCurrentBasis`'s Python row moves from `3.7.0` with no basis to `3.9.18`
    `exact`, the binding of AC 1.
  - Files outside §3: `audit/cli/recommendation_python_projection.go` (the projection, kept
    apart by the 700-line rule), `audit/cli/python_projection_test.go`,
    `audit/internal/digest/python_runtime_test.go`, the schema mirrors under
    `docs/audit/schema/`, `audit/testdata/runtime/README.md` and
    `audit/testdata/runtime/ordering/python-eol-plan.base.json`.
- Lead, 2026-12-12. 19D and 19G part 1 review (PR #148), decision 2 (19D-P3, 19D-S1): the
  project's and the locks' `Requires-Python` are read from the 19B declarations, not from the
  captured files again. Poetry `python` and `poetry.lock` `python-versions` (Poetry syntax
  rewritten as PEP 440) and `pdm.lock` target `requires_python` now block a line they exclude,
  like `requires-python` and the `uv.lock`, `pylock.toml` and `Pipfile.lock` rows. A lock blocks
  when every range it records excludes the line; an unreadable one adds
  `lock_requires_python_unknown:<file>`. Blocker `requires` is the evaluated PEP 440 text. Test:
  `TestPythonProjectionPoetryRequiresPython`, `TestPythonRequires`.
- Lead, 2026-12-12. Review decision 1 (19D-P1, 19D-P2): a marker change in a flat input or an
  extra never makes an affected copy vanish silently.
  - A flat graph (`requirements`, `Pipfile.lock`) keeps no edge for an entry its marker
    deselects or leaves open, so `python.FlatEntries` lists the input's pinned entries and
    `lifecycle.FlatEdgeChanges` compares each marker in the current and the projected
    environment: `removed`, `activated` (`marker_edges_changed`) or `unknown`, from the input
    file, locked at the entry's own location, with its affected flag. The current graph and its
    bytes are unchanged.
  - An edge whose marker the line leaves open adds `marker_change_unverified`; a flat entry left
    open also adds the marker's own limits (`patch_dependent`, `marker_unbound:<variable>`).
  - A dependency requested with extras, in a rooted lock or a flat input, is an `unknown` edge
    with `extras_unbound:<package>`, so the projection is never `compatible` behind it. A root
    optional-dependency group stays `group_not_evaluated:<group>`.
  - A requirements-only project gets no projection: a flat graph yields no recommendation
    (`flat_directness_unknown`, `inconclusive_search`), and the projection runs only for a
    project with one. The flat comparison is reached by a `Pipfile.lock` beside a rooted lock
    (AC 3 row, now an edge and `Pipfile.lock` regeneration at command level) and asserted for
    `requirements.txt` by `TestFlatEdgeChanges`. Tests: `TestPythonProjectionMarkers`,
    `TestPythonProjectionExtraNeverClears`, `TestFlatEdgeChanges`.
- Lead, 2026-12-12. Review decision 3 (19D-P4): an appended action keeps its original advisory
  IDs. A current recommendation is matched by controller, else by an affected copy it names. A
  dependency the line first reaches has no current recommendation (the reviewer's
  marker-gated `zz-web`): the action names the projected recommendation, which `changes[]`
  records with current status `absent` and `advisory_ids` (new optional field). An action that
  names no advisory is not appended (`projected_action_unlinked:<package>`). Test:
  `TestPythonProjectionActivatedKeepsAdvisory` (red at the review commit: the action had
  `recommendations: []`).
- Lead, 2026-12-12. Review decision 4 (19D-P5): `python-eol-plan` gains affected `zz-easy`
  1.0.0, whose fix 1.0.1 declares no `Requires-Python`, so it is eligible on the current
  environment even with Python unbound for the detector. The plan is `runtime-upgrade`, then the
  current `zz-easy` action (no `basis`, no `prerequisite`, no `changes[]` row), then the
  projected `zz-web`. `ordering/python-eol-plan.base.json` is regenerated on an extracted slice
  base (1ce24ea2) with the new fixture and the test helpers; the same procedure reproduces the
  former file byte for byte with the former fixture. The Agent intake bundle is regenerated.
  Mutation checks: appending projected actions before the current ones, or tagging current
  actions `projected`, fails `TestPythonProjectionPlan`.
- 2026-12-12. Review fix 19D-S3: a marker gets `patch_dependent` only when one of its
  `python_full_version` comparisons, either operand order, admits part of the line
  (`model.PythonMarkerPatchOpen`); a comparison the line decides no longer adds it beside
  another unbound variable. Test: `TestProjectedPolicyAndLimits`.
- 2026-12-12. Review fix 19D-S4: a `none` candidate that admits no line the schedule lists,
  older or newer (`>=4.0`), is `blocked` with `requires_unscheduled_line:<spec>`, not
  `excludes_recommended`. Test: `TestCandidateOnLine`.
- 2026-12-12. Review fix 19D-P6: a target the line admits only in part, and which the projected
  assessment holds for a reason other than the open line (`runtime_selector_unknown`), is
  `unknown` with that hold; `patch_dependent` stays a limit. `lifecycle.ProjectedStatus` holds
  the rule. Test: `TestProjectedStatus` (red on the extracted former rule).
- 2026-12-12. Review fixes 19D-S2 and 19D-P7.
  - S2, fixed differently. A projection runs only for a project with a recommendation, and a
    recommendation needs a built graph, while the projected graph reads the same bytes, so "no
    projected graph could be built" never occurs (a variant whose only lock is unsupported gets
    no recommendation and no projection). `unknown` now means that no recommendation could be
    judged on the line: every outcome is `unknown` and nothing blocks. An input whose graph
    cannot be built adds `projected_graph_unavailable:<file>`. Removing the status was not
    chosen, because §4.3 names it.
  - P7: the projected assessment's own reasons and run-wide limits that the current one lacks
    (an evidence budget stop, a joint limit, an edge gap) are kept among the limits, runtime
    reasons aside; its projection lookups count toward the project's `projection_lookups`.
  Tests: `TestPythonProjectionGraphUnavailable`, `TestPythonProjectionPartialProvider`.
- 2026-12-12. Review fix 19D-P8: a dependency a root declaration changes is listed once, by the
  manifest edge with its group; the lock edge of the root package that repeats the declaration
  with the same target and change is dropped. Test: `TestPythonProjectionMarkers`.
- Lead, 2026-12-12. Halt (a), the AC 2 premise for a uv project: accepted as is. A uv project
  is audited by osv-scanner, so the fixture is ingested with `--osv-python`, and the current
  assessment stays `unknown` (`runtime_unbound`); `zz-web` is projected `conditional` from there.
- Lead, 2026-12-12. Halt (b), the AC 3 extras row: full binding of extras is deferred to a
  follow-up (plan Deferred list). Meanwhile review decision 1 applies: an edge that requests an
  extra is an `unknown` edge with `extras_unbound:<package>`, so an affected copy behind it never
  vanishes silently (`TestPythonProjectionExtraNeverClears`).

## Shared agent rules

Shared agent rules for every slice:

- Work on the assigned stacked branch and commit at green checkpoints.
- Keep `git diff <slice base> --stat` inside the slice's scope.
- Pass an explicit model to every subagent and begin its description with that model.
- Halt on any of these:
  - three consecutive failures of one test;
  - a file outside the scope;
  - an unprescribed standard;
  - a byte change the slice does not name.

A slice is done when its ACs are recorded, its golden diffs are logged, the plan's gates
(including `go test ./agent/... -count=1`) are green and the docs are updated.
