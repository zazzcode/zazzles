# 07 · The middleware part of the report and the packet

Shared code in Code Scan results · A and B · 2026-12-17. The project owner is the deliverable
owner. One tracked contract, one future draft from `report-middleware` to `report-registrations`,
human merge only. Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

[06](06-middleware.md) saves which functions the application hands to other code and which
entries share a line or an object with them. Nobody sees it yet. A person who plans repairs
needs to see two things at once: this function has a problem inside, and it is registered
for 140 entries. That one repair comes before a repair in a single route.

In the NestJS gateway sample one function, `publicScope`, removes the security headers and
answers any origin with credentials. It is handed to the server object once. No route calls
it, so today its problems would sit under one function entry and look like a local matter.

### What changes

The report gets a fourth part, between shared code and routes.

```text
Settings · Shared code · Middleware and registered functions · Routes
```

```text
Middleware and registered functions      7 recorded · 2 with problems inside

publicScope()   apps/gateway/src/edge/edge.ts:62
  Handed to `fastify` at edge.ts:109        No recorded entry names `fastify`
  2 problems inside · Review                [Go to the problems]
  Whether and when it runs is not established.

requireLogin()   middleware/auth.js:6
  In the registration of 9 recorded routes  [All 9]
  Not in the registration of 3 other routes on `router`   [Show]
  No problem recorded inside. What it checks is not established.
```

