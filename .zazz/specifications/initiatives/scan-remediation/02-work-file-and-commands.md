# Code Scan remediation 02: the work file and its commands

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [01](01-plan-record.md)

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The Agent asks for the plan and saves each step with one command. It never reads the page and never writes JSON by hand.

## Decisions

### D-1: The file

Schema `zazzles.scan.plan-work/v1`. An item that nobody began has no entry. An example with made-up values:

```json
{
  "schema": "zazzles.scan.plan-work/v1",
  "plan_sha256": "9f2c…",
  "read_at": "2027-01-04T09:00:00Z",
  "items": [{
    "item": "entry:.:POST /login",
    "spec_file": ".zazzles/specs/post-login.md",
    "spec": {"unit": "spec", "state": "open", "url": "https://git.example/app/pull/41", "tests": "not_run", "note": ""},
    "approved": "",
    "fix": {"unit": "fix", "state": "planned", "url": "not created yet", "tests": "not_run", "note": ""},
    "answers": [{"finding": "F-02", "answer": "left_open", "note": "Waits for the new sign-in."}],
    "decisions": [{"question": "May a redirect leave this site?", "answer": "", "date": "", "for": "item"}],
    "closed": {"how": "", "why": ""}
  }],
  "scans": []
}
```

- **`spec` and `fix` are the entry of Audit:** the type `Request` of `internal/remediationplan`, with its states, its form of an address and its check. `unit` is `spec` or `fix`. **Why:** one reader and one set of words for both tools.
- **A specification is never `ready`,** because Audit's check asks for passed tests there, and a page of Markdown has none. `approved` stands in its place.
- **`approved`** is the day of the owner's yes. It is no state of a pull request, because a host has no such state.
- **`answers`:** `repair`, `no_change` or `left_open`, one for each finding and Review item of the item. The proof stays in the [review log](../../../../agent/assets/remediate/references/review-log.md), which is private and not in Git.
- **`decisions`:** `for` is `item` or `project`. An empty answer is an open question.
- **`closed`** says how an item was [checked off](../../../proposals/code-scan-remediation-plan.md#checking-off): `repaired`, `cleared`, `answered` or `no_repair`. The last three need a reason, and `no_repair` is the owner's word alone. `not_made` keeps its meaning from Audit: the work failed.
- `scans` is filled by [05](05-phases-scans-and-decisions.md).

### D-2: What is refused

| Refused | Why |
|---|---|
| Another plan, an unknown or doubled item or finding | The file would show the state of something else |
| A fix that is open, ready or merged without `approved` | No code before the owner's yes |
| `approved` while a decision of the item is open | The yes would cover a question that nobody answered |
| `ready` or `merged` for a fix while a finding has no answer | A Review item would be forgotten |
| `repaired` without a merged fix, or `answered` while a finding has no answer or the answer `repair` | It would look done and is not |
| What Audit's check refuses for an entry, such as a form of address or `not_made` without a note | One rule for both |

A refusal prints one line for each mistake, changes nothing and exits 3.

### D-3: The commands

| Command, after `remediate scan-plan` | What it does |
|---|---|
| `show` | The plan with phases and progress, as text or JSON. `--phase N` and `--item ID` make it smaller. The answer has the form of `audit query plan` |
| `check` | Checks plan, phases and work file against each other. With `--source DIR` it names the items whose files changed since the scan |
| `set` | Writes one step of one item: specification, yes, answer, decision, fix, no repair. Then it draws the page again |

- **No lock.** Only the leading Agent writes (R7). `set` writes a new file beside the old one and renames it. When the file changed since it was read, it refuses.
- Plan, phases and work file are taken from the [plans folder](00-plans-folder.md). An option can name another one.
- Phases that the plan does not fit are refused as a whole. An item without a phase is listed.

*Rejected:* several Agents that write with a lock. It needs a lock file, a counter and a rule for a lock that stays behind, and the files would still conflict in Git.

## Scope

**In:** the work file and the phases in `internal/scanplan/`, the three commands, both schemas. In `internal/remediationplan/` only what makes the entry usable from outside. Audit's files and their bytes do not change.
**Out:** the page (03; until then `set` draws nothing), a new scan (05), texts of the Agent (04).

## Acceptance

All tests are new, and Audit's tests pass unchanged.

| # | What holds | Test |
|---:|---|---|
| 1 | One case for each row of D-2, and one whole item that is accepted at each step | `TestWorkOfAScanPlan` |
| 2 | An entry that Audit refuses is refused here with the same words | `TestEntryHasOneRule` |
| 3 | After a whole item the plan has the same bytes | `TestPlanStaysThroughTheWork` |
| 4 | A `set` that is refused or interrupted leaves the old file whole | `TestSetIsWholeOrNothing` |
| 5 | Phases of another plan, an unknown item and an item in two phases are refused as a whole | `TestPhasesAreChecked` |
| 6 | `check --source` names the item whose file changed, and no other | `TestChangedSourceIsNamed` |

## Stop and ask

- The entry of Audit cannot be used without a change of Audit's schema.
