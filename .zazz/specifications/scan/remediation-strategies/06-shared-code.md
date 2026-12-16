# 06 — Shared code

Parent: [Remediation strategies](README.md). Three drafts:

| Draft | Branch | Base | Delivers |
| --- | --- | --- | --- |
| 06a | `scan-shared-code` | `scan-strategy-index` (01), or `stage` once 01 merges | The rule for operation, value step and wrapper places; the saved `shared_code` object; both readers; schema; HTML; SARIF; console line |
| 06b | `remediate-shared-code` | 06a and `remediate-strategy-cards` (02) | Packet field, installed guide `references/shared-code.md`, links from cards, `sources.md` and `SKILL.md`, installer, design test rule |
| 06c | `scan-middleware-definitions` | 06a; before or after 06b | Express and Next.js analyzers save each entry's middleware definitions; the `middleware` role and its siblings (section 7) |

Asked for by the owner, 2026-12-15: "we group callers of the same operation, but have little on when one fix is enough.
It isn't always: in the pilot, some routes sharing a function needed different repairs." Direction the same day: the
deterministic scanner determines and flags shared code and middleware; the agent does not work it out. The drafts are
built before the [design test](02-strategy-cards.md#5-the-design-test), which gains a shared-code set (section 10).

## 1. Capability

The scanner states, for every report, which places in the code several entries reach: an operation, a function the
request value passes through, and a wrapper the framework analysis recorded; after 06c also middleware. For each place it
lists the entries that reach it, which of them have a finding there and which do not, and for functions on the value's
path whether the input was recorded inside the place or outside it. The HTML report shows it near the top in plain words.
The packet carries it to the engineer. An installed guide says how to decide between one repair at the shared place and
different repairs per caller, in which order to deliver them and how to prove every caller.

Sharing is a fact. Whether one repair is enough is a judgment. The scanner states the first and never the second.

## 2. Evidence

### 2.1 What the saved reports already show

Measured offline on 2026-12-15 over four saved reports of build `38642830` (judge `gpt-6-luna`): the Next.js lab
(JavaScript), DVWA (PHP), ThreatByte (Python, Flask) and vulnerable-node (JavaScript, Express). Only saved fields of
`findings.json` were read. "Findings" are `confirmed_vulnerability` and `poor_practice`; "Review" is `needs_review`,
`needs_evidence` and `supported_potential`. Counts are small and all four applications were used to develop the scanner.
An independent reviewer implemented the rule, recomputed the table below and read 14 places in the source.

**Strict count**: places where at least two entries have a finding.

| Application | Findings | Distinct operations | Operations, findings there |
| --- | ---: | ---: | --- |
| Lab | 85 | 75 | 3, 13 |
| DVWA | 206 | 72 | 48, 179 |
| ThreatByte | 10 | 9 | 0, 0 |
| vulnerable-node | 12 | 12 | 0, 0 |

**The rule of 4.2**: places reached by at least two entries with a use of any status, holding at least one finding or
Review item. This adds callers without a finding.

| Application | Role | Places | Findings there | Review there | Largest, findings | Places with a protected caller | Entries there without a finding |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Lab | operation | 7 | 17 | 9 | 5 | 1 | 10 |
| Lab | value step | 3 | 0 | 17 | 0 | 0 | 17 |
| DVWA | operation | 57 | 179 | 46 | 81 | 0 | 40 |
| DVWA | value step | 3 | 103 | 2 | 87 | 1 | 4 |
| vulnerable-node | operation | 2 | 0 | 6 | 0 | 0 | 6 |

The lab has three wrappers, shared by 159, 48 and 14 of its 186 entries. No other report records a wrapper. A role for the
function that holds an operation was measured and dropped: in all four reports every such function had the same uses as an
operation place, and the operation row names its function in its title.

What this shows:

- **One item, several places.** In the PHP application 81 findings in 25 entries meet at one page output operation;
  78 of them are folded into two representatives today. Eighty of the 81 carry two cookie values that shared helpers
  read, one for the theme and one for the security level, and 38 also carry input from their own module. A repair in
  one helper alone leaves those findings open through the other cookie and through the module input. Encoding the whole
  page at the output would encode markup the modules build on purpose. Each value has to be handled where it enters the
  page, and every place of the item has to be checked.
- **Callers differ at one operation.** In the lab, one shared query function holds five confirmed callers, two Review
  callers and one protected caller. In the pilot, the engineers repaired each caller of two such shared functions
  differently: a type check on one, a fixed mode table on another, a literal pattern match, a team limit, and no change on
  callers already safe. Two of those callers were left incomplete, and the engineers reported that grouped members "read
  as one fix".
- **Sharing is not the cause.** A database connection helper is on the call path of 36 of 85 lab findings and of the
  Python findings, and a session helper of 166 of 206 PHP findings. Binding kinds do not count as the value (4.2 step 3),
  so such helpers are not value steps. A connection helper that runs its own statement still holds an operation place.

### 2.2 What saved evidence cannot show

- **Where an input was really read.** The saved source is the read the analyzer recorded. A helper that reads a cookie
  itself can be recorded through an outer read; a helper that reads the session through a callee is recorded at the
  callee. That is why `input_source_here` says where the input was recorded and decides nothing.
- **A missing control.** The report records controls that are present. An entry with no recorded control says only that
  none was recorded.
- **Middleware, until 06c.** Express saves the middleware's name on each route line (`access_middleware`), and
  `app.use` registrations only on uses; Next.js `middleware.js` only on uses. Neither is the middleware's definition, so
  06a lists no middleware. Next.js matchers with regular-expression groups or `has` and `missing` conditions are
  unresolved (`next_matcher_unresolved`), also after 06c.
- **Method guards.** The `authorization_context` recorded beside a wrapper is a method check, not an access check. There
  is no guard role.
- **Callers without a use.** An entry that calls a shared function but has no recorded use there is not listed. The
  JavaScript call index could list call sites ([evidence 04 (a2)](../remediation-evidence/04-callers-and-siblings.md)).
- **Shared response helpers.** The lab's two helpers that build error and JSON responses are reached by 26 and 24 entries,
  15 and 14 of them with a finding. They are recorded as `referenced_definition` or `helper_definition` without a value
  transfer, so they are not places.
- **Frameworks without entry-level facts**: plain PHP includes, Flask decorators and `before_request` hooks.
- **Configuration and clients.** Global settings, template engine options and shared clients are not places.
- **Whether one repair is enough.** See section 8.

## 3. Invariants

1. No Finding ID, Use ID, entry ID, status, judgment, recommendation, strategy or request byte changes. Work IDs change
   with the findings digest, as for every earlier additive field ([01 invariant 1](01-strategy-index.md#3-invariants)).
2. The rule reads only saved fields of the report, after the final status. It reads no source text beyond saved evidence,
   no language, framework name or file name, and no confidence. Evidence kinds are the only vocabulary.
3. The rule is a pure function of the saved report and carries a rule `version`. Any change to the rule raises it.
4. Nothing says that one repair is enough, that a control is missing, or that a caller without a finding is safe.
5. 06a and 06b change no language analyzer. 06c adds saved middleware facts and changes no ID.

## 4. Semantics: the scanner (06a)

### 4.1 Package and order

- `scan/internal/analysis/shared_code.go`: types, `SharedCodeRuleVersion = 1`, and
  `func SharedCode(r *AnalysisReport) *SharedCodeReport`. It lives in `analysis` so that `ReadSaved` can recompute it
  without an import cycle.
- `report.Enrich` (`scan/internal/report/findings.go`) calls it last, after `describe`, strategies and `groupSinks`, and
  stores the result in `AnalysisReport.SharedCode` (`json:"shared_code,omitempty"`).

### 4.2 The rule

1. **Use-level candidates**, for each use with a finding record and a sink span, from its saved evidence (`sink`,
   `context`, `completeness.evidence`, `input_facts`, `dependencies`). Equality is file, start byte and end byte.

   | Role | Taken from |
   | --- | --- |
   | `operation` | The sink span |
   | `value_step` | A `helper_definition` span, other than the use's handler or entry registration and other than the smallest one holding the sink, that contains a transfer of one of the use's dependencies (step 3) |

2. **Wrapper candidates**, once per entry, for every entry of the report, also entries without a use:
   `registrations[].derived_from` of kind `wrapper_definition`.
3. **On the value's path.** A transfer counts for `value_step` only when its kind is not one of `sink_binding`,
   `receiver_binding`, `logger_binding`, `module_import`, `call_binding`. These kinds bind the object an operation is
   called on, not the value.
4. **Shared.** A place is listed when at least two distinct entries reach it and, for the use-level roles, at least one
   use there has a finding or a Review status.
5. **Uses of a wrapper place**: every use of every entry that cites the wrapper. Its statuses and counts are those uses'.
6. **Input source here.** For `value_step`, per entry, over the dependencies whose transfers pass through the place:
   `inside` when every recorded source span lies inside the place, `outside` when none does, `mixed` otherwise. It says
   where the input was recorded (2.2), not where it is read.
7. **Siblings without a wrapper.** For a wrapper place: the entries whose `location.span.file` is in the same directory as
   the file of an entry that cites the place, that do not cite it, and that cite no other wrapper place.
8. **Order.** By `counts.findings`, then `counts.review`, then `counts.entries`, all descending, then `id`.

### 4.3 Saved shape

```json
"shared_code": {
  "version": 1,
  "places": [
    {
      "id": "place:v1:<sha256 of role, file, start_byte, end_byte, file sha256>",
      "role": "value_step",
      "evidence_kind": "helper_definition",
      "location": { "file": "lib/page.php", "start_line": 12, "end_line": 20, "start_byte": 300, "end_byte": 610 },
      "sha256": "<file digest from the evidence>",
      "title": "<first line of the evidence text, at most 120 characters>",
      "counts": { "entries": 32, "entries_with_finding": 32, "findings": 87, "review": 0, "protected": 0, "not_applicable": 0 },
      "entries": [
        { "entry_id": "entry:v1:…", "use_ids": ["candidate:v1:…"], "statuses": ["confirmed_vulnerability"],
          "input_source_here": "inside" }
      ],
      "siblings_without": []
    }
  ]
}
```

- Every shared place is saved; there is no cap. The largest saved report has 57 operation places; the per-place entry list
  is bounded by the report's entries.
- `title`: for an operation, the first line of the smallest `helper_definition` that holds it when there is one, else of
  the sink text.
- `entries` sorted by entry ID; `use_ids` and `statuses` ascending. `input_source_here` is null for other roles.
  `siblings_without` is `[]` except for wrappers and, after 06c, middleware.
- **Place IDs** contain the file digest, so an edit to the file gives a new ID. They are stable for an unchanged file.
- Rule version 1 lists no middleware. Every reader shows the fixed middleware sentence of 4.5 for version 1.

**Saved, not derived at read time.** The Agent cannot import `scan/internal` and would need a second copy of the rule.
Native HTML renders saved findings without `Enrich`. And 06c and later analyzer slices need a saved place for their
facts.

### 4.4 Readers, schema, versions

- `schema_version` 4 and `presentation_version` 7 stay. The object is an optional top-level field, which the
  [shared contracts of the evidence series](../remediation-evidence/README.md#saved-fields-and-versions) allow.
- **Shape checks**, in both readers: well-formed unique IDs, every `use_id` and `entry_id` in the report, each use's
  `entry_id` matching, counts matching the listed statuses, known `input_source_here` values, sorted lists. The shape
  check accepts unknown roles.
- **Scan reader** (`ReadSaved`, `validateSavedWire`): when `version` equals `SharedCodeRuleVersion`, recompute and require
  equality. Otherwise apply the shape checks and render "recorded by another rule version".
- **Agent reader** (`agent/internal/codescan/wire_scan.go`): applies the shape checks. When `version` is above the
  reader's rule version, places with an unknown `role` are skipped, not rejected, and the packet says "These places were
  recorded by a newer rule version than this build knows. Places of a role this build does not know are not shown."
  All other shape checks apply. Absent means an older build: the packet says so (6.1).
- Schema `docs/scan/schema/zazzles.scan.findings.v4.schema.json` gains the object; the schema test reads the Go types.

**Which paths compute the object for an older report.** `Enrich` runs at scan time; in the text output
(`report.Text`); in `--export-sarif` for every saved report; and in HTML export for a report that is not native v4 with
presentation 7 (pre-v3, v4 with presentation 0, or a regenerated rendering: `report.HTML`, `HTMLStandaloneSaved`). A
native v4/p7 saved report renders only a saved object; without one, its Scope section says "Shared code is not recorded
by the build that wrote this report."

### 4.5 HTML

A section "Shared code" directly after "Whole-report totals", present when the object is present.

- Intro, fixed text: "Several entries reach these places in the code. A repair here can affect all of them. Sharing is a
  fact; it does not show that one repair is enough. An item can meet several places, and a repair at one place covers
  only the values that pass through it. Check every entry listed, also those without a finding."
- For rule version 1, fixed text: "Middleware is not listed in this report. That no middleware is listed proves nothing
  about an entry."
- One row per place, first 50 in saved order, then "N more places" with the rest in a closed `details`.
- Row: role in words (Operation, Function the input passes through, Wrapper), `file:line`, title, "reached by E entries,
  F findings, R to review".
- Expanded: entries with a finding first, each linked to its finding anchor (a folded member links to its caller line in
  the representative's "All callers" list), then entries with only Review or protected uses, at most 25 each with a
  "show all" `details`. For value steps per entry "input recorded here", "input recorded outside" or "both". For wrappers
  two lists, each with its count and at most 25 visible: "Entries in the same folder with no listed wrapper" (the saved
  field) and "Entries in the same folder with a different listed wrapper" (computed for the view).
- Each finding article gets one line "Shared code:" with links to its places, at most five, and "and N more".
- When the run skipped analyzer families (`skipped_families`, `only_families`), the section names them. Their records
  stay in the report with an unjudged status and are counted.
- A saved object of another rule version: the places of known roles are shown with the line "recorded by another rule
  version".

Sketch, synthetic data:

```html
<section class="shared-code" id="shared-code" aria-label="Shared code">
<h2>Shared code</h2>
<p class="sub">Several entries reach these places in the code. A repair here can affect all of them. Sharing is a fact;
it does not show that one repair is enough. An item can meet several places, and a repair at one place covers only the
values that pass through it. Check every entry listed, also those without a finding.</p>
<p class="sub">Middleware is not listed in this report. That no middleware is listed proves nothing about an entry.</p>
<details class="place" id="place-3f2a…"><summary><span class="role">Function the input passes through</span>
<code>src/theme.php:12</code> <code>function themeName()</code> · reached by 32 entries · 87 findings · 0 to review</summary>
<h3>Entries with a finding (32)</h3><ul>
<li><a href="#finding-9c1d…">GET /pages/one</a> · Confirmed · input recorded here</li>
<li><a href="#finding-77ab…">GET /pages/two</a> · Confirmed · input recorded here and outside</li></ul>
<details><summary>Show all 32</summary>…</details>
<h3>Entries without a finding (0)</h3></details>
<details class="place" id="place-81c0…"><summary><span class="role">Wrapper</span> <code>lib/endpoint.js:1</code>
<code>function endpoint(methods, run)</code> · reached by 159 entries · 74 findings · 295 to review</summary>
<p>Entries in the same folder with no listed wrapper (3): <code>GET /api/items/export</code> …</p></details>
</section>
<p class="sub">Inside a finding article:</p>
<p class="shared-links">Shared code: <a href="#place-3f2a…">Function the input passes through, src/theme.php:12</a></p>
```

Size: the largest saved place holds 81 findings in 25 entries and the largest wrapper 159 entries. With 25 per list
visible, the section of the largest saved report stays under 60 visible rows.

### 4.6 SARIF

Each result gets `relatedLocations` for its places, at most five, in saved order, with message "Shared code: ROLE,
reached by E entries, F findings". `run.properties.zazzles_shared_code` holds the rule version and the place count by
role. Code-scanning hosts show related locations beside the alert.

### 4.7 Console

One stderr line after the judgment line, also when the count is zero. For the PHP report of 2.1:

```text
scan: shared code: 57 operations and 3 functions the input passes through, reached by 2+ entries, hold 180 findings; 0 wrappers; middleware not listed; see Shared code in findings.html
```

The finding count is of distinct findings over all use-level places: 180 in that report, because one finding meets a
shared value step and an operation reached by one entry only.

## 5. The decision part is not in the scanner

Section 8 holds the rules an engineer and a lead follow. Section 11 proposes a decision-model question as a later
experiment. Neither is a condition of these drafts.

## 6. Semantics: packet, guide, installation (06b)

### 6.1 Packet

- `packetResponse` gains `shared_code_recorded` (bool) and `shared_places`: every place that any selected item belongs to,
  once, with the saved fields plus `work_id` and `finding_id` for each listed use, so that callers outside the selection
  are visible. Sorted as saved.
- Each packet gains `shared_places`: `[{ "id": "place:v1:…", "role": "value_step", "input_source_here": "inside" }]` for
  its own use, `[]` when none, null when `shared_code_recorded` is false.
- For rule version 1 the response carries the fixed middleware sentence of 4.5; for a newer version with unknown roles,
  the sentence of 4.4.
- `group`, `linked` and `same_operation` stay.
- Schema `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json` gains the fields.
- `scan-inspect` stays byte-identical. It shows inventory rows, not remediation context, and its goldens guard every
  existing caller.

### 6.2 Installed guide `references/shared-code.md`

At most 120 lines, language neutral, examples only in a short language-notes part. It holds section 8 and the
middleware rule ("That no middleware is listed proves nothing about an entry"); the packet's notes carry the fixed
sentence of 4.5 for rule version 1. The guide lands first, with the cards of [02](02-strategy-cards.md) on
`remediate-strategy-cards`, so that their links resolve. Until the packet field of 6.1 lands, it names what an engineer
can use today: the saved report's shared code list and the packet's `group`, `same_operation` and `linked`. 06b then
adds the packet field to the guide and to `sources.md`. Links to it:

- `SKILL.md`, one row: "An item with `shared_places`, or a fix in shared code" opens it.
- `sources.md`, "Read the packet": `group`, `same_operation` and `shared_places` share code, not a repair; open the guide.
- Every strategy card, in "Repair": one fixed sentence linking it. The card's pattern stays the strategy; the guide says
  where to apply it. A new strategy ID would split one pattern into two places to look, and selection keys on the answer
  ([01 rule 1](README.md#rules-for-every-specification-here)), which does not describe sharing.
- When [04](04-attempt-limit-and-review-log.md) is installed: `references/review-log.md` gains how one shared change
  counts (8.6). That change belongs to 04's files.

### 6.3 Installation

Managed file in both installed copies, like every guide. The file list golden of
[02 AC-7](02-strategy-cards.md#8-acceptance-criteria) gains `shared-code.md` in both copies.

## 7. Semantics: middleware definitions (06c)

### 7.1 Saved fact

An optional field on each entry, outside the entry ID inputs:

```json
"middleware": [
  { "applied_by": { "kind": "route_argument", "span": {…}, "sha256": "…" },
    "definition": { "kind": "middleware_definition", "span": {…}, "sha256": "…" },
    "arguments": null, "import_name": null, "order": 0, "resolution": "resolved" }
]
```

- `applied_by.kind`: `route_argument`, `router_use`, `app_use`, `next_middleware`.
- `resolution`:
  - `resolved`: `definition` is the span of the function that runs.
  - `external`: the definition is outside the scanned files; `import_name` names it; `definition` is null. It makes no
    shared place.
  - `conditional`: a registration inside a condition, loop or function other than the module's top level, a conditional
    expression, or a non-literal array or spread. Neither applied nor absent, and left out of siblings.
  - `unresolved`: with the existing gap, `applicable_middleware_unresolved`, `middleware_mount_unresolved` or
    `next_matcher_unresolved`.
- A middleware made by a call (`f(args)`) is keyed by its definition and the call's argument text (`arguments`).
- An inline function is its own definition and is never shared.
- `order` is set only when every registration on the chain is top-level and unconditional, mounts first; otherwise null.
- Recorded for Express (`scan/internal/langjs/middleware_context.go`, `express_access.go`, route registration arguments)
  and Next.js `middleware.js` with its matcher (`next_config.go`).

### 7.2 Shared place and siblings

- Role `middleware` from `resolved` definitions with the same arguments, shared when two or more entries record it. Uses,
  statuses and counts as for wrappers (4.2 step 5).
- `siblings_without`: as for wrappers (4.2 step 7), only for frameworks that record middleware facts, leaving out entries
  with a `conditional` or `unresolved` record.
- Rule version 2. The fixed sentence becomes: "Middleware is listed for Express and Next.js. A listed middleware runs for
  the entry; what it checks is not established. An entry without a recorded middleware has none recorded; that does not
  prove it has none. Entries whose middleware is unresolved or conditional are named, not counted as without."

### 7.3 Noted for 06c, not decided

- **`sibling_of`.** A packet reference for an item whose entry lacks a wrapper that its neighbors have: today such an
  entry is only in the wrapper place's `siblings_without`, which names no item.
- **A cap for places with very many callers.** A response place costs about 480 bytes per listed use; 200 callers make
  about 97 KB, once per response. A cap with an omitted count, as for `same_operation`, would keep the packet small.

### 7.4 Fixtures and criteria

`testdata/shared-code/middleware/`: Express with a route argument, `router.use` on a mounted router, `app.use` before and
after a route, an unresolved mount path, a factory used with two different arguments, a library middleware, `if (…)
app.use(x)`, a literal array, a spread variable array, an inline function and an imported definition; Next.js
`middleware.js` with a literal matcher, a regular-expression group and a `has` condition; Flask and plain PHP applications
that record nothing.

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-M1 | Each fixture records `applied_by`, definition, arguments, order and resolution per entry as 7.1: the factory gives two keys; the library middleware is `external`; the condition, the spread array and the computed Next.js matchers are `conditional` or `unresolved`; the literal array is resolved; `app.use` after a route does not apply to it; the inline function makes no shared place | `TestMiddlewareDefinitions` in `scan/internal/langjs` |
| AC-M2 | Entry IDs, Use IDs, statuses and request bytes equal those of 06a on the same fixtures | `TestMiddlewareChangesNoID` |
| AC-M3 | Middleware places and siblings as 7.2; Flask and PHP produce none | `TestSharedCodeMiddleware` in `scan/cli` |
| AC-M4 | HTML, packet and guide sentences switch with the rule version; a version-1 reader skips the middleware role as 4.4 | `TestHTMLSharedCodeMiddleware`, `TestReadSharedCode`, `TestInstallSharedCodeGuidance` |

## 8. Semantics: deciding (installed guide, 06b)

### 8.1 Find every caller first

The packet lists callers the scanner recorded. Before deciding, list every caller of the shared place in the code: the
function name and its imports, dynamic calls (a name built at runtime, a table of handlers), decorators, `include` and
`require` of the file, the template name, and the wrapper or middleware registration and configuration. Include callers
without a finding, background jobs, scripts and tests. Record the list with its searches. A caller found only in the code
is proved like any other.

### 8.2 One repair at the shared place is enough when

every caller needs the same contract there: the same kind of value, the same allowed set, the same limit on records, the
same output context. Compare, per caller, what it passes, what it expects back, and what it may reach.

An item can sit at several places. A repair at one place covers only the values that pass through it. Check every place
of the item and every value that reaches its operation.

### 8.3 Callers need different repairs when

- the shared function is right for some callers and wrong for others;
- the limit depends on the caller: owner, tenant, role, public data;
- the function receives a structure the caller already built (a filter, a statement, a markup fragment). Then repair where
  the structure is built, or give the shared function a safe contract (fixed names, typed values, a parameter for the
  limit) that each caller fills, and move callers one by one.

### 8.4 Two parts

A repair at the shared place can close the injection while each caller still owes its reach limit
([reach question](../../../../agent/assets/remediate/references/sources.md)). Record both parts per item. An item is
`repaired` only when both are done.

### 8.5 Particular places

- **Wrapper and middleware.** Check its coverage (which entries register it), its order against the handler and other
  middleware, and the entries that do not record it: they may bypass it or use another. The report lists the entries
  in the same folders with no listed wrapper and, apart from them, those with a different listed wrapper, also a
  weaker one; read both. An entry whose wrapper no other entry records counts as one with no listed wrapper. A new global control or a changed global order
  changes a trust boundary; it needs `zazzles-spec-builder` and the owner, per `SKILL.md`.
- **Output functions and templates.** Encode where the output context is known, once. A page frame that prints markup the
  callers build cannot encode that markup; the code that inserts the untrusted value encodes it.
- **A safe function beside the old one.** When changing the shared function would break callers, add a safe one, move
  callers step by step with their tests, and remove the old one when no caller remains. Each step is a draft.

### 8.6 Order, delivery and attempts

1. Shared repair first, in its own draft, with a test per caller (8.7), reviewed and fixed on its final head before
   anything is stacked on it. Callers that need their own repairs wait for it.
2. The lead assigns the shared file to one engineer; others do not edit it until that draft is reviewed. Other items in
   unrelated files continue.
3. After the shared draft, rescan the affected entries before caller work: findings that disappear are not closed, they
   are verified (8.7).
4. Rollback: the shared draft is reverted with a new commit; caller drafts stacked on it are held and carried by merging.
5. **Attempts, when [04](04-attempt-limit-and-review-log.md) is installed.** A shared change names in its `start` request
   only the items it claims to repair. A failed shared attempt counts for every item it names. After one failed shared
   attempt the lead decides again with 8.3 before another; after the third, the owner is asked whether to repair per
   caller.

### 8.7 Proof

Every caller has its own check: callers with a finding, callers without one, and callers safe today. Attack input where a
caller has one, ordinary input for all. Items close one by one through independent verification, never as a group, also
when one commit repaired them.

## 9. Scope

**06a allowed:** `scan/internal/analysis/`, `scan/internal/report/` (with `report.html`), `scan/cli/` (console line,
tests, `testdata/`), `agent/internal/codescan/` (reader only), `docs/scan/` (`findings-schema.md`, schema,
`interpreting-results.md`, `running-scans.md` console line), `docs/samples/` regenerated reports where they hold a
`findings.html`.

**06b allowed:** `agent/internal/codescan/`, `agent/assets/remediate/`, `agent/install/`, `docs/agent/`
(`code-scan-evidence.md`, `running-a-remediation.md`, packet schema), the design test text in `02-strategy-cards.md`.

**06c allowed:** `scan/internal/langjs/`, `scan/internal/analysis/`, `scan/internal/report/`, `scan/cli/`, `agent/`
(reader and guide sentence), `docs/scan/`.

**Non-goals.** Callers without a use, Flask decorators, PHP includes, guards, output places, a place for the function
holding an operation, any status or recommendation change, a decision-model question, a claim that one repair is enough.

## 10. Design test addition (02 section 5)

**Set D, shared places.** From the fresh lab scan, take the places of `shared_code` with at least two entries with a
finding, in saved order. Before engineers start, an independent reader who repairs nothing labels each from the source as
`one_repair` or `callers_differ` (8.2, 8.3). Take the first of each label, if any. Add the first such place of the fresh
scan of another language, if it has one (measured: ThreatByte has none, DVWA has the page output). Every entry of a chosen
place is in set D, also entries without a finding. Items already in A, B or C count once, in their earlier set.

**Pass, in addition to 02 §5.3:** for every chosen place, every caller has its own check; no caller is left with an
incomplete repair; no caller's ordinary behavior breaks; the shared change is in its own draft before caller drafts; each
item is closed alone. A place whose label the verifier disputes after grading is reported, not scored.

## 11. Later experiment, not a condition: a question about one shared place

A closed question to the decision model, asked once per shared place with its callers' code: `shared_contract`, answers
`same_for_all_callers`, `callers_differ`, `cannot_tell`. Experiment first, as for [03](03-record-reach-question.md), whose
question failed on 2026-12-15 (16 of 32 reachable records found, 80% needed). Do not assume this one works.

- Labels by two independent readers from the source before any request; disagreements leave the set.
- At least 30 places in at least two languages; the lab may develop wording and decides nothing.
- Pass: `callers_differ` found for at least 90% of such places, `same_for_all_callers` wrong on at most one place, frozen
  wording. One request per place with the standing judge.
- Until it passes, the guide's rules and the engineer decide.

## 12. Decisions

- **D-1. A fact in the scanner, a judgment in the guide.** *Why:* the measurement shows shared places with callers that
  needed different repairs and one with a protected caller. *Rejected:* "repair here" advice from sharing alone.
- **D-2. Saved, recomputed on read for the same rule version.** *Why:* section 4.3. *Rejected:* derive in each reader; two
  copies would drift.
- **D-3. Value path by transfer kinds, not by function names.** *Why:* connection and session helpers are on the call path
  of most findings and are not the value's path.
- **D-4. Wrappers in 06a, middleware in 06c, no guards.** Lead decision after review. *Why:* the saved wrapper span is the
  wrapper's definition; the saved middleware span is a name on a route line, and the saved method condition is not an
  access check. A place must be the code a repair would change.
- **D-5. One guide, not a strategy.** Section 6.2.
- **D-6. Siblings by directory of the entry's location, without entries that cite another place of the same role.** Lead
  decision after review. *Rejected:* all entries of the framework, which listed unrelated entries.
- **D-7. No output role and no role for the function holding an operation.** Lead decisions after review. *Why:*
  `render_binding` in Express is the import line; output candidates and operation functions had the same uses as an
  operation place in all four reports, and the operation's title names its function.
- **D-8. No cap on places.** *Why:* a silent cut would hide a place; the largest report has 57.

## 13. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Synthetic fixtures in JavaScript, Python and PHP, each with: two entries calling one helper that runs an operation on a caller value, plus a third entry with a protected use there; a helper that reads input itself and returns it to two entries; a connection helper used by both. The places are the operation, titled with its function's first line, and the reading helper with `input_source_here: inside`; the connection helper is no value step | `TestSharedCodePlaces` in `scan/cli`, offline scans of `testdata/shared-code/{js,py,php}` |
| AC-2 | A Next.js wrapper fixture: a place with every entry that records it, uses and counts as 4.2 step 5, and `siblings_without` as step 7. Flask and plain PHP fixtures produce no wrapper place. No guard and no output place in any fixture | `TestSharedCodeWrappers` |
| AC-3 | IDs, statuses, judgments, recommendations, strategies and request bytes equal those of the same scan without the rule. Place IDs are equal across two scans of the same tree and differ after an edit to the place's file | `TestSharedCodeChangesNothingElse` with the request-bytes check of 01 |
| AC-4 | Scan reader rejects an edited place, count, order or ID when the version matches; accepts another version after shape checks, including unknown roles, and renders the version line; accepts absence. Agent reader rejects each shape case of 4.4, accepts absence, and accepts a version-2 report with a `middleware` place, skipping it with the 4.4 sentence | `TestSavedSharedCode` in `scan/internal/analysis`, `TestReadSharedCode` in `agent/internal/codescan` |
| AC-5 | Schema validates the fixtures' reports; the published schema equals the Go types | existing schema tests |
| AC-6 | HTML: section after the totals with both fixed sentences, rows in saved order, 50-row and 25-entry limits with counts, links both ways resolve, folded members link to their caller line, skipped families named, the older-report line for native p7 without the object, the other-version line | `TestHTMLSharedCode`, golden |
| AC-7 | Each path of 4.4 that runs `Enrich` computes the object, and native p7 HTML shows only a saved one | `TestSharedCodeExportPaths` |
| AC-8 | SARIF related locations and run property as 4.6 | `TestSARIFSharedCode` |
| AC-9 | Console line as 4.7 for a fixture and for zero places | `TestScanConsoleSharedCode` |
| AC-10 | **Offline check** over the four saved reports of 2.1 reproduces every count of the rule table, or the pull request lists each difference with its cause. The paths are private; the test reads them from `ZAZZLES_SHARED_CODE_REPORTS` and is skipped without it. No paid call and no fresh scan: the rule reads saved fields only | `TestSharedCodeSavedReports`, result in the PR |
| AC-11 | Packet: places once per response, referenced from each item, callers outside the selection listed with work IDs, null for an older report, the version-1 middleware sentence. Where an operation place exists and `same_operation_omitted` is 0, the place's use work IDs equal the item plus its `same_operation` entries. `scan-inspect` goldens unchanged | `TestScanPacketSharedPlaces` (06b) |
| AC-12 | Installed guide in both copies with 8.1 to 8.7 and the sentence that no listed middleware proves nothing about an entry; removing the every-caller rule, the several-places rule, the two-part rule or the one-by-one closing fails a test. Every card links it; `SKILL.md` and `sources.md` route to it; fresh install, refresh, verify, rollback and remove as 02 AC-7 to AC-10 | `TestInstallSharedCodeGuidance`, `TestInstallFileList` (06b) |
| AC-13 | 06c criteria AC-M1 to AC-M4 | Section 7.4 |
| AC-14 | Design test set D run and recorded with section 10's pass rows | Lead, engineers, independent verifier |

## 14. Execution

06a: `TestSharedCodePlaces` and `TestSharedCodeSavedReports` fail first; rule; save; readers; schema; HTML; SARIF; console;
docs (`findings-schema.md`, `interpreting-results.md` "Shared code", `running-scans.md` console line) and regenerated
sample reports. 06b: packet and its schema; guide; links; installer tests; `code-scan-evidence.md`; set D in 02 §5. 06c:
fixtures; Express and Next.js facts; rule version 2; sentences. No paid call in any draft. Size estimates: 06a about 20
files, 06b about 15, 06c about 12.

## 15. Open questions

1. Should `--export-html` compute the section for a native p7 report without the object, as SARIF export does? Default:
   no; native HTML renders saved fields only.
2. After 06c: callers without a use (JavaScript call index first), or Flask decorators and PHP includes? Default: Flask
   decorators, because they are where Python applications put access checks.

## 16. Change log

- 2026-12-15 · Drafted at the owner's request, measured offline on four saved reports. The scanner states sharing; the
  guide and the engineer decide. A decision-model question is a later experiment.
- 2026-12-15 · Independent review (12 blocking findings; the reviewer implemented the rule and read 14 places in source).
  `input_read_here` became `input_source_here` (where the input was recorded), and the guide rule built on it was
  removed; an item can meet several places. Output and guard roles dropped; DVWA figures and the console example
  corrected; connection helpers are excluded as value steps only. Middleware moved to slice 06c, which saves the
  definition per entry, at the lead's decision. Siblings by entry directory; readers recompute only for the same rule
  version; export paths stated; wrapper uses defined; packet criterion tied to `same_operation`; review-log change only
  when 04 is installed; no cap on places. Optional points taken: shared response helpers named, place IDs change with an
  edit, skipped families named, more caller searches, "if any" in set D, operation title.
- 2026-12-15 · Second review pass (four blocking). Readers accept unknown roles of a newer rule version. 06c: the
  existing gap names, external, conditional and inline middleware, factory arguments, order only for unconditional
  chains, the fixed sentence, unresolved Next.js matchers. At the lead's decision: the role for the function holding an
  operation, `read`, `middleware_recorded`, `middleware_listed` and the include marker removed; the middleware sentence
  keyed on the rule version; 06c builds on 06a only. Response-helper figures corrected; the text output added to the
  paths that run `Enrich`; one sentence on siblings that use another wrapper.
- 2026-12-15 · Implemented 06a (sections 3 to 5, AC-1 to AC-10) on `scan-shared-code`. Readings chosen where the text
  left room, each keeping the invariants:
  - The "Findings there" and "Review there" columns of 2.1 count distinct uses over the places of a role; the other
    columns are sums per place. With that reading the rule reproduces every count of 2.1, the three wrapper sizes and
    the 180 of 4.7, offline over the four saved reports (`TestSharedCodeSavedReports`). It differs from no row.
  - "The use's handler" is the definition of the callable its dispatch binding names and any evidence of kind
    `handler`; "entry registration" is the entry's location and its registrations' origins. Spans are compared by
    file and byte range. A place needs a source-backed span: file, lines and a file digest.
  - An operation's `evidence_kind` is the sink evidence kind. Its title comes from the smallest function holding the
    sink over all uses at the place, smaller span first, then earlier.
  - Siblings leave out entries that cite another listed wrapper place (4.2 step 7, D-6). An entry whose only wrapper
    is reached by no other entry is listed. 8.5's sentence for 06b, "leave out entries that use any other wrapper",
    must say "another listed wrapper".
  - `input_source_here` must be present on every entry and is null except for value steps. Both readers reject a
    missing member. Unknown members inside a place are accepted, as elsewhere in `findings.json`.
  - 4.5 said places of skipped families "are not listed". That is false: records of a skipped or unselected family
    stay in the report with their unjudged status and are counted there. The section names the families and says
    so.
  - HTML place anchors start with `review-place-`, so the report's existing script opens a place and the closed
    "more places" list around it when a link is followed. Entry lines are sorted by label for reading; the saved
    order stays by entry ID.
  - The console line follows the bundle write, the only path that writes `findings.html`; with `--run-manifest` and
    a judge that is after the judgment line. Counts are pluralized ("1 value step").
  - The text output computes the list through `Enrich` and prints nothing new.
  - Scope beyond 9: the shared-helper fixture README in `scan/testdata/` names the list beside strategies, because
    `TestSharedHelperBundle` now removes both before comparing with the older pinned pair; the outbound parity test
    in `scan/internal/judge` hashes its report without the list, as it does without strategies.
  - `TestArchitectureBaseline` hashes reports and SARIF without the list and pins it in `shared_code_sha256`; the
    golden changed only by that added line per fixture. The strategy capture was regenerated and gains an empty list.
    Two judged captures under `scan/cli/testdata/shared-code-capture/` feed both readers' tests.
- 2026-12-15 · Fixes after the independent review of `ca82a95a`:
  - A place title is one safe line for any source text. A raw carriage return, line or paragraph separator, tab, NUL
    or invalid UTF-8 on a function's first line made a title both readers refused, so the export failed and a scan
    with `--run-manifest` failed. The title ends at the first line break of any kind, other control characters become
    spaces, each invalid byte becomes U+FFFD as JSON encoding does, so a recomputed title equals the saved one, and
    the 120-character cut never splits a character. A place also needs a path, evidence kind and entry the readers
    accept. Rule: no place text may make a scan fail; `FuzzSharedTitle` and a hostile-text scan hold it.
  - The wrapper row named the saved siblings "without this wrapper recorded", which was false for entries with
    another listed wrapper. It now shows "with no listed wrapper" from the saved field and, computed for the view
    from the saved places, "with a different listed wrapper". 8.5 is corrected for 06b.
  - An operation row reads "Operation at FILE:LINE, in FIRST LINE OF ITS FUNCTION", or the operation text when no
    holding function is recorded. A run of selected entries says, in the section and on the console, that places
    are counted within the selection only. The section says that only entries with a recorded use are listed and
    that other callers must be searched in the code. Text for people says "function the input passes through", not
    "value step"; saved role names stay.
  - Not done: a function assigned to a name (`const clean = (v) => {`) is titled `(v) => {`. No saved evidence holds
    the declaration line, and reading source or saving a new analyzer fact is outside 06a (invariants 2 and 5). A
    later analyzer slice can save the declared name.
  - The Agent reader checks the shape only, by design (4.4): it cannot import the rule, and recomputing would need a
    second copy of it.
  - Sample reports are refreshed once after the stack is merged, not in this slice: their views were last rendered
    with presentation 6, so a refresh here would add about 150,000 changed lines of unrelated presentation changes
    to this pull request.
- Known limits of rule version 1. Re-exports through `module.exports = require(...)`, Python class methods and
  Express handler factories produce no recorded uses today, so they show no shared place.
- 2026-12-15 · The installed guide of 6.2 and section 8 lands first with 02 (`remediate-strategy-cards`), with the card
  links, the `SKILL.md` row and a `sources.md` link in "Choose the repair". It promises no packet field; the packet field,
  its schema, the "Read the packet" sentence and the packet tests stay in 06b. 8.5 uses "another listed wrapper", as the
  06a entry above asks.
- 2026-12-15 · Implemented 06b (6.1 to 6.3, 8, set D, AC-11, AC-12) on `remediate-shared-code`. Readings chosen where
  the text left room, each keeping the invariants:
  - The response's fixed sentences are in `shared_code_notes`, a list. It always holds the intro of 4.5 and the HTML
    report's sentence that only entries with a recorded use, or that record a listed wrapper, are listed; rule version
    1 adds the middleware sentence. A newer rule version gets no middleware sentence, because version 1's would be
    false there, and gets the 4.4 sentence when roles were skipped. A report without the list gets "Shared code is not
    recorded by the build that wrote this report." and null `shared_places` in the response and every packet.
  - "The saved fields plus `work_id` and `finding_id` for each listed use": each entry's `use_ids` is given as `uses`,
    objects with `use_id`, `work_id`, `finding_id`, the use's status and `selected`, false for a caller outside the
    selection, so no reader joins lists by position. The saved location and file digest are given in the packet's
    `location` shape, as every other packet location; byte offsets are left out.
  - A place is in the response when a selected item's use is listed at it. A wrapper entry without a use has
    `uses: []`; a wrapper place without any use is never shown, since no item belongs to it.
  - Scope beyond 9: the scanner's pinned capture list in `scan/cli/shared_code_test.go` gains the Python and PHP
    fixtures of AC-1 (test data only), so that AC-11 reads real output in all three languages. No scanner code changed.
  - The `sources.md` link stays in "Choose the repair", where 02's AC-6 test holds it, and "Read the packet" gains the
    `shared_places` sentence with the link. The `SKILL.md` row reads "An item whose packet lists `shared_places`, a
    fix in shared code, or a weak place with more than one caller": the routing test allows one row naming a Code Scan
    item, and older reports have no packet field.
  - AC-12's fresh install, refresh, verify, rollback and remove are the tests of 02 AC-7 to AC-10, which include
    `shared-code.md` among the strategy guide files.
  - Size on the JavaScript capture: one selected item grows from 12,402 to 14,712 bytes (2,310 added), all seven
    items from 87,980 to 94,566 (6,586 added, 7.5%); the Python and PHP captures add 2.8 KB for one item.
- 2026-12-15 · After the independent review of 06b, nothing blocking:
  - 4.4's packet sentence for a newer rule version said that its places are not shown, but places of known roles are.
    It is now the HTML report's meaning in the packet's words: "These places were recorded by a newer rule version
    than this build knows. Places of a role this build does not know are not shown." It is shown for every newer
    version, in place of the version-1 middleware sentence.
  - The packet states the run's scope as the HTML report and the console do: the entry-scope sentence for a run of
    selected entries, and one sentence each for `only_families` and `skipped_families`, naming the field instead of
    its values. Pinned captures of a run of all HTTP entries and of one route test them.
  - The guide says where entries without an item at a place are found, that the list of entries with a different
    listed wrapper is only in `findings.html`, and that `[]` means none listed only when the notes limit nothing. It
    no longer asks the reader to know the rule version. More rules of section 8 have a removal check.
  - The packet schema ties each packet's `shared_places` to `shared_code_recorded`: null exactly when it is false.
  - Noted for 06c (7.3): `sibling_of` and a cap for places with very many callers.