A problem keeps its home. The part is a view: it links to problems wherever they live and
adds the entries behind each function. A route shows the registered functions of its own
lines and of its object. The repair packet carries the same facts in the fields that
[05](05-agent-packet.md#4-decisions) reserved.

### Review model

One upper layer. Target the immediate parent while open and `stage` after it lands. People
and the Agent get the same wording in one change.
Use the assigned sibling worktree for the whole lane. See [branch ownership](README.md#pull-requests)
for the sequence diagram, bases, estimates and propagation rules. Use `gh-stack` in this lane.
Rebase only unpublished layers. Merge the updated base into published feature branches.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order),
[implementation gates](README.md#implementation-gates) for the linked orientation, standards
and repository checks, [performance](00-performance.md#7-test-strategy) and
[saved results](../../architecture/saved-results.md#the-two-readers).
Check [the index](../../standards/index.yaml) again against section 3 before editing.
Prior contracts · [06-middleware](06-middleware.md#2-invariants-and-cross-branch-contract)
and [05-agent-packet](05-agent-packet.md#4-decisions).
Read [registered functions](design.md#24-registered-functions), [impact](design.md#impact-what-to-repair-first),
[page requirements](design.md#4-the-report-for-people), [packet](design.md#agent-packet)
and [guidance structure](../../standards/agent-skills.md#progressive-disclosure).

## 2. Invariants and cross-branch contract

Preserve each entry, use, invocation and finding ID, raw status, judgment, evidence, fold,
strategy and exact model request. Preserve verification per item. No paid calls, new detection,
manifest keys or changes to comparison identity. Work IDs are stable on identical input bytes.
No new saved field: this step reads rule 3 as 06 wrote it. Homes, cards, the three totals and
SARIF results stay as [03](03-shared-cards.md) and [04](04-saved-cards-and-sarif.md) made them.
The v1 packet keeps its closed shape. A registration gives no status and no home. A tie is
never shown as a call. An entry is never called protected because a function is registered.

## 3. Scope

**Approved shape** · Only this step's row of the [slice table](README.md#pull-requests).
No other branch's implementation belongs here. Paths below are relative to the repository
root. `A` means `scan/internal/analysis`, `R` means `scan/internal/report`, `C` means
`agent/internal/codescan`. Braces enumerate files. Change only listed paths and their
explicitly scoped fixtures. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| N | `A/{registration_view,registration_view_test}.go` | Group rows by definition, join problems by span, count entries and outcomes. No presentation text. |
| N | `R/{registrations,registrations_test}.go`, `R/testdata/registrations-section.html` | The part, its rows and rosters. |
| M | `R/{review,homes,html,html_types,text}.go`, `R/report.html`, `R/report-sort.js` | Part order, route lines, links, filters and the text output. |
| M | `C/{packet_v2,packet_context,packet_shared,wire_shape}.go`, `C/packet_v2_test.go`, `agent/cli/{scan_packet_v2,scan_packet_shared}_test.go` | Fill the reserved fields within the limits of 05. |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | The inner shape of the reserved fields. |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/shared-code.md`, `agent/install/shared_code_guide_test.go` | What a registration means for a repair and its order. |
| M | `docs/scan/{README,glossary,interpreting-results,running-scans,nextjs-support}.md` | The new part, its words and its limits. |
| M | `scan/cli/{shared_code_test,registrations_test}.go` | End-to-end journeys on the fixtures of 06. |

**Excluded** · No scanner or adapter edit, no saved field, no model request, no SARIF result
for a registration, no status. No unrelated cleanup or refresh of published samples.

## 4. Decisions

- **One row for each registered definition, with its lines under it.** Group the saved rows
  by definition. An inline function is its own definition. Sort the part by worst active
  outcome of the problems inside, then by entries behind the function, then by file and offset.
  A function with a problem inside therefore stands above one that is only registered.
- **Find the problems inside by position.** A use belongs to a registered definition when
  its sink lies inside the definition's span in the same file and digest. This covers a
  function, a class with all its methods and an inline function with one rule. It needs no
  name. The problems keep their homes: a shared card when two entries reach the line,
  otherwise the entry that reached it. The row links there. The problem's own page gets one
  line back: “Inside `publicScope()`, which is registered. See its entries.”
- **Count the entries behind a function honestly.** Use these words and no others.

  | What is known | Wording |
  | --- | --- |
  | Tie by own lines | “In the registration of N recorded entries” |
  | Tie by the same object | “Handed to `bus`. N recorded entries are registered on `bus`” |
  | Objects handed to that object | “and M on objects handed to `bus`” |
  | No tie | “No recorded entry shares its line or object” |
  | A `placement` from an existing reader | “Runs before the handler (read from the registration order)” |
  | A `placement` from the model, after 08 | “Runs before the handler (model answer)” |

  Without a placement every row ends with “Whether and when it runs is not established.”
  Every row without a problem inside says “What it checks is not established.” Counts name
  the kinds when they are mixed: “12 entries · 9 routes · 3 function entries”.
- **Compare inside one object, never across.** For a function tied by own lines, the other
  entries on the same object are its neighbors: “Not in the registration of 3 other routes
  on `router`”. Show ten and a link to the roster of the object. This replaces the earlier
  comparison of all routes in a folder: an object is what the code itself groups by, in any
  framework. No comparison for a function tied by the object, for an untied one, or when the
  roster carries `entries_left_out`. The sentence states a fact of the registrations. It is
  no finding and names no missing protection.
- **A route shows its own registered functions.** Under each entry: the functions of its
  own lines, in source order, and one line for its object, “7 functions are handed to `app`”,
  with a link. Never copy the whole list of an object under each of its entries.
- **Fold what is only context.** Untied rows without a problem inside and the count of
  values from packages are folded behind their numbers. A cut of a budget is said in words:
  “40 more lines were not saved.”
- **The packet.** Fill `registrations` and `objects` once for each response with the rows and
  objects of the requested entries and of the selected items' enclosing definitions.
  `registration_ids` on an entry lists the rows of its own lines. `registration_context` has
  one row for each definition: `entries_total`, the outcome counts of the problems inside,
  the object and omitted counts, under the limits of 05. A selected item whose sink lies
  inside a registered definition names it in `registered_in`. The schema of v2 gets the inner
  shape in this change. The notice for rule 3 is one sentence: “Only recorded registrations
  are shown. Whether they run and what they check is not established. Others may exist.”
  Omit the old middleware notice of v1 for rule 3 and add no string to v1's closed list.
- **Repair order.** A registered definition with an active problem inside enters the list
  “Repair once, check each caller” of [03](03-shared-cards.md#4-decisions) and `repair_order`
  of the packet, with the entries behind it as its count and the words of the table above.
  The guide says: repair the function once, then check each entry behind it, and do not
  assume that it runs for all of them.
- **Old reports.** Without rule 3 the part says “Registered functions were not recorded by
  this scan” and the packet keeps `null`. A newer rule shows its notice.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
Check the account before a scoped green commit. Only publish a draft with owner permission.
Never merge into integration or force-push. Only the owner accepts contract or review changes.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, shared files, ordered integration, local log and final commands |
| Contributor, if used | Installed guide and public guides after the wording table is final. Return paths, results and risks before integration. |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Serialize overlapping work in this checkout.
Adapt helper names and test mechanics within scope. Stop for an unresolved decision, missing
reference input, unmatched standard, out-of-scope need or diff, three consecutive failures of
the same test, two failed formatting fixes, changed invariant, lost or duplicate home or
contract drift. Record the issue. Obtain owner direction and update the affected section and
change log before a material change. A cost signal alone calls for investigation.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 07.1 | The four parts stand in the stated order in HTML and text. The three totals of 03 are unchanged on the same input. | `TestReportPartOrder`, existing `TestHomesOutputs` |
| 07.2 | Each state of the wording table renders with exactly its words: own lines, same object, objects handed on, untied, placement from a reader, cut budget. No row says that a function ran or protects. | `TestHTMLRegistrations`, `TestRegistrationsText` |
| 07.3 | A problem inside a function, a method of a registered class and an inline function is linked from its row and links back. Its home, status and card are the same as without the part. | `TestRegistrationProblems` |
| 07.4 | A function in the registration of two of five entries on one object lists the other three as neighbors. No comparison for the object tie, the untied row or a cut roster. | `TestRegistrationNeighbors` |
| 07.5 | A selected item and an entry without work carry their rows, objects and context in v2, valid under the extended schema, with totals and omissions at each limit. Old data gives `null`. v1 bytes are unchanged. | `TestPacketV2Registrations` |
| 07.6 | A registered function with an active problem and 140 entries behind it stands above a card with two callers of the same outcome, in the list, in the text and in `repair_order`. | `TestRepairOrder` |
| 07.7 | Links work with keyboard, script off, print and filters. A roster of 2,000 entries opens within the page budget of 00. Hostile names render literally. | Navigation audit and `TestHTMLRegistrations` |
| 07.D | A reader can tell a registration from a problem, explain the entry count of one function and say what is not established. | [User guide walkthrough](README.md#user-guide-walkthrough) 07 |
| 07.P | Paired costs and improvement review for section 7 recorded. | [00 checks P1–P6](00-performance.md#6-acceptance-criteria) |
| 07.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) and `git diff --stat "$BASE" HEAD` |

## 7. Test strategy

**User guide walkthrough 07.** From the scan index follow “Middleware and registered
functions” to one function with a problem inside, to its entries and back. Then start at
a route and reach the same function. Compare with an older report. Replace the sentence
that says middleware is not listed, and the CLI sample. Check the glossary, the Next.js
page and the Agent guide against the wording table.
Record the [public guide check](README.md#user-guide-walkthrough) before sign-off.

Use the blind fixtures and the capture of 06. Build the remaining states with neutral
records. Compare expanded member sets and exact sentences, never a screenshot alone. In
`TestRegistrationProblems` put one problem in a function reached by two entries (a card) and
one in a function reached by one (local), both registered. Expect two links and two unchanged
homes. In `TestPacketV2Registrations` use 129 entries on one object and a selected entry
past the cutoff. Validate every reference and both omitted counts.

**Sample audit.** On the pinned applications of the [06 inventory](06-middleware.md#7-test-strategy)
read each row of the part against the source and record wrong, missing and unclear rows.
For the NestJS gateway check that the problems inside `publicScope` are linked from its row
and that the row names no entry it cannot show. Sample names stay in the audit.

**Use and cost** · Build the view once from the saved rule. One roster for each object.
Count rows, links and bytes added to the page and the packet. Measure the page with the
largest roster. Run [00](00-performance.md#7-test-strategy) before and after. Use
`go test ./scan/internal/analysis ./scan/internal/report ./scan/cli ./agent/internal/codescan ./agent/cli ./agent/install -count=1`
for the focused run. Names in section 6 are proposed tests unless identified as existing or manual.

## 8. TDD entry point and prescriptive execution sequence

1. Fail the part order and one row of the wording table on the capture of 06.
2. Build the view in `A`: group, join by span, count. Compare on shuffled input.
3. Render HTML and text together. Add route lines, rosters and neighbors.
4. Fill the packet fields and extend the v2 schema. Replay old and new packets.
5. Update the guides and the installed guidance. Run both audits, parity and performance.

**Starting shapes** · `registration_view.go` returns definitions with their rows, problem
references and counts. The report and the packet read the same view. Internal names are
adaptable. Section 2 is binding.

## 9. Definition of done

- [ ] Public guidance ships with this change. The walkthrough in 07.D matches actual output.
- [ ] Required reading and freshly matched standards recorded. No open scope question.
- [ ] Every section 6 row has passing evidence, including the focused command and manual checks.
- [ ] Lower-layer tests and combined contract pass. Diff, size report and all series gates reviewed.
- [ ] Comparative measurements and deviations logged. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

None for this bounded step. Report any contradiction with an owner decision before proceeding.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest
commits before resuming. Append under 07 after each phase. Include standards verification,
dated decisions, phase commits and commands, deviations, evidence locations, QA and rework,
issues and recoveries, contributor results and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 07 in the assigned sibling checkout at its root on report-middleware.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/07-middleware-report.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware
series log. Confirm path, branch, parent, standards, scope and answers before editing.
Use section 5 for halts and assignments. Give explicitly labelled helpers disjoint files
in this same checkout. Serialize overlaps, integrate their evidence and record each phase.
Run 00 before and after. Start with section 8's failing case. Verify every criterion on
the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff,
repeat the focused checks and assess each acceptance row, compatibility, costs and scope.
Look for a sentence that says a registered function ran or protects an entry.
Return PASS or FAIL with evidence, effects and corrections per row. Change nothing.”
Resolve findings. Return scoped work, test evidence, log updates and draft PR text.
No paid calls, push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-17 · Owner direction on general detection and repair order · New step. It takes the
page and packet half of the former step 06 and replaces the three adapters of the former
step 07, which are withdrawn.
