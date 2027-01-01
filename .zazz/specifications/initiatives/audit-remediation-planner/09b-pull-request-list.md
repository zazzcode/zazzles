# Audit remediation planner 09b — The list of pull requests in the page

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted and built:** 2026-12-30 (model: Claude Opus 5.6) · **State:** built, review 1 answered
**Follows:** [09a](09a-page-after-the-work.md), whose record of the work stays

[Scope](#scope) · [Decisions](#decisions) · [Five questions](#the-five-questions) · [Acceptance](#acceptance) · [Open](#open)

## Capability

`remediation-plan.html` begins with one JSON list of all planned pull requests. A person or an agent writes a status, an address
and a note there, saves the file and loads the page. Each box then shows its link, its state and the note.

The owner, 2026-12-30: the pull requests "that need a link and a status" over time should be "a JSON object in the beginning
of the HTML", "all in one place and easy for the remediation agent to update without digging through HTML". And: "when the PR is planned,
it would not have a link URL but a placeholder".

## Scope

| In | Not in |
|---|---|
| The list, its reader, and the script that shows it | The Agent writing the list, and all text under `agent/assets` |
| `audit report` keeps what was written | Reading the states from GitHub or another host |
| The standard, the guide, the reference | A change of the plan record, its schema or the record of the work |

## Decisions

### D-1 — The list

It stands right after the title, before the icon and the styles, as `<script type="application/json" id="pull-requests">`.

| Key | Contents | May be changed |
|---|---|---|
| `about` | What may be changed, and which statuses exist | No |
| `schema` | `zazzles.remediation.pull-requests/v1` | No |
| `plan_sha256` | The SHA-256 of `remediation-plan.json` | No |
| `pull_requests[]` `id`, `directory`, `name`, `title` | The box on the page (`#p1-3` opens it), the directory, "Pull request 3 of 6", what it changes | No |
| `pull_requests[]` `status`, `url`, `note` | At first `planned`, `not created yet` and empty | **Yes** |

The statuses are those of 09a: `planned`, `open`, `ready`, `merged`, `closed`, `not_made`. The page shows the same words for them.

### D-2 — One script, allowed by its hash

The policy of the page names the SHA-256 of one fixed script, so no other script runs. The list is data: a change in it does not
change the hash. The script loads, stores and sends nothing. Its words stand in a `template` of the page, not in the script.

It fills each box, and replaces "no pull request exists yet" by a count such as "2 of 28 merged, 2 open".

The rest of the page keeps the counts and sentences of the plan. So when an entry is `closed` or `not_made`, one sentence at the top
says that fewer packages can be fixed than the page says below. The page of 09a says it at each place, because Audit draws it again.

*Rejected:* a page without a script that a command draws again after each change. That is 09a, and it needs Audit on the machine.

### D-3 — One mistake, and no value is used

The script checks all that a box shows first; the rest is [left to `audit report`](04b-plan-and-work-files.md#d-3--one-set-of-rules). With a mistake every box shows the plan, and one message at the top names each wrong entry. So
nothing is shown as merged by mistake. An address must be plain HTTPS without a user, query or fragment, and stand there once. Every
value is written as text or as a checked address, never as markup.

A text with `</script>` MUST be written `\u003c/script>`. Otherwise the browser ends the list there. The page then says that the list
is broken, and the policy still lets no other script run. After an unescaped start of an HTML comment with `<script` behind it, the browser shows an empty page.
`audit report` can read such a list and writes it correctly.

### D-4 — `audit report` keeps the list

| What stands in the folder | What `audit report` does |
|---|---|
| `remediation-work.json` | As in 09a. That record alone decides, and fills the list too |
| A page whose list has a change, for the saved plan | Leaves the plan. Draws the page again with the changes |
| A page whose list has a change, for another plan, or a list that cannot be read | Leaves plan and page, prints one line that begins with `list:`, exits 3 |
| Any other page | As before this slice |

The changes would be lost when the page of another plan replaced them. So it stays, as in [09a, D-5](09a-page-after-the-work.md#d-5--audit-report-finds-the-record).
`run --replace`, `ingest --replace` and `enrich` make a new plan and do not look at the list.

### D-5 — Without a script, and in print

The page shows the whole plan, and says that the states stand in the list and need a script. Print shows what the screen shows.

## The five questions

1. **Pattern:** a saved page with a few values that change after it was drawn.
2. **Rule:** all such values stand in one list, and one script shows them. Cases: one phase, two phases with two directories, two options.
3. **Every language:** yes. `internal/planpage` and `internal/remediationplan` own it. Nothing asks for a language or package manager, so
   there is no language-specific conditional.
4. **Simplest version:** only the list without a check. Then a typing mistake could show a wrong state.
5. **How it fails:** with one message at the top of the page, or one line and exit 3 from `audit report`.

## Acceptance

| # | What holds | Test |
|---:|---|---|
| 1 | On every fixture the list is valid JSON and has exactly the planned pull requests, in the order of the page. Each ID has its box. A page is the same twice | `TestListHasEveryPullRequest` |
| 2 | The policy allows the script of the page and no other. A change of the list does not change it | `TestListScriptIsFixed`, and `inert` for every page |
| 3 | Hostile text in titles, notes and addresses stays text | `TestListHostileText`, `TestListScript` |
| 4 | Each status, a bad address, broken JSON, unknown, missing and doubled entries | `TestListScript`, which runs the script in Node |
| 5 | A page drawn again keeps the values, for the same plan only | `TestListIsKept`, `TestReportKeepsTheList` |

Looked at in a browser on 2026-12-30: all planned, every status, broken JSON, a bad address, an unescaped `</script>`, 375 px wide,
print, and scripts blocked.

## Open

- **Answered by the owner on 2026-12-30:** the list does not replace `remediation-work.json`. The Agent writes that file and never
  the list. The list is a copy of it in the same format since [04b-1](04b-plan-and-work-files.md), which replaces the keys in D-1 above and the
  second row of D-4 for a list with a mistake.
