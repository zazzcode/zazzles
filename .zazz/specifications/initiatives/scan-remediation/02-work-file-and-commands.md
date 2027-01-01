# Code Scan remediation 02: the work file and its commands

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [01](01-plan-record.md)

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The Agent asks for the plan and saves each step with one command. It never reads the page and never writes JSON by hand.

## Decisions

### D-1: The two files

**The phases,** `remediation-phases.json`. The [page](03-plan-page.md) writes them, and Go reads them:

```json
{
  "schema": "zazzles.scan.plan-phases/v1",
  "application": "shop",
  "plan_sha256": "9f2c…",
  "phases": [{"phase": 1, "items": ["function:.:lib/hash.ts:hash"]}, {"phase": 2, "items": ["entry:.:POST /login"]}]
}
```

`application` is only for the reader. An item in no phase is listed by `check`.

**The work file,** `remediation-work.json`. An item that nobody began has no entry. An example with made-up values:

```json
{
  "schema": "zazzles.scan.plan-work/v1",
  "plan_sha256": "9f2c…",
  "read_at": "2027-01-04T09:00:00Z",
  "items": [{
    "item": "entry:.:POST /login",
    "spec_file": ".zazzles/specs/post-login.md",
    "spec": {"unit": "spec", "state": "open", "url": "https://git.example/app/pull/41", "tests": "not_run", "note": ""},
    "approved": {"date": "", "spec_sha256": ""},
    "fixes": [{"unit": "fix-1", "state": "planned", "url": "not created yet", "tests": "not_run", "note": ""}],
    "answers": [{"finding": "F-7", "answer": "repair", "by": "", "note": ""}, {"finding": "F-8", "answer": "left_open", "by": "", "note": "Waits for the new sign-in."}],
    "decisions": [{"question": "May a redirect leave this site?", "answer": "", "date": "", "for": "item"}]
  }],
  "scans": []
}
```

