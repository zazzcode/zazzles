# 04 — Attempt limit and owner review log

Parent: [Remediation strategies](README.md). Branch `remediate-review-log`, stacked on
[02](02-strategy-cards.md) (`remediate-strategy-cards`). Asked for by the owner, 2026-12-15. It is implemented before the
[design test](02-strategy-cards.md#5-the-design-test).

## 1. Capability

An agent that works unattended never circles on one item. It leaves protected code alone, stops after three failed
attempts, and writes what it found to one log. The owner reads one report after the run and answers the open questions.
The next run starts from those answers.

### Problem

- The scanner can confirm code that is safe. A rescan then reports it again after every attempt, and an agent that takes
  the scanner as the judge keeps changing working code.
- A correct repair can also stay reported, because the scanner does not recognize its form.
- Today the reasons live in commit messages, test names and chat reports. An owner who reads only the branch can miss
  them. In the second pilot run one open question was in the report and not on the branch.

## 2. Required reading

- `agent/assets/remediate/references/sources.md` (dispositions, proof), `recovery.md`, `records.md`, `control.md`;
  [02 §4.3](02-strategy-cards.md#43-reproduce-first).
- `agent/cli/cli.go`; `agent/internal/codescan/packet.go`; `scan/internal/analysis/entry_ids.go` (IDs are not stable
  across edits); `agent/install/layout.go` (`.zazzles/runs`); [installing](../../../../docs/agent/installing.md).
- Standards: [testing](../../../standards/testing.md), [Remediation skill authoring](../../../standards/remediation-skill-authoring.md).

## 3. Invariants

1. The log closes nothing. Every item keeps its scanner status and stays open until independent verification accepts it.
2. No scanner result, work ID, disposition or verification rule changes.
3. The log is private, like the packet. It holds no secret and no request content beyond the agent's own harmless inputs.
4. An absent, unreadable or damaged log never counts as zero attempts. Only `init` creates one.
5. The commands write only inside the log directory. They read the target and never change it.

## 4. Semantics

### 4.1 When to stop

| Situation | What the agent does |
| --- | --- |
| [02 §4.3](02-strategy-cards.md#43-reproduce-first) ends in `no_change` | Changes no application code. Records `no_change` with the proof. Uses no attempt |
| The repair passes its tests and a rescan still reports the item | Does not change the code again for that reason alone. Tries the card's "looks fixed" inputs once. If none works, records `repaired` with `still_reported`. If one works, the attempt has failed |
| An attempt fails | Starts another with a different approach. After the third, reverts this item's own changes, using the copies taken at `start` to see them, except parts already proven, and records `attempts_used`. Changes for other items stay. Nothing is restored from Git |
| The intended behavior is not in the project | Keeps what is proven and records `needs_owner` with the question |
| No card fits, or the card's rule did not work here | Adds a `strategy_gap` note and continues with the general rules |

**An attempt** starts before the first edit of application code for an item and ends when the item's required proof passes
or the approach is given up. Test runs inside it are not attempts. A change that breaks ordinary behavior is a failed
attempt. Writing a test alone is not an attempt. The limit is three failed attempts for an item over all runs and agents.

One change that repairs several items is started and finished once for all of them, and counts for each. This holds at
a shared place too: one failed attempt counts for every item it names. After such a failure the lead decides again,
for the group and for each item, before a second attempt.

### 4.2 Commands

`DIR` is the log directory. The lead creates it once per application and gives every agent the same absolute path, also
when agents use other worktrees or clones. The default is `.zazzles/runs/review` in the lead's checkout, which the
installer keeps out of Git and never removes.

Copies taken at `start` are stored under their content digest with the extension `.review-copy`, which no scanner reads;
the original path is only in the log line. `.env`, key and certificate files are refused. The first line holds a log ID
and the log's directory; a copy used from another directory is an error.

| Command | Effect |
| --- | --- |
| `remediate review init DIR REQUEST.json` | Creates an empty log whose first line holds the request's `reason` and the time (4.8). Refuses an existing one |
| `remediate review check DIR REQUEST.json` | Tells what to do with an item now (4.4). Required before work on it |
| `remediate review start DIR REQUEST.json` | Reserves an attempt and returns `{"attempt": 2, "limit": 3}`. Copies the application files the request names into `DIR`. Refused when the limit is used, when another attempt on the item is open, or when a possible match is not settled |
| `remediate review finish DIR REQUEST.json` | Ends the attempt as `passed` or `failed` and returns `{"failed": 3, "limit": 3, "stop": true}` |
| `remediate review record DIR REQUEST.json` | Records an outcome, a note or a verifier's result (4.3) |
| `remediate review answer DIR REQUEST.json` | Records the owner's answer (4.5) |
| `remediate review report DIR REQUEST.json` | Writes `DIR/REPORT.md` for the selected items (4.6) |
| `remediate review schema` | Prints the JSON schema of requests and log lines, which is embedded in the tool |

When a verifier disagrees with `repaired`, the attempt that passed counts as failed. When a verifier disagrees with
`no_change`, one failed attempt is recorded, so a disputed safety claim cannot be repeated without limit.

An attempt without a `finish` stays open and blocks a second agent. The lead ends an abandoned one with `finish` and
`failed`, so a crash uses an attempt and can never add one.

Go counts what it is told. An agent that edits without `start` is not stopped by the tool. The guides require the call,
and the verifier compares the branch's changed files with the log.

### 4.3 Store

`DIR/log.jsonl` is append-only. Each line has a sequence number and the SHA-256 of the line before it. `DIR/head` holds
the last number and digest. A lock serializes writers. A line that does not parse, a broken chain or a different head is an
error for every command. This finds damage and careless edits. It is not protection against a person who rewrites both
files.

| Field | Holds |
| --- | --- |
| `item` | The log's own ID for the item, given at its first entry |
| `finding_id`, `work_id`, `build`, `status` | From the packet at the time of the entry |
| `kind`, `entry`, `operation` | Finding kind; the entry's kind, method, path and source file; the operation's file, name and text |
| `strategy`, `model_answers` | From the packet |
| `event` | `log_started` (first line only), `matched` (a decision on a possible match), `attempt_started`, `attempt_finished`, `outcome`, `note`, `verified`, `answer`, `reported` (a report was written) |
| `outcome` | `repaired`, `no_change`, `needs_owner`, `attempts_used`; with `still_reported` true or false for `repaired` |
| `attempt` | What changed, the approach, the test that failed or passed. One line each |
| `evidence` | Protective lines with file and text, names of the tests that pin them, the inputs tried |
| `reachable` | What an attacker can still do now, or "nothing found" |
| `question`, `options` | For the owner. At most three options and the agent's recommendation |
| `callers` | For `repaired` and `no_change`: each caller the engineer lists, the answer to the reach question (`no`, `yes` or `open`) and its evidence |
| `by` | `engineer`, `verifier` or `owner`, with the branch and commit |

`record` refuses `repaired` and `no_change` when the list of callers is empty, or when one answer is `open`, `yes` or
has no evidence, and names `needs_owner` as the outcome to use. The tool checks what it is told: the guides and the
verifier still compare the answers with the code. After the third failed attempt, `record` accepts neither `repaired`
nor `no_change` until the owner has answered.

Requests name a packet file and one or more `work_id`s; `start` and `finish` apply to each named item. The command copies
the items' fields from the packet, so an agent does not retype them.

### 4.4 Recognizing an item

Finding IDs, work IDs and use IDs include a digest of the source file. One added comment changes all of them, so they cannot
identify an item after a repair. `check` therefore answers one of three things and never guesses:

| Match | When | What follows |
| --- | --- | --- |
| `same` | The finding ID is in the log | The state below |
| `possible` | No equal finding ID, but the log has items of the same kind on the same entry (kind, method and path) or with the operation in the same file | Returns them with their attempts and outcomes. The agent compares the code and repeats the call with `continues: <item>`, or `different: true` and a reason. `start` is refused until then |
| `new` | Neither | Zero attempts |

A renamed route in a moved file is `new`. An earlier item is certainly another one only when its first log entry came
from the same scan (equal findings digest) under a different finding ID; `check` then lists it as excluded and says so.
An item that reached this scan through `continues` stays `possible`. The decision never depends on what a packet lists.
A wrong `continues` is undone with `corrects`, `different` and a reason: the finding becomes its own item and keeps the
failed attempts. The report lists every `continues`, `different` and correction, so a wrong one is visible.

For a `same` or continued item, `check` returns the failed attempts, the last outcome, the owner's answer, and one `next`:

| `next` | When |
| --- | --- |
| `work` | No outcome yet and attempts left; or the owner's answer asks for a change |
| `skip` | The outcome is `attempts_used` or `needs_owner` without an answer; or `no_change` or `repaired` and nothing below applies; or the owner said to leave it |
| `recheck` | The outcome is `no_change` or `repaired`, or the owner said to leave it, and one of these is true: a protective line's text or the operation's text is no longer in its file; a test that pins it fails; the item's status rose to `confirmed_vulnerability` or `confirmed_data_exposure`, or changed between the two, since the outcome was recorded; the verifier disagreed with the latest outcome |

- `recheck` means: run the pinning tests and 02 §4.3 again. If the result is the same, record it again with the current
  lines. Application code changes only after a new `start`.
- The project's test suite runs the pinning tests anyway. A change elsewhere that breaks a protection therefore shows as a
  failed test, also when the protective line itself is unchanged.
- Comparing text instead of whole files keeps a neighbor's repair from reopening every item in the file.
- A new scanner build or a new judgment with the same or a lower status does not reopen an item.
- A `strategy_gap` note never changes `next`.
- A later attempt, a verifier's rejection or a failing pinning test supersedes the outcome and its verification. A
  `check` with `failing_tests` and `by` logs a failing pinning test as `test_failed`.

### 4.5 The owner's answer

`answer` stores the owner's exact words, who entered them, and one decision: `change`, `leave` or `more_attempts`.

- `change` and `more_attempts` give the item three new attempts. Without that an answer could not be carried out. They
  are accepted only while the item waits for the owner: the limit is used, the outcome is `needs_owner` or
  `attempts_used`, or earlier attempts are unknown after a lost log.
- The lost-log question alone can be answered once for the whole log (`scope: "log"`, `more_attempts` or `leave`). It
  covers items checked later. Another question needs an answer per item, or one sentence that names several items.
- `leave` keeps the item reported by the scanner, skipped by agents and listed in every report with its current status.
- An agent may enter only words the owner gave for this item. It never answers for the owner. Every report shows, in the
  item's block, every answer with its words, who entered it and when, and the failed attempts over all answers.

### 4.6 What the owner reads

`DIR/REPORT.md`, written at the end of every unattended run, also when nothing is waiting. The request names the packets
of the selected items. It is written for an application owner who has never used Zazzles: plain words, the scanner's
finding title and the status in words, with the internal names on one reference line.

It begins with four lines: what needs the owner, what is still open, what is done, and how to answer (reply to the person
or agent who runs the repairs). Then the log's ID and directory, and when and why it began.

1. **Totals**: one row per log item, and per selected scan result without one. When two packets match an item, every
   fact of its row comes from the later packet in the request. Rows: waiting for your answer (a question, gave up after
   three attempts, earlier attempts unknown), rejected by the verifier and to be done again, repaired, unchanged, left by
   your decision, no result yet. Beside repaired and unchanged: how many an independent verifier accepted.
2. **Questions for you**, each with what happens now, the options and the recommendation. The lost-log question once.
3. **Gave up after three attempts, waiting for your answer**: what was tried and where it stopped.
4. **Rejected by the verifier, to be done again**, with the verifier's reason, branch and commit.
5. **Safe according to the verifier**, and 6. **safe according to the agent, not yet verified**: why, and the test that
   shows it. Only an outcome that still stands. Repaired but still reported, `no_change` after attempts that changed
   code, and a verifier who cannot be told apart from the engineer are marked.
7. **Left by your decision**.
8. **No result yet**: not started, an open attempt, an undecided possible match, reopened by an answer or superseded.
9. **Answers since the last report, and decisions about earlier items.**
10. **Earlier items not in this report**: every log item that no selected packet is recorded as, with its last result,
    failed attempts and status. Items without an accepted verification come first.
11. **Guidance that did not help**, for the Zazzles maintainers.

Untrusted text stays inside code spans; control and direction characters are written as escapes. Open weaknesses come
first in each section. Reports hold no severity score, because the scanner gives none.

The draft pull request repeats sections 2 and 3 for its own items, without private content. Sending section 11 anywhere
is the owner's choice.

### 4.7 Installation into a new application

The command and its schema are inside the installed `remediate` tool, so every application gets them with the installer and
needs no Zazzles checkout. The guides that require it are in both installed copies: a short section in `sources.md`, one
new card `references/review-log.md` with the requests and an example, and rows in `SKILL.md` and `control.md`. The
installer creates `.zazzles/runs` and never creates, changes or removes a log.

### 4.8 Where the log lives and when it began

The lead decides the place of `DIR` once per application. It is private and durable, and on a new machine the lead
restores it before any agent starts. A fresh clone does not have it, because `.zazzles/runs` is kept out of Git.

`init` takes a request with a `reason`:

- `first_log`: no log has existed for this application.
- `previous_log_lost`: a log existed and is not there. Every item then starts as "attempts before this log are unknown",
  and the report says so at the top.

The reason and the time are the first log line, and every report shows when and why the log began, so a wrong choice is
seen. When a log existed and is not there, the lead stops the Code Scan work, asks in the pull request's
[overview](../../agent/pull-request-overview.md) and never chooses `first_log`.

### 4.9 The log is the source of the report

The packets only add to the report; nothing the log knows disappears because a packet does not match it.

- Every log item is a row with the category its log state gives. A selected result without a log item is "not
  started"; one with an undecided `possible` match has its own row and is not counted as a new weakness. A log item
  that no selected result matches keeps its section with the note "not matched to a result of this scan", and section
  10 says what that can mean. Totals add up to log items plus selected results without one. The lead settles every
  `possible` before `report`.
- `check` returns `outcome_seq` of the outcome that stands and the files the item's attempts named. A verification
  names that `outcome_seq` and is refused when the outcome no longer stands or is already accepted. It may list
  `unlisted_files`, changed files that no attempt names.
- Every rejection stays in the item's block. A claim recorded after a rejection without a new attempt, or `no_change`
  again, is "rejected, claimed again, not yet verified" until a verifier accepts it, never under done.
- The place check compares resolved paths. A log used from another place is refused with its own message, not as
  damage. `review move` records old and new place, who and why; the report shows it. A copy beside the original stays
  refused and visible by its log ID. `move` is refused while the recorded place still holds a log with the same ID;
  it is accepted when that place is gone or holds another log. Two copies whose recorded place is gone cannot see each
  other; the report's log ID and move lines show both.
- U+200C and U+200D are allowed in prose; direction overrides and controls stay refused, and the error names the
  character and the field.
- Two findings of one scan at the same operation (file and lines) stay `possible`. Every decision the tool makes by
  the first-entry rule is logged and listed.
- Log-wide answers are kept per scan (the request names its packet). `leave` covers that scan's results;
  `more_attempts` covers its own scan and later findings, never a scan the owner said to leave. A new answer for the
  same scan replaces the old one. The report names each answer's scan. When the old log turns up, both are kept, the owner is
  asked in the pull request, and the older log continues with a note once the owner agreed; lines are never merged.
- Bytes without a line end after the last complete line are removed and logged at once, also after a head one line
  behind: the complete line counts, and the removed bytes were never counted or reported.
- `.env.example`, `.env.sample`, `.env.template` and source files such as `id_rsa_helper.js` may be copied: names and
  extensions are matched whole.

## 5. Scope

**Allowed directories:** `agent/cli/`, `agent/internal/review/` (new), `agent/internal/codescan/` (reading one packet only),
`agent/assets/`, `agent/install/`, `docs/agent/`. One draft pull request.

**Non-goals.** Suppressing findings in the scanner, sending anything over the network, a user interface, signed logs,
automatic matching of moved code.

## 6. Decisions

- **D-1. Three failed attempts for an item, over all runs.** Owner decision. A limit per session would start again every
  night.
- **D-2. Go counts, starting before the edit.** *Why:* agents are replaced during a night, and one that stops halfway
  reports nothing.
- **D-3. A safe item is settled by proof, not by trying three times.** The limit stops a failing repair. It must not
  become three rewrites of protected code.
- **D-4. A rescan is evidence, not the judge of a repair.** Independent behavior proof decides.
- **D-5. The agent confirms a possible match.** *Rejected:* matching by route and function name in Go. Two operations in
  one function, or a moved one, would share or lose a count. `scan-locate` cannot help: it stops when the scanner build
  changes.
- **D-6. One directory given by the lead.** *Rejected:* the log of each checkout. A new clone would start from zero.
- **D-7. A missing log never resets the count quietly** (lead, 2026-12-15). `init` names its reason, and the report shows
  it.
- **D-8. `repaired` needs the reach answer** (lead, 2026-12-15). In nine of nine incomplete repairs of the pilot the
  engineer's own report already named the gap.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | The third failed attempt returns `stop: true`, and a fourth `start` is refused. With many concurrent `start` calls on one item exactly one succeeds. An unfinished attempt blocks, and ending it uses one | `TestReviewAttemptLimit` |
| AC-2 | With packets from real offline scans: after an edit to the operation's file, after a new build label, and with two operations in one function, `check` returns `same` or `possible` with the earlier attempts, never `new`, and `start` is refused until the agent decides | `TestReviewFindsItemAfterEdit`, JavaScript, Python and PHP |
| AC-3 | A verifier's disagreement turns the passed attempt into a failed one, and with `no_change` records one failed attempt. Every row of the `next` table, including a neighbor's edit that leaves `skip`, a removed protective line, a risen status, and a `strategy_gap` note that changes nothing | `TestReviewCheck` |
| AC-4 | An absent directory, a missing file, an empty file, a cut line, a removed last line and a changed line are each an error in every command except `init` and `schema` | `TestReviewLogDamaged` |
| AC-5 | `change` and `more_attempts` allow three more attempts, `leave` allows none, and each answer appears in the next report | `TestReviewAnswer` |
| AC-6 | Report totals add up to the selected items. Unverified claims are never under the verifier's heading. A log item that no selected packet matches is listed in section 7. The report is written when nothing is waiting | `TestReviewReport`, golden file |
| AC-7 | No command writes outside `DIR`. Existing command outputs are unchanged. Every accepted request and log line validates against the printed schema, and the published copy in `docs/agent/schema/` equals it | `TestReviewWritesOnlyItsDirectory`, `TestReviewSchema`, existing goldens |
| AC-8 | Both installed copies say when to stop, that protected code is not changed, to call `check` and `start` before and `report` at the end, and that only the owner answers. Removing one of these fails a test | `TestInstallReviewGuidance` |
| AC-9 | **Fresh install** into an empty JavaScript, Python and PHP application: the file list of 02 AC-7 gains only `review-log.md` in both copies, and the installed tool runs `init`, `check`, `start`, `finish`, `record`, `report` and `schema` there, without a Zazzles checkout | `TestInstallFileList`, `TestInstalledReview` |
| AC-10 | **Refresh, verify, rollback, remove** of an older installation: edited standards and an existing log are byte-identical after each. Verify passes with a log present. After rollback the older tool has no `review` command and the log is kept | `TestReviewLogSurvivesInstaller` |
| AC-16 | A verifier's rejection has its own row and section; a later attempt or failing pinning test supersedes an accepted outcome | `TestReviewSupersede`, `TestReviewReport` |
| AC-17 | With the log inside the checkout, a real offline scan finds the same findings before and after `start` (JavaScript, Python, PHP) | `TestReviewCopiesNotScanned` |
| AC-18 | The first-entry rule decides `new` and says so; an item joined by `continues` stays possible; a wrong `continues` is corrected visibly | `TestReviewMatchRule` |
| AC-19 | Answers only while the item waits; every answer and the total of failed attempts in every report; the lost-log question answered once | `TestReviewAnswersShown`, `TestReviewLostLogScope` |
| AC-20 | One row per log item, every fact from the newest packet | `TestReviewReportNewestPacket` |
| AC-21 | Both installed copies tell the verifier to record a verification and compare the changed files with the log | `TestInstallReviewGuidance` |
| AC-22 | An unfinished last line is removed and named; a failed write is cut back; the size limit refuses before writing; hidden characters are escaped; a same-name verifier is refused | `TestReviewUnfinishedWrite`, `TestFailedWriteIsCutBack`, `TestLogSizeLimit`, `TestReviewHiddenCharacters`, `TestReviewVerifierIdentity` |
| AC-23 | Questions, give-ups and rejections that no selected packet matches stay in the opening lines, totals and sections; an undecided possible match has its own row | `TestReviewLogIsTheSource` |
| AC-24 | A verification names the standing `outcome_seq`; a superseded or accepted outcome is refused; unlisted files are shown | `TestReviewVerifyTheStandingOutcome`, `TestReviewSupersede` |
| AC-25 | Every rejection is shown; a claim made again stays out of done until accepted | `TestReviewClaimedAgain` |
| AC-26 | The same directory under another path is accepted; a moved log or a copy gets its own message; `move` is logged and reported | `TestReviewMove` |
| AC-27 | Joiners allowed in the owner's words; overrides refused with field and character | `TestReviewJoiners` |
| AC-28 | One row for a continued item with different finding IDs in two packets | `TestReviewOneRowForAContinuedItem` |
| AC-29 | Same operation stays possible; automatic decisions are logged; a log-wide leave covers one scan and can be replaced; unfinished bytes are removed, logged and reported, also after a double crash; credential names are matched whole; the guide is at most 120 lines | `TestReviewMatchRule`, `TestReviewAutoDecisionLogged`, `TestReviewLostLogScope`, `TestReviewUnfinishedWrite`, `TestReviewCredentialNames`, `TestInstallReviewGuidance` |
| AC-30 | A copy beside the original cannot be moved into a second log, back and forth; log-wide answers per scan in both orders; a stale verification leaves the log usable; opening lines without zero counts | `TestReviewMove`, `TestReviewLogAnswersPerScan`, `TestReviewStaleVerification`, `TestReviewLogIsTheSource`, golden file |
| AC-11 | In the design test, no item has more than three attempts, every code change has a logged attempt, and no safe item is changed | [02 §5.3](02-strategy-cards.md#53-pass-rule-fixed-now) |
| AC-12 | `init` refuses a request without a `reason`. The report states when and why the log began. With `previous_log_lost` the report says at the top that earlier attempts are unknown, and each item says so | `TestReviewLogStart` |
| AC-13 | A `start` that names several items reserves one attempt for all of them. Its failure counts for each named item, and `finish` must name the same items | `TestReviewSharedAttempt` |
| AC-14 | `record` refuses `repaired` and `no_change` with an open, "yes", unexplained or missing reach answer, and names `needs_owner` | `TestReviewReachAnswers` |
| AC-15 | After the third failed attempt, `repaired` and `no_change` are refused until the owner's answer | `TestReviewAttemptLimit` |

## 8. Execution

1. `TestReviewFindsItemAfterEdit` and `TestReviewAttemptLimit` fail first. Store, `init`, `check`, `start`, `finish`.
2. `record`, `answer`, `report`, `schema`.
3. Guides and installer tests. Then the design test.

No paid call.

## 9. Open questions

None.

## 10. Change log

- 2026-12-15 · Drafted from the owner's request.
- 2026-12-15 · Reviewed and corrected. Matching by finding ID would have reset the limit after every edit: in a probe, one
  added comment changed all eight IDs of a file. Attempts are now reserved before the edit. The log is one directory for
  all checkouts, and an absent one is an error. An owner's answer gives new attempts. A strategy note no longer blocks its
  item. Verified and unverified safety claims are separate. Totals have a source. Install criteria were added.
- 2026-12-15 · Independent check. A disputed `no_change` could be recorded again on every run without using an attempt;
  the dispute now uses one. `recheck` looks at the latest outcome only, so it ends. The report lists log items absent
  from the selected packets, which could hide a weakness the scanner no longer reports. Requests may name several items,
  as one change for several items needs. `start` names the copies that the restore rule relies on, and the restore
  reverts only the item's own changes.
- 2026-12-15 · Lead decisions before implementation: `init` takes a reason and a lost log is visible (4.8, D-7); the
  place of the log is decided once and restored first on a new machine; one failed attempt counts for every item it names
  and the lead decides again before the second; `repaired` and `no_change` need each listed caller's reach answer (D-8);
  after the third failure only the owner's answer reopens an item. AC-12 to AC-15 added.
- 2026-12-15 · Implemented. Readings where the text left a choice, each keeping invariants 1 to 5 and never giving more
  attempts:
  - Lines carry three more events (4.3): `log_started`, `matched` for a `continues` or `different` decision, and
    `reported`, which marks "since the last report". The outcome, its evidence, callers and question are one `outcome`
    member. Every request has the schema ID `zazzles.agent.review/v1`; item requests add `application`, the directory
    the packet's paths are relative to. `start` and `finish` return one row per named item.
  - An item that already holds another finding of the same scan, listed in the same saved packet, is not a possible
    match: two records of one scan are two items. Without that proof it stays possible. An item without an operation
    file is possible for every item of its kind.
  - With `previous_log_lost`, no item has attempts left until the owner answers `change` or `more_attempts`, and
    `repaired` and `no_change` are refused until then. The report asks the owner per item. An answer may name an item
    the log does not hold yet.
  - A head one complete line behind its log is a write that ended before its head: the line counts and the next write
    repairs the head. A cut line, a removed line, a head further behind or ahead is an error. A failed write is cut back.
  - The operation's text is read only while its file has the digest the scanner recorded; otherwise it is unknown and
    not compared. A protective line in a file that cannot be read means `recheck`. Go cannot run tests: `check` takes
    `failing_tests` from the agent.
  - `repaired` needs the item's latest attempt to have passed; `attempts_used` needs three failed attempts. A
    verification applies to the latest `repaired` or `no_change`. `check` returns no `next` for a possible match and
    `skip` while an attempt is open.
  - The log needs a Unix file lock; other systems refuse. The report shows untrusted text only inside code spans and
    lists items, not tables. "Not started" is reported as "no result yet", which includes work in progress.
- 2026-12-15 · Independent review, seven blocking findings, decided by the lead. The latest state decides: a rejection has
  its own row and section, and a later attempt, rejection or failing pinning test supersedes an outcome and its
  verification (`test_failed` is logged). Copies are named by content digest with a neutral extension, proven with real
  scans. The first-entry rule replaces the packet-list rule; `corrects` undoes a wrong `continues` and keeps the failed
  attempts. Answers only while the item waits; every answer and the total of failed attempts are in every report; one
  answer may settle the lost-log question. Verifiers record a verification and compare changed files with the log. One
  report row per log item, facts from the newest packet. The report is in plain words for an owner new to Zazzles. Also:
  an unfinished last line after the line the head names is removed and named, because no command reported it, so no
  counted attempt is given back; the size limit is checked before writing; a failed write is cut back and tested; `.env`,
  key and certificate files are refused; the first line names the log ID and directory; a verifier with the engineer's
  name is refused, and one without both names is marked; hidden characters including U+061C are refused in requests
  and escaped from packets.
- 2026-12-15 · Second independent review, six blocking findings, decided by the lead (4.9): the log is the source of
  the report; verifications name the standing outcome; rejections stay visible and claims made again are not done;
  places are compared resolved and moves are logged; joiners are allowed; the one-row test uses a continued item. Also
  the same-operation rule, logged automatic decisions, the narrower log-wide leave, the logged removal of unfinished
  bytes including the double crash, whole-name credential matching, verifier file lists and a guide of at most 120
  lines.
- 2026-12-15 · Third review, two blocking findings, decided by the lead: `move` is refused while the recorded place
  holds the same log, and log-wide answers are kept per scan. The opening lines leave out zero counts, and the guide adds
  an `init` and `start` example, the lead's role in `init`, the engineer's packet for the verifier and the comparison
  with the branch's base.
- 2026-12-15 · Final check of the review fixes. An agent's unverified `repaired` or `no_change` counts under "Still open"
  in the opening lines; "Done" holds only what a verifier accepted or the owner decided to leave
  (`TestReviewOpeningUnverified`). `move` beside an unreadable original and a `start` on a scan the owner left have tests.
  Accepted limit, stated in the guide: two moved copies, or an original that returns after a move, count apart.