- **`spec` and each of `fixes` are the entry of Audit:** the type `Request` of `internal/remediationplan`, with its states, its form of an address and its check. `unit` is `spec`, or `fix-1`, `fix-2` and so on. **Why:** one reader and one set of words for both tools.
- **A specification without a test is never `ready`,** because Audit's check asks for passed tests there, and a page of Markdown has none. `approved` stands in its place. When [nothing is repaired and a test is added](04-specification-and-two-pull-requests.md#d-2-the-way-of-one-item), its `tests` say `not_run` until then. After the yes and with `passed` it becomes `ready`.
- **`fixes` is empty until the Agent sets the first one,** as `planned`, as soon as the specification says that there will be one. Most items have one. **Another one** is the second release of a [repair that needs two](../../../proposals/code-scan-remediation-plan.md#each-phase-goes-to-production-alone), or a new try after a repair that did not work. Its note says which. An entry keeps its pull request for good, so what was merged and scanned is never forgotten. The page shows an open later one in the next phase, and after the last phase in a list of its own.
- **A specification in a private place** has no pull request. Its `spec` is `not_made`, and the note says where it lies.
- **`approved`** has the day of the owner's yes, and the SHA-256 of the specification that the owner read. So a yes counts only for that text. When the text changes, `check` says that the yes is missing. A step `answers` that changes an answer after the yes empties `approved`, so a repair never becomes "not real" without the owner.
- **`answers`** has one for each finding and Review item, by its short id:

| Answer | Meaning | Who says it |
|---|---|---|
| `repair` | It is real. The fix of this item repairs it, or the one of the item in `by`: shared code that this item stands on, or a protection that covers it | The Agent, in the specification |
| `no_change` | It is not real. The note says why | The Agent, in the specification |
| `no_repair` | It is real or not known, and stays as it is for good. The note has the reason | Only the owner |
| `left_open` | Later. The note says what it waits for | Only the owner |

- The proof stays in the [review log](../../../../agent/assets/remediate/references/review-log.md), which is private and not in Git.
- **`decisions`:** `for` is `item` or `project`. An empty answer is an open question.
- **`scans`** has one entry for each later scan, in their order. [05](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding) fills it, and the form is part of this schema from the start. `merged` has each fix that was merged at that time. In a scan that is not `whole`, `missing` is empty, and `fewer` only says that an equal line is there again. Everything else it has too:

```json
{"read_at": "2027-01-11T09:00:00Z", "commit": "c41e…", "findings_sha256": "a90b…", "whole": true,
 "files": [{"path": "routes/login.ts", "sha256": "55d1…"}],
 "merged": [{"item": "entry:.:POST /login", "unit": "fix-1"}],
 "found": ["F-8"], "missing": ["F-7", "F-9"], "fewer": [{"findings": ["F-3", "F-4"], "found": 1}],
 "looked": [{"item": "entry:.:POST /login", "still_there": ["F-9"], "note": "The query moved to lib/find.ts:12 and still takes the name as it is."}],
 "new": [{"type": "nosql-injection", "status": "confirmed_vulnerability", "item": "", "name": "POST /login", "file": "lib/find.ts", "line": 12, "code_sha256": "0b7e…"}]}
```

### D-2: Done is worked out, and never written

Go works out how each finding is settled, and nobody can write it:

| Settled as | When |
|---|---|
| `repaired` | The answer is `repair`, it is gone, and a whole scan names a fix of the repairing item in `merged` |
| `cleared` | It has no answer, it is gone, and a whole scan names in `merged` a fix of an item that this one stands on, or of a protection that covers it |
| `not_real` | The answer is `no_change`, and the specification has the owner's yes and is merged. One that is `not_made`, because it lies in a private place, needs only the yes |
| `no_repair` | The answer is `no_repair`. The owner said so, so nothing more is needed |

**When a finding is gone** stands in [05](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding): a whole scan misses it, and the Agent looked. It stays gone until a scan finds it again. So what is settled stays settled while a later fix is open, and after it is dropped.

**An item is done** when each finding is settled, no pull request of it is `planned`, `open` or `ready`, and a whole scan names each merged fix of it. A protection has no finding: for it the same holds, with at least one merged fix. What that scan still finds stays open in the items of the routes. A route is checked off when all its items are done. `left_open` settles nothing. Before 05 there are no scans, so nothing is `repaired` or `cleared`.

**The state of an item,** for `show` and the page. Its fixes here are its own, and those of each item that an answer names in `by`. One that is `closed` or `not_made` is left out. The first state that fits:

| State | When |
|---|---|
| `done` | As above |
| `left_open` | Only findings that the owner left open are not settled, and no pull request is `planned`, `open` or `ready` |
| `look` | It has fixes, all are merged, a whole scan names each of them, and it is not done |
| `merged` | It has fixes, all are merged, and no whole scan names the last one yet |
| `next_fix` | One fix of its own is merged, and a later one is planned, open or ready |
| `fix_ready`, `fix_open` | The state of its own fix |
| `specification_ready` | It is `ready`: it carries a test that passed, and the yes counts |
| `approved` | The yes counts for the specification. The item waits for its fix, its test, or the fix of an item in `by` |
| `specification` | It has an entry, and no yes that counts |
| `not_started` | It has no entry |

*Rejected:* a field "closed" that the Agent writes. It could say "repaired" without a scan.

### D-3: The commands

All stand after `remediate scan-plan`, and take the files from the [plans folder](00-plans-folder.md) or from `--plans DIR`. Like the other scan commands of `remediate`, they answer in JSON, one line for each thing, with its `kind`. People read the page.

| Command | What it does |
|---|---|
| `show` | First a line `plan` with the checksums of plan, phases and work file. Then one line `item` for each item in the order of the phases, with its phase, entry and state. `--phase N` and `--item ID` make it smaller. `--phase next` is the first phase with an item that is not done and not `left_open`. `--item` also gives its findings |
| `check` | Checks the three files against each other. With `--source DIR` it names the items whose files changed since the last scan that read them, the items with a file whose digest no scan has (`no_digest`), and each specification there that changed after the yes. One that is not in that checkout is named as `not_here`, and never as changed |
| `set REQUEST.json` | Writes one step of one item, and then draws the page again |
| `make --findings FILE --replace` | Makes the next plan. The old plan, phases and work file go together into a folder `done/` with the day. It refuses while a fix is `planned`, `open` or `ready`. **A finding that the new scan misses, and that is neither gone nor settled, goes into the next plan too,** with its place from the old one and the mark `carried`. So nothing leaves the page because a scan missed it |

An answer of `show --item`, shortened:

```json
{"kind":"plan","plan_sha256":"9f2c…","phases_sha256":"77ab…","work_sha256":"c01d…"}
{"kind":"item","id":"entry:.:POST /login","number":4,"phase":2,"stands_on":["function:.:lib/hash.ts:hash"],"state":"specification","findings":[{"id":"F-7","type":"nosql-injection","file":"routes/login.ts","line":28}]}
```

**One request for each step.** Each has `"schema": "zazzles.scan.plan-step/v1"`, `item`, and `work_sha256` from `show`, which is empty before the first step:

| `step` | Other fields |
|---|---|
| `specification` | `spec_file`, `state`, `url`, `tests`, `note` |
| `answers` | `answers`, as in the file. It replaces those of the findings that it names |
| `decision` | `question`, `answer`, `date`, `for`. The same question again replaces its answer |
| `approve` | `date` and `spec_path`. Go reads that file and writes its SHA-256 |
| `fix` | `unit`, `state`, `url`, `tests`, `note`, and for `open` and `ready` also `spec_path`. Go compares it with the yes |
| `looked` | `still_there` with the findings that are, and `note`. It counts for everything of the item that a scan gave to [look at](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding). The same step again replaces it, until the next whole scan |

- **`spec_path` is where the file lies now,** and is not saved. The specification stands on a branch of its own until its merge, so it is often in another checkout than the work file, or in a private place. Go asks Git nothing.
- **No lock.** Only the leading Agent writes (R7). When `work_sha256` is not that of the file, `set` refuses, and the Agent asks `show` again. It writes a new file beside the old one and renames it.

*Rejected:* several Agents that write with a lock. It needs a lock file, a counter and a rule for a lock that stays behind, and the files would still conflict in Git.

### D-4: What is refused

| Refused | Why |
|---|---|
| Another plan, an unknown or doubled item or finding, an item in two phases | The file would show the state of something else |
| A fix that is open, ready or merged, or a specification that is `ready`, without `approved`, or after a change of the text | No code before the owner's yes to this text, and a test is code. `set` refuses the step. When the text changes later, `check` names the item |
| `approve` while a decision of the item is open, or a finding has neither an answer nor is settled already | The yes would cover a question that nobody answered |
| A fix that is merged while an earlier one is `planned`, `open` or `ready`, or another address in an entry that is merged or closed | The first release must come first, and nothing that was merged is forgotten |
| `by` with an item that this one does not stand on, or that is no protection in a phase that covers it | Nobody would repair it |
| `looked` for an item in which nothing is missing, with a finding that a scan found since, or with fewer of several equal ones than the scan has. When these belong to two items, the second look is checked | Only a scan can take back what a scan saw |
| `no_change`, `no_repair` or `left_open` without a note | Nobody could read why |
| What Audit's check refuses for an entry, such as a form of address or `not_made` without a note | One rule for both |

A protection has no finding, so its specification needs no answers. A refusal prints one line for each mistake, changes nothing and exits 3.

## Scope

**In:** the phases and the work file in `agent/internal/scanplan/`, both schemas and that of a step, the commands of D-3. In `internal/remediationplan/` only what makes the entry usable from outside. Audit's files and their bytes do not change.
**Out:** the page (03; until then `set` draws nothing), a new scan (05), texts of the Agent (04).

## Acceptance

All tests are new, and Audit's tests pass unchanged.

| # | What holds | Test |
|---:|---|---|
| 1 | One case for each row of D-4, and one whole item that is accepted at each step of D-3 | `TestWorkOfAScanPlan` |
| 2 | An entry that Audit refuses is refused here with the same words | `TestEntryHasOneRule` |
| 3 | After a whole item the plan has the same bytes | `TestPlanStaysThroughTheWork` |
| 4 | A `set` that is refused or interrupted leaves the old file whole | `TestSetIsWholeOrNothing` |
| 5 | Phases of another plan, an unknown item and an item in two phases are refused as a whole | `TestPhasesAreChecked` |
| 6 | `check --source` names the item whose file changed, and no other. One with a file without a digest is `no_digest` | `TestChangedSourceIsNamed` |
| 7 | One case for each row of D-2, with a scan as a small fixture. Without one a merged fix is not `repaired`. A covered route goes to its end with an answer (`by`) and without one. An answered Review item of the same kind never settles a repair. A later fix that the owner dropped holds nothing open, before and after the scan. A second try opens nothing that was settled, and a route that shared code cleared stays done meanwhile, also when that try is closed. One look settles everything of the item that is missing, also when a limited scan came in between. A second try of a repair needs a scan of its own. `not_real` counts only after the yes | `TestHowAFindingIsSettled` |
| 7a | One case for each state of an item, also with a scan of another route alone, and with a finding that the Agent calls still there: that is `look`. An item with a private specification goes to `done`. A covered route without a fix of its own, before its scan and after one that still finds it. Only Review items and a private specification: not done while the fix with the test is `planned` | `TestStateOfAnItem` |
| 8 | A specification that changes after the yes is named, and its fix cannot become `ready`. A changed answer needs a new yes. A specification with a test cannot become `ready` without one. One that lies in another checkout can get its yes there, and `check` calls it `not_here` | `TestYesCountsForOneText` |
| 9 | A request with an old `work_sha256` is refused | `TestSetNeedsTheLastState` |
| 10 | `make --replace` keeps the three old files together, and refuses while a fix is open. A finding that the scan misses is in the next plan when the Agent called it still there, or when nobody looked yet | `TestTheNextPlan` |

## Stop and ask

- The entry of Audit cannot be used without a change of Audit's schema.
