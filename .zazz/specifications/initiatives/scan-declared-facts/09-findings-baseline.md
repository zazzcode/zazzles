# Declared facts 09 — The findings baseline, the census and the sample fixtures

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-09-findings-baseline`
**Initiative:** [Declared facts](index.md), deliverable 09 of the
[implementation plan](implementation-plan.md#phase-4--the-first-libraries-in-three-language-groups)
**Deliverable:** the measurement of the initiative: the frozen protocol, the baseline of eight samples without a
model and with one, the gap census script, the checkpoint procedure, and the test `TestDeclaredFactSamples` with its
first cases
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** a stacked review lane in one worktree; this deliverable is one branch and one pull request
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable). Not reviewed and not approved
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "09" · **Tracking:** the run log only
**Implementation:** one Opus implementer, and one separate Opus evaluator for the part that reads a key. Review by Opus
([the plan's table](implementation-plan.md#specifications-to-write))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [Judged scans](#d-3--offline-and-judged) ·
[Checkpoint](#d-10--the-checkpoint-procedure) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function, test, flag and saved member named here was looked up in
this checkout at `fb85dfe7b`. A name that does not exist yet is marked **new**. Two things were run for this
contract: one scan without a model of the fixture `scan/internal/langpy/testdata/command-injection`, to confirm the
command of [D-3](#d-3--offline-and-judged), and a reading of the saved reports under `docs/samples/`, to confirm the
gap kinds, the status words and the member `blocking_evidence`. No sample was scanned. **No census number in this
contract is a result:** the numbers of the plan and of the independent verifier are quoted only where a size is
estimated, and the script is specified by what it does.

## 0. Capability

### Why we need this

The owner's goal, in the owner's words of 2026-12-28: "the goal of this work is to improve our scan findings
metrics", "we should see improved TP and reduced FP for some of our JS/TS, PHP and Python sample apps", and "we have
to demonstrate this new feature improves finding quality".

Nobody can show a change without a count from before. A count that is defined after the rows are built can be made
to fit them. So this deliverable fixes what is counted, on which samples, at which revision, and what "improved"
means, before any row exists. It is how the initiative proves its value, or shows that it has none for a language
group.

A small example of what the measurement must tell apart. A record of a sample has two gaps:

```text
unknown_call_result   call result is not modeled: Number
unknown_call_result   call result is not modeled: db.findUser
```

A row for `Number` cannot bring this record out of Review, because a function of the project is also not read. A
count of "records that name `Number`" would promise a gain that no row can give. The census counts this record once,
in the bucket `mixed`, and outside the upper bound of what rows can reach.

### The three gains that the owner expects, and the number for each

The index records [where the initiative is expected to improve findings](index.md#where-it-will-improve-findings).
Each claim gets one number at the baseline and at every checkpoint. All three are defined in
[D-5](#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed).

| The claim | The number | Needs |
| --- | --- | --- |
| Wrongly Protected weaknesses are found | Known weaknesses whose record is Protected, and the records with the class "a repair" | A key; the judged scan for the status |
| Missed records are created, the model is asked about them, and it confirms the real ones | New records; of those, the ones that were sent to the model; of those, Confirmed; of those, at a known weakness | The judged scan and a key |
| Safe records leave Review | Review records that the evaluator labelled safe at the baseline and that are Protected now | The judged scan and the labels |

### What changes

| Part | What it is |
| --- | --- |
| The protocol | The sample set, the metrics, the baseline revision, the list of judged scans and the pass rule, fixed here and held by one digest that a test pins |
| The baseline | One scan without a model and one judged scan of each of the eight samples at the base of this branch, with the counts in a tracked file |
| The census | A script that counts, for each unread callee that a gap names, the records in each status, whether the callee blocks the record, and the class of the callee |
| The complementary count | Protected records whose recorded flow names a function that this initiative will move into a row |
| The checkpoint | One command that every later deliverable runs, and the table that it adds to its pull request |
| The sample fixtures | `TestDeclaredFactSamples` (**new**) with the first cases cut from samples, each with a synthetic twin |

**No status changes.** This deliverable changes no product code. Its only diff under `scan/` is one test file and one
fixture tree ([what the owner gets](implementation-plan.md#what-the-owner-gets-and-when), row 09).

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions. They
  bind this change and its review.
- The plan: [findings metrics](implementation-plan.md#findings-metrics), all its parts, with the two meanings of
  "false positive"; [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures);
  [S11](implementation-plan.md#s11--existing-tests);
  [decisions 25, 27, 31, 34 and 35](implementation-plan.md#decisions-for-the-owner);
  [what the owner gets](implementation-plan.md#what-the-owner-gets-and-when);
  [what cannot be specified before a measurement](implementation-plan.md#what-cannot-be-specified-before-a-measurement).
  The plan is being ordered again around a small core. This contract cites its sections by name and depends on no
  order but one: 09 is first.
- [Answer keys](../../../evaluation/answer-keys.md): **only its table of applications and pins.** The builder opens
  no file that the table links ([D-8](#d-8--who-reads-a-key)).
- [The comparison of two builds](../../../../docs/contributing.md#verification), the paragraph on
  `TestCompareApplications`.

| Standard | What it governs here |
| --- | --- |
| [General detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes) | Fixtures are synthetic; a key is read last. [Decision 31](implementation-plan.md#decisions-for-the-owner) asks for the one exception |
| [Project preferences](../../../standards/project-preferences.md#evaluation), [keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate) | Who may read a key |
| [Agent execution](../../../standards/agent-execution.md#credentials-and-live-model-calls), [paid model calls](../../../standards/project-preferences.md#paid-model-calls) | Secrets, the one provider and model, retries, and what the owner approved |
| [Scan design](../../../standards/scan-design.md#experiments-and-measurement) | A measurement has a control, and a difference smaller than the control is no result |
| [Testing](../../../standards/testing.md#4-golden-files) | Expected files are written by a flag, never by hand; existing tests are protected |
| [Run artifacts](../../../standards/run-artifacts.md) | Reports and line files stay outside the repository; the tracked page names the place |
| [PR slices](../../../standards/pr-slices.md#count-each-draft-against-its-pinned-base), [PR process](../../../standards/pr-process.md#test-change-alert) | Fixtures are counted apart; the alert; review passes |
| [Reference policy of the samples](../../../../docs/samples/reference-policy.md) | A pinned checkout is unchanged, and labels stay out of scanned source |

Before writing code, look the file list of section 3 up in the [standards index](../../../standards/index.yaml)
again.

**Code to trace**

| Question | Where |
| --- | --- |
| A scan that saves a report, without a model and with one | `scan/cli/main.go`: `scan --analyze --json <path>`, and the flags `--judge` and `--judge-model` |
| One line for each record of an application, without a model, with the digest of its request | `applicationLines` and `TestCompareApplications` in `scan/cli/compare_applications_test.go` |
| Which trees the golden file reads | `architectureFixtures` in `scan/cli/architecture_baseline_test.go` |
| The gaps that name a callee | `scan/internal/langjs/flow_calls.go` (`unknown_transfer`, `unknown_call_result`), `scan/internal/langphp/calls.go` and `call_methods.go` (`php_call_unresolved`), `scan/internal/langpy/calls.go` (`python_call_unresolved`) |
| The gaps that block a finding | The member `blocking_evidence` of a finding in a saved report |
| The form of a script of the evaluation and of its test | `.zazz/evaluation/score-code-scan.py`, `.zazz/evaluation/test_score_code_scan.py`. CI runs `python3 -B -m unittest discover -p 'test_*.py'` in that folder |

## 2. Invariants

1. **The protocol is fixed before the first row.** The samples and their pins, the metrics of
   [D-4](#d-4--the-metrics-defined), the callee gaps and the record types of [D-6](#d-6--the-census), the identity of
   a record, the list of judged scans and the pass rule change only with the owner's decision, in a draft of its own
   with the [test change alert](../../../standards/pr-process.md#test-change-alert).
2. **The offline part is complete alone.** Every test of this contract, the census and the offline baseline pass with
   no model, no key and no network. A judged scan adds the statuses that a user sees. It replaces nothing.
3. **A judged scan uses one provider and one model, and only the listed scans are run.** `gemini` with
   `gemini-decision-1`. Another provider, another model or a scan that [D-3](#d-3--offline-and-judged) does not list
   needs the owner.
4. **A record is counted once.** No total of records is a sum over callees.
5. **The census claims no cause.** It says which records name a callee in a gap, and on which of them that gap is a
   listed blocker. It does not say that a row would change the status.
6. **A builder never opens a key.** The agent that writes the script, the fixtures or, later, a row reads no answer
   key, no guide of a sample, no label and no scored result. One evaluator does, and it reports counts.
7. **A case proves a number, and its twin proves the rule.** No case stands without a synthetic twin with other names
   and another shape.
8. **No product code, no existing test, fixture or expectation is edited**
   ([S11](implementation-plan.md#s11--existing-tests)).

## 3. Scope and review shape

**Review shape:** one pull request, the first of the stack of the [plan](implementation-plan.md#pull-requests).

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 09 | `scan-declared-facts-09-findings-baseline` | `scan-declared-facts-plan` | 11, and the fixtures | The plan is approved. [Decision 31](implementation-plan.md#decisions-for-the-owner) for the cases. The owner has confirmed the list of [D-3](#d-3--offline-and-judged) | The script gives the same bytes twice, and `TestDeclaredFactSamples` passes on the base | The baseline, the census and the first cases exist. No scan output changes |

| Path | | Reason |
| --- | --- | --- |
| `.zazz/evaluation/declared-facts-census.py` | New | The subcommands `count`, `compare` and `checkpoint` ([D-6](#d-6--the-census), [D-10](#d-10--the-checkpoint-procedure)) |
| `.zazz/evaluation/test_declared_facts_census.py` | New | Its tests, with hand-made reports written in the test. CI runs it |
| `.zazz/evaluation/declared-facts/credit-names.json` | New | The names of [D-7](#d-7--the-complementary-count), each with the row of the plan or the contract that it comes from |
| `.zazz/evaluation/declared-facts/callee-classes.json` | New | The class of each callee at the top of the census, with its evidence ([D-6](#d-6--the-census)) |
| `.zazz/evaluation/declared-facts/baseline.json` | New | The counts of the baseline. Counts and digests only, no source text |
| `.zazz/evaluation/declared-facts-results.md` | New | The tracked page: the protocol in short, the baseline, the census, each later checkpoint |
| `scan/cli/declared_fact_samples_test.go` | New | `TestDeclaredFactSamples`, `TestDeclaredFactSampleTwins`, `TestDeclaredFactSampleCases` |
| `scan/testdata/declared-fact-samples/` | New, fixtures | The cases and their twins ([D-9](#d-9--the-sample-fixtures)) |
| `.zazz/standards/general-detection.md` | Modified, only with decision 31 | One sentence for the exception, as [D-9](#d-9--the-sample-fixtures) gives it |
| `docs/contributing.md` | Modified | Two lines: the checkpoint command, beside the comparison of two builds |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else. The plan estimates 8 counted files. This contract counts 11, because
the two data files and the standard are named. The fixtures are counted apart.

**Out of scope**

- Any row, any origin function, any change of a reader, of the pipeline or of a saved field.
- Any change of `TestCompareApplications`, `score-code-scan.py` or an answer key.
- Arm T and arm M of [the trial](implementation-plan.md#the-trial).
- Choosing the rows of a later deliverable. This deliverable ranks the callees. The later contracts choose.
- A replay of saved model answers. Every judged scan here is a fresh one.

## 4. Decisions

### D-1 — What is frozen, and what holds it

The protocol is these things: the sample pins of [D-2](#d-2--the-sample-set); the status groups, the table of callee
gaps and the record types that a callee fact cannot move, of [D-6](#d-6--the-census); the identity of a record of
[D-4](#d-4--the-metrics-defined); the list of judged scans of [D-3](#d-3--offline-and-judged); and the pass rule of
[D-5](#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed).

The script holds all but the pass rule as data in one place and prints one SHA-256 over them, the **protocol
digest** (**new**). Every output file carries it. `compare` refuses two files with different digests. The test
`test_declared_facts_census.py` holds the digest as a literal. So a later deliverable that changes a pin, a gap kind
or the identity edits an existing test, and that needs the owner's decision and the test change alert, by the rule
that the repository has already ([S11](implementation-plan.md#s11--existing-tests)).

The pass rule is text in this contract and on the results page. It is not code, because two of its rules need a
person.

**Rejected:** a new rule in a standard. The pinned literal uses a rule that exists.

**What may grow without the owner:** entries of `callee-classes.json` for a callee that has none yet, and entries of
`credit-names.json` for a row that a later contract adds. A changed class of an existing entry is listed by `compare`
and needs the reviewer's reading of its evidence.

### D-2 — The sample set

The eight samples of [the plan](implementation-plan.md#the-samples), at the pins of
[answer keys](../../../evaluation/answer-keys.md). The licences were read under `docs/samples/` for this contract.

| Group | Sample | Pin | Role | Licence of the source | A case may be cut? |
| --- | --- | --- | --- | --- | --- |
| JavaScript and TypeScript | Juice Shop | `f189f52` | Development | MIT (`docs/samples/juice-shop/UPSTREAM-LICENSE.txt`) | Yes, with decision 31 |
| | vuln-nextjs | `aeae20a` | Development | MIT, the owner's own | Yes, with decision 31 |
| | oss-oopssec-store | `2d530ef` | **Held out** | MIT | No. It is held out |
| PHP | DVWA | `a1978a2` | Development | GPL, version 3 | No, by decision 31. [Open question 2](#10-open-questions) |
| | vuln-symfony | `086f81f` | Development | **CC BY-NC-SA 4.0** of Secureaks (`docs/samples/vuln-symfony/metadata.json`) | **Not until the owner answers** [open question 2](#10-open-questions) |
| Python | ThreatByte | `ede28f2` | Development | MIT (`docs/samples/ThreatByte/SOURCE-LICENSE.txt`) | Yes, with decision 31 |
| | vuln-django-play-plus | `70ea299` | Development | No licence file. It extends `vuln_django_play`, which has none | **Not until the owner answers** [open question 2](#10-open-questions) |
| | vulnapp-python | `700c477` | **Held out** | Apache 2.0 | No. It is held out |

- **A held-out sample** is scanned and counted. Its per-callee list is not tracked and is not given to an agent that
  writes rows: the tracked files hold its totals and its buckets only. So a row cannot be chosen to fit it. PHP has
  no held-out sample, and the results page says so.
- **The scanned folder.** The lead prepares one folder, `<SAMPLES>`, with one folder for each sample at its pin, in a
  clean state, and without the key files that live inside two of the checkouts ([D-8](#d-8--who-reads-a-key)). For
  vuln-django-play-plus the earlier runs scanned an export of the source (`SCANNED_SOURCE` in
  `.zazz/evaluation/write-sample-copies.py`): the lead uses the same export, and the page says what was scanned.
- **Not verified for this contract.** Checkouts of five samples were seen on this computer, and the one of
  vuln-django-play-plus is at another revision. Juice Shop, oss-oopssec-store and vulnapp-python were not found in
  the two folders that were looked at. Getting a missing checkout is a download, and the lead asks for it.
- A sample that cannot be prepared is listed as **not measured**. It is not replaced by another sample.

### D-3 — Offline and judged

| | Offline | Judged |
| --- | --- | --- |
| What runs | `scan --analyze --json <sample>` with no `--judge`; the census; `TestCompareApplications`; `TestDeclaredFactSamples` | `scan --analyze --json --judge gemini --judge-model gemini-decision-1 <sample>` |
| What it gives | Every fact of a record: protection, context, guards, gaps, declared facts, the digest of its request. The statuses that the scanner's own rules settle | The statuses that a user sees. The gaps that block a finding. True positives, misses and false positives against a key |
| Cost | None | One request for each record that can be judged |
| Repeatable | Yes: the same bytes twice | No: the model may answer the same request in another way. The control below measures that |
| In CI | The two test files of this deliverable | Never |

**What the offline status is not.** In a scan without a model most records are `needs_review` with the assessment
state `not_run`. The offline counts of Protected and Review say what the scanner's own rules settle. They are not
what a user sees ([real scans always use a decision model](../../../standards/project-preferences.md#paid-model-calls)).

**The owner's approval.** On 2026-12-28 the owner loosened the rule on paid scans for this initiative, "to determine
the possible benefit", and said: "the cost for paid scan with the decision model is very cheap if we are more
accurate and identify more vulnerabilities". The lead recorded it: judged scans of the sample set with
`gemini-decision-1` are approved for the baseline and for each checkpoint, and another provider or model still needs
approval. The owner confirms the list below once, at sign-off, before the first scan
([open question 3](#10-open-questions)). So the judged baseline is a required part of this deliverable, and
[decision 27](implementation-plan.md#decisions-for-the-owner) is answered by this list.

**The list of judged scans.** The expected requests are the counts of the last full runs at `676776b3d`, from
`provider_requests` in each `docs/samples/<sample>/metadata.json`. They are estimates, not limits: a scan judges
every record that needs it.

| When | Samples | Expected requests |
| --- | --- | ---: |
| **The baseline,** at the base of this branch | All eight: Juice Shop 96, vuln-nextjs 168, oss-oopssec-store 30, DVWA 380, vuln-symfony 84, ThreatByte 62, vuln-django-play-plus 115, vulnapp-python 45 | 980 |
| **The control,** a second scan at the same revision | One sample of each group: vuln-nextjs 168, vuln-symfony 84, ThreatByte 62 | 314 |
| **A checkpoint of a later deliverable** | Only the samples on which the offline table of that checkpoint has a moved record. A deliverable with an empty table runs none | At most 980 |
| **The last checkpoint** | All eight | About 980 |

So this deliverable sends about 1,294 requests. The page states the real number of each scan from its run manifest,
beside the expected one, and says why when the two differ by more than a tenth.

**The rules of a judged scan,** all from [agent execution](../../../standards/agent-execution.md#credentials-and-live-model-calls):

- Only `--judge gemini --judge-model gemini-decision-1`. `checkpoint --judged` builds exactly this command and
  accepts no other provider or model. Without `--judged` it passes no judge.
- The key reaches the scanner as the variable `GEMINI_API_KEY` of the child process only. It is never an argument,
  never printed and never in a tracked file or the run log.
- One scan for each line of the list. A scan that stops is reported to the lead, with the reason. It is not started
  again without the lead's word, and no retry and no stop condition is added to the scanner. No other provider is
  tried.
- No limit on requests is set, and no family is skipped: the scan is the one that a user runs.
- The report and the run manifest of each scan are saved outside the repository
  ([D-11](#d-11--where-the-results-live)).

**The control, and what counts as a change.** A status can differ between two judged scans although nothing changed.
So:

- The control states, for three samples, how many records have another status in the second scan of the same build.
  That number is the noise, and the page prints it beside every judged result.
- At a checkpoint, a changed status counts for the deliverable **only on a record whose request changed or that is
  new**. The line files of `TestCompareApplications` hold the digest of each request without a model. A changed
  status on a record with the same request digest is counted apart, as noise, and is in no number of the pass rule.
- A result on a sample that is not larger than the noise of its group is written as "no result".

**The saved judged reports** under `docs/samples/` are of the scanner at `676776b3d`. The census is also run on
them, free, as a **reference**, to compare with the plan's numbers. They are not the baseline.

### D-4 — The metrics, defined

A **record** is one item of `uses` of a report, with the status of the item of `findings` that has its `use_id`.

**The identity of a record** between two builds is these five values: the sample; the kind of the record; the file,
start line and start byte of its operation; the kind, method and path or name of its entry; and the sorted kinds and
texts of its sources. They are the fields that a line of `applicationLines` starts with. Two records with the same
identity are compared as a count: when two become one, one is lost.

**The status groups.** **Protected** is `protected_for_claim`. **Review** is `needs_review` and `needs_evidence`,
which the [guide](../../../../docs/scan/interpreting-results.md) both shows as Review. **Confirmed** is
`confirmed_vulnerability` and `confirmed_data_exposure`. Every other status word is counted under its own name. A
word that the script does not know is listed, and `count --strict` fails on it.

`count` writes, for each sample and for each record kind, which stands for the family:

| Metric | Definition |
| --- | --- |
| Records | The number of records |
| Statuses | Records by status word and by group |
| Protection | Records with at least one path whose `protection` is `unknown`; records with at least one path that is `raw`; and the paths by each protection word |
| Context | Paths by output context or operand, as the record names it |
| Guards and gaps | Records by guard kind, and records by gap kind. A record with two gaps of one kind counts once for that kind |
| Blockers | Records by the kind of each gap in `blocking_evidence` of the finding |
| Declared facts | Records with at least one entry of `declared_facts`, entries by row, and the misses by reason from `declared_fact_table`. Both are absent before the first writer, and the script then writes zero and says "absent" |
| The census | [D-6](#d-6--the-census) |
| Name-credit candidates | [D-7](#d-7--the-complementary-count) |
| Requests | For a judged report: the records that were sent to the model, from the assessment of the record |

Where a path of a family is saved, the builder finds by reading `scan/internal/analysis` at the base, writes the
places into one table of the script, and tests each. A family whose record has no path is counted in the first two
rows only, and the output lists such families.

`compare` adds what needs two builds: **lost records**, **new records** and **moved records**, by the identity.

### D-5 — The pass rule, the three gains, and how each is computed

The rule is [the plan's](implementation-plan.md#the-baseline-the-checkpoints-and-the-pass-rule). This contract does
not change it. It says how each part is counted, so that the last checkpoint needs no new choice.

| Rule of the plan | How it is counted | Who | Needs |
| --- | --- | --- | --- |
| 1. No record is lost on any sample | `compare`, the last checkpoint against the baseline, on the offline reports: zero lost records by the identity, on each of the eight samples | The builder | Offline |
| 2. No known weakness is Protected that was not Protected before | `score-code-scan.py` on the judged reports of both ends: the known rows whose nearest record is Protected, from `missed_rows` and their `recorded_at`. The set at the end holds no row that the set at the baseline lacks. The same on the offline reports | The evaluator | A key |
| 3. In each group at least one sample has fewer records with a gap that names an unread callee, or fewer records whose protection is `unknown` | For each sample, two numbers from the offline reports: `records_with_named_callee` of [D-6](#d-6--the-census), and the records with at least one path `unknown`. A group passes when one of its samples has one of the two strictly lower than at the baseline | The builder | Offline |
| 4. Every record that left Protected is listed with its reason, and the evaluator finds it right | The lines of every checkpoint table with the direction "away from Protected" ([D-10](#d-10--the-checkpoint-procedure)), each read against the source of the sample | The evaluator | The source |
| 5. On each judged sample the false positives are not more and the found weaknesses are not fewer, and one of the two is better on one sample | `score-code-scan.py` for each sample at both ends: `detected`, and the false positives in both meanings below. A difference inside the noise of the control is "not more" and "not fewer", and is not "better" | The evaluator | Judged |

**The two meanings of "false positive".** The plan names both, and [decision 35](implementation-plan.md#decisions-for-the-owner)
asks which one the goal uses. Both are reported, apart, at every judged checkpoint.

| Meaning | How it is counted here |
| --- | --- |
| **A wrong finding:** a Confirmed record at a safe place | `false_positives` of `score-code-scan.py`, by the rules of the [scanner comparison](../../../../docs/scan/scanner-comparison.md). A crediting row can hardly move it, because a record that goes from Review to Protected was not Confirmed |
| **A safe record that a person must still read:** a Review record at a safe place | The **safe Review set**, made once at the baseline by the evaluator: every Review record of a judged baseline report whose nearest row of the key is a safe one, and every Review record inside `upper_bound_for_rows` of [D-6](#d-6--the-census) that the evaluator reads in the source and labels safe, weak or unclear. The number at a checkpoint is how many records of the set are still in Review |

- The hand labels are bounded by the upper bound, because only those records can be moved by a row. The plan's
  verifier counted about 82 such records in Review on seven samples. That is an estimate for the size of the work.
- The labels are the evaluator's. They stay outside the repository. A builder sees the counts.
- A record of the set that the evaluator labelled **weak** and that becomes Protected breaks rule 2.

**The three gains,** each as a line of the results page for each sample and each group:

| Gain | Number at a checkpoint, against the baseline |
| --- | --- |
| Wrongly Protected weaknesses | The size of the set of rule 2, and the moved records with the class "a repair" that the evaluator found right |
| Missed records | The new records; of those, sent to the model; of those, Confirmed; of those, at a known row of the key. A new record that is Confirmed at a safe place is a false positive of the first meaning, and is shown in the same line |
| Safe records out of Review | The records of the safe Review set that are Protected now, and the ones that are Confirmed now, which would be a loss |

- **A held-out sample counts like any other.** The page marks it, because a gain there was not fitted.
- **If rule 3 fails for a group,** the page says so in its first table.
- **A stated weakness of rule 3.** Its numbers can fall although no finding got better, for example when a reader
  stops recording a gap. So the page shows, beside rule 3, how many of the records that count for it are moved
  records with the class "a credit with proof". A fall without such records is written as "fewer gaps, no moved
  record". [Open question 4](#10-open-questions).

### D-6 — The census

`declared-facts-census.py count` (**new**) reads report files that it is given by path, plain or gzip. It opens no
other file but the two data files of this deliverable. It needs no source of a sample, no key and no network.

**Which gaps name an unread callee.** The four kinds of [the plan](implementation-plan.md#the-gap-census), each with
the start of the detail that the reader writes before the name. The table is data of the script and a part of the
protocol.

| Gap kind | The detail starts with | Written in |
| --- | --- | --- |
| `unknown_call_result` | `call result is not modeled: ` | `scan/internal/langjs/flow_calls.go` |
| `unknown_transfer` | `call may transform or discard its arguments: ` | `scan/internal/langjs/flow_calls.go` |
| `php_call_unresolved` | `unmodeled return/content effect: ` and `unmodeled method effect: ` | `scan/internal/langphp/calls.go`, `call_methods.go` |
| `python_call_unresolved` | `unmodeled return/content effect: ` | `scan/internal/langpy/calls.go` |

- **The callee** is the rest of the detail, with runs of white space made one space. Nothing else is changed: no
  lower case, no cut at a dot or a bracket. `path.normalize(req.path).replace` is one callee.
- **A gap of one of the four kinds with another detail** names no callee, such as "response object is not modeled".
  It is counted under `(no callee)` for its kind, so that nothing is dropped without a number.
- **The builder completes the table at the base** by one recorded search: every place under `scan/internal/lang*`
  that builds the detail of one of the four kinds. A place that the table lacks is added before the baseline is
  made, and the search is in the pull request. After the baseline the table is frozen.
- **Other gaps that name a call** are counted in a second section and never in a number of the pass rule:
  `input_helper_unresolved`, `operation_from_name`, `log_transform_unresolved`, `path_unrelated_helper_limit`,
  `helper_call_limit` and `recursive_helper`. [Open question 5](#10-open-questions).

**Where the gaps of a record are.** In the list `gaps` of the record. Two gaps with the same kind, detail and place
are one. The script also searches the rest of the record for a gap of the four kinds, and stops if it finds one
that the list lacks: the definition would then be wrong, and nobody should count around it.

**A callee blocks a record** when a gap that names it is in `blocking_evidence` of the finding. The scanner lists
there what keeps the finding from a result. On a report without a model the list says what the scanner's own rules
found; on a judged report, what was still open after the answer.

**The record types that a callee fact cannot move.** A record about input validation (the kind
`input_validation_candidate`), about an outbound request (the kind `outbound_http_candidate`), or about the flow of
a rendering (the finding type `rendering-flow-review`) is in Review for a reason that no fact about a callee
changes. The three are data of the script and a part of the protocol. The builder records, for each, the place in
the code that decides its status, and reports to the lead if one of them can in fact become Protected by a credit.
A Review record of another type is **movable**.

**The counts.** For each sample:

| Count | Definition |
| --- | --- |
| For each callee: `records` | The records with at least one gap that names it. Then the same records by status word and by group. The status columns add up to `records`, because a record has one status |
| For each callee: `blocks` | Of those, the records on which it is a blocker. Then by group |
| For each callee: `sole_blocker` | Of those, the records on which no other gap of any kind is a blocker |
| For each callee: `rank` | Its movable Review records on which it is a blocker. **The later contracts take their candidates in this order** ([the plan](implementation-plan.md#the-gap-census)) |
| For each callee: `gaps` | The gaps that name it. For reading only. It is no record count |
| `records_with_named_callee` | The records with at least one such gap. **It is counted from the records, not added up from the callees** |
| `callee_record_pairs` | The sum of `records` over the callees, printed with the words "not a record count" |
| The class buckets | Every record of `records_with_named_callee` is in exactly one: `only_project`, `only_builtin_or_stdlib`, `only_library`, `only_framework_or_orm`, `only_unclassified`, or `mixed`. The six add up |
| `upper_bound_for_rows` | The records that name at least one callee and no callee of the class `project` or `unclassified` |
| The funnel, for Review | Review records; of those, movable; of those, inside `upper_bound_for_rows`; of those, with a blocker of the class `builtin_or_stdlib` or `library`; and with any blocker of the three classes that are not `project`. Each step is a subset of the one before |

The funnel is the honest ceiling for "safe records out of Review": no row can reach a record outside its last
steps, and a record inside them may still stay in Review.

**The class of a callee** is data in `callee-classes.json` (**new**), not something that the script works out. The
plan says that the script cannot tell a function of the project from a function of a package, and the verifier's
script sorted by a hand-made list with a default. A script that guessed from the spelling would be the fragile thing
that [design principle 4](../../../standards/design-principles.md#4-nothing-fragile) forbids. So a person or an agent
classifies by this rule, in this order, at the place of the gap in the source of the sample at its pin:

1. **`project`.** The name stands for a function, a method, a class or a value that a file of the sample defines,
   outside its dependency folders. An import of a file of the sample counts, and so does a method of an object whose
   class the sample defines.
2. **`builtin_or_stdlib`.** No import binds the name and the language defines it; or it is imported from the
   standard library of the language; or it is a method of a value of a type of the language, such as a text or a
   list, when the code that was read establishes that type.
3. **`framework_or_orm`.** It comes from a package that the manifest of the sample declares, and that package gives
   the application its entries, its data model or its database driver. A method of an object that such a package
   hands to a handler counts, and so does a method of a class that inherits from its model class. The file lists
   these packages once, each with a reason.
4. **`library`.** It comes from any other package that the manifest declares.
5. **`unclassified`.** What the name stands for was not established from what was read. This is the answer whenever
   1 to 4 need a guess. **There is no default class.**

- An entry has the sample, the callee, the class, and its evidence: the file and line at the pin, and the import line
  or the definition line. A callee that stands for different things in different files gets one entry for each file.
- **Every callee with three or more records in a development sample, the ten with the most records of each
  development sample, and every callee with a `rank` above zero must have an entry.** `count --strict` fails and
  lists the ones that lack one. Every other callee is `unclassified`.
- For a held-out sample the builder classifies the same way. Its entries go to the folder outside the repository
  ([D-11](#d-11--where-the-results-live)).
- The reviewer reads each entry against its evidence. The number of entries by class is in the pull request.

**The same output twice.** Callees are sorted by sample, then by `rank`, then by `records`, both from high to low,
then by the bytes of the name. Keys of the JSON are sorted. The output has no time, no host and no absolute path. It
names each input by its sample label and its SHA-256. The order of the inputs on the command line changes nothing.

**What the census cannot see.** The page prints these sentences above every census table.

- A weakness that is missed has no record, so it has no gap. The census says nothing about true positives that are
  missing. The adding kinds are measured by new records, not by the census.
- A name that a reader credits today has no gap. So the census does not see a credit that is withdrawn, and not a
  Twig field that loses its place. [D-7](#d-7--the-complementary-count) is the count for those.
- A gap is no proof of cause, and a blocker is no proof either: a record may have more reasons than the list holds,
  and removing one gap may change no status.
- A fact that a result keeps the structure of the request, such as one for `JSON.parse`, helps the model to confirm
  a weakness. It makes no record safe. So a high rank is a candidate, not a promise of a Protected record.
- A callee is a text. Two different functions with one name are one line until `callee-classes.json` has an entry for
  each file.

### D-7 — The complementary count

The census sees what gives `unknown` today. It does not see a credit that rests on a spelling. The strongest
expected gain is the withdrawal of such credits, so the baseline needs their number too.

`credit-names.json` (**new**) lists the names that the initiative will move into rows or bind by an origin function:
the names of [the plan's table of rows](implementation-plan.md#the-rows-by-package), the seven Twig names of
[05](05-twig-names-leave-the-reader.md), the two of [06](06-encore-rows.md) and the 33 builtins of
[08](08-php-builtin-rows.md). Each entry has the name, the language group, the package or the word `language`, the
deliverable, and the place in the plan or the contract that it was taken from. No name comes from a key or from a
sample.

For each sample and each name, `count` gives the **name-credit candidates**: the records that have a credit and
whose recorded flow holds a call of the name.

- **A record has a credit** when its group is Protected, or when at least one of its paths has a protection word
  other than `unknown` and `raw`. The two are counted apart.
- **The recorded flow** is what the record saves about the way of the value and its credit: the texts of the
  transfers of its dependencies, the text of the operation, the evidence items that a path names in `controls`, the
  evidence of its guards, and the `reason` of a path. The builder writes the places into the same table of the
  script as the paths of [D-4](#d-4--the-metrics-defined), and tests each.
- **A call of the name** is the name as a whole word before `(`, or after `|` for a template filter.

`count` also gives, for each sample, the Protected records by record kind and by guard kind, so that a reader sees
which of them rest on no name at all, such as a bound parameter of a query.

**Its limits, printed with it.** It is a search of a text, as the plan's own count was. A candidate is a record whose
flow shows the name, not a record that rests on it. A credit whose evidence is not saved is missed. So the number is
a guide to where the withdrawals can land, not a promise. From the first writer of `declared_facts` on, the entries
give the exact number for a name that is a row, and every checkpoint shows both.

**The packages behind the names.** For each sample and each package of `credit-names.json` that its manifest
declares, the page has one line: declared with an exact version or with a range, and the version in the lock file or
"not locked". The builder makes it by hand with recorded commands. It is the count that the plan asks 09 for
([what cannot be specified before a measurement](implementation-plan.md#what-cannot-be-specified-before-a-measurement)):
the candidates of a package without a locked version are the records that a rule on locked versions can cost.

### D-8 — Who reads a key

The rule is the repository's: a key stays away from anyone who builds or repairs, and only a separate evaluator
reads it ([project preferences](../../../standards/project-preferences.md#evaluation),
[keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate),
[general detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes),
[the plan](implementation-plan.md#who-reads-a-key)).

| Role | Model | Writes | May open |
| --- | --- | --- | --- |
| The builder of 09 | Opus | The script, its test, the data files, the cases, the twins, the page | The source of the development samples in `<SAMPLES>`, every report, the census |
| A builder of a later deliverable | Opus | Rows, origin functions, its own case | The same, and for a held-out sample only its totals |
| The evaluator | Opus, an agent of its own that writes no row, no fixture and no script | The counts of rules 2 and 5, the safe Review set, a verdict for each record of rule 4 | The keys, the guides, the scored results, every report |
| The lead | — | The folder `<SAMPLES>`, the word for each judged scan | Everything. It passes no key content on |

A judged report is the scanner's output. It is no key, and a builder may read it. A scored result, a label and the
safe Review set are the evaluator's.

**What a builder does not open.** Every file that the table of [answer keys](../../../evaluation/answer-keys.md)
links as a guide or a key, and:

- in this repository: `.zazz/evaluation/*-detection-guide.md`, `*-key.json`, `recall-gap-inventory/`,
  `juice-shop-comparison-rows.json`, the files `*-found-*.json`, `*-place-review-*.json` and
  `false-positive-review-*.json`, `docs/samples/ThreatByte/cases.json`, `docs/samples/juice-shop/xss-answer-key.md`,
  and the member `answer_key` of a `metadata.json`;
- in a sample: `tests/expected-scanner-findings.json` of vuln-nextjs and of vuln-django-play-plus. The lead removes
  both from `<SAMPLES>` and records that nothing else differs from the pin;
- outside: the folder of withheld keys under `_test-findings/`, and the evaluator's folder.

**What the evaluator gives back.** For each sample the numbers of rules 2 and 5 and of the three gains. For each
record of rule 4, "right" or "not right" with one sentence from the source. It gives no row of a key, no identifier
of a row, no label of a single record and no place of a weakness that a builder did not already list.

**An agent that opened a key by mistake** says so, stops, and is replaced by a clean agent
([keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate)).

**`expected.json` holds no label of a key.** It is what the scanner wrote. Nothing in a case says "weak" or "safe".

### D-9 — The sample fixtures

[S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures) gives the rule, after the owner's words:
"we can also include samples from our sample apps in the integration-regression tests for the solution". This
contract builds the layout, the test and the first cases.

**It needs [decision 31](implementation-plan.md#decisions-for-the-owner).** With a no, the test and the layout are
built with synthetic cases only, the samples are measured from their checkouts, and the page says that no test in CI
shows the metric. With a yes, `general-detection.md` gets one sentence after "Fixtures are synthetic.":

```text
One exception: a marked regression case cut from a sample, under `scan/testdata/declared-fact-samples/`, with its
licence, its pinned revision and a synthetic twin
([declared facts 09](../specifications/initiatives/scan-declared-facts/09-findings-baseline.md#d-9--the-sample-fixtures)).
```

The owner approves this sentence with decision 31.

**The layout.**

```text
scan/testdata/declared-fact-samples/
  <sample>/<case>/            the excerpt, with the paths that it has in the sample
  <sample>/<case>.case.json   provenance and subjects (new)
  <sample>/<case>.expected.json
  <sample>/LICENSE            the licence file of the source
  twins/<case>/               the synthetic twin
  twins/<case>.case.json      subjects, and how the shape differs
  twins/<case>.expected.json
```

`architectureFixtures` reads five named trees under `scan/internal/` and no path under `scan/testdata/`. So the
golden file of `TestArchitectureBaseline` gets no new fixture, and a test of this deliverable asserts it.

**Which cases 09 adds.** One for each language group, at most three
([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)). The choice is by a rule, so that it does
not rest on anybody's first numbers:

1. Take the census of the baseline for the development samples of the group from which
   [D-2](#d-2--the-sample-set) allows a case.
2. Take the callee with the highest `rank` whose class is `builtin_or_stdlib`, `library` or `framework_or_orm`. If
   no callee of the group has a rank above zero, take the name of `credit-names.json` with the most name-credit
   candidates. On a tie, the first by the bytes of the name.
3. Cut the route with the most of its records.

For PHP no sample is allowed until the owner answers [open question 2](#10-open-questions). If the answer is not
there when the cases are cut, 09 lands with two cases, and the first PHP deliverable that follows adds the third.

**What is cut, and how large.** As S12 says: the file or the route in which the name occurs, the files that the
reader needs to follow it, and the manifest and the lock file cut down to the packages that `credit-names.json`
names. At most 12 files and 600 lines for a case. A file is cut only by leaving out whole functions, whole routes or
whole entries of a manifest, and the case file names what was left out. No line is rewritten.

**The case file** (`<case>.case.json`, **new**) holds: the sample, the address of its repository, the pinned
revision, the licence by its SPDX name, each copied file with its path in the sample and the SHA-256 of the whole
file at the pin, what was left out of it, the callee that the case is about, and the **subjects**: the records that
the case is about, each by the kind and the place of its operation.

**The cut is faithful.** For each subject the builder compares the record in the case with the record of the same
operation in the offline report of the whole sample, by the fields of the projection below. They are equal, or the
page lists the difference and its cause. A case whose subject loses the gap or the credit that it is about is not a
case: more files are added within the limit, or the next callee is taken.

**Who sets the expected values.** The scanner. `expected.json` is written by the flag
`-update-declared-fact-samples` (**new**) and never by hand
([golden files](../../../standards/testing.md#4-golden-files)). For each record it holds: the kind, the place, the
entry, the status of the scan without a model, the protection of each path with its context or operand, the guard
kinds, the gaps with kind, detail and place, and the entries of `declared_facts`. The status is one member more than
S12 lists. It is there because a move toward Protected is the owner's goal, and the lead is told of the difference.
No judged status is in the file: the test runs without a model.

**Before and after.** 09 writes the files at the base. A later deliverable runs the flag for its case, and the diff
of `expected.json` is its list of moved records
([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures), with
[decision 25](implementation-plan.md#decisions-for-the-owner)). A record that disappears from an `expected.json`
stops that deliverable.

**The twin.** Each case has one, written by the builder, in the same language:

- **Other names.** No identifier, route, file name or text of the sample, apart from the unread callee itself and
  the words of the language. `TestDeclaredFactSampleCases` searches each twin for the identifiers of its case.
- **Another shape.** The callee is reached in another ordinary way than in the case, and the case file of the twin
  says which: for example the result in a variable where the case uses it inline, the call in a helper of another
  file where the case has it in the handler, or another kind of entry.
- **The same facts.** `TestDeclaredFactSampleTwins` compares the subjects of the case and of the twin by one
  **projection**: the kind of the record, the protection and the context or operand of each path, the guard kinds,
  the gap kinds with the callee that a gap names, the rows and proofs of `declared_facts`, and the status. Places,
  entries and evidence texts are left out, because they hold the names.

So a later deliverable must move the case and the twin in the same way. A rule that moves the case and not the twin
was fitted to the sample, and the test fails. The twin is not the general proof of a row: the generated programs and
the tests of each deliverable are. It is the guard that a sample case cannot pass alone.

**Licence.** Each sample folder has the licence file of its source, and the case file names the revision. Only the
samples that [D-2](#d-2--the-sample-set) marks "Yes" are copied. The test refuses a case whose SPDX name is not on
its list of allowed licences, which holds what the owner allowed.

### D-10 — The checkpoint procedure

Every deliverable runs it before its pull request is ready. A deliverable that must change no status runs it too:
its table must be empty.

**The command.**

```sh
go build -o "$RUN/scan" ./scan/cmd/scan
python3 .zazz/evaluation/declared-facts-census.py checkpoint \
  --scan "$RUN/scan" --samples "$SAMPLES" --out "$RUN" --before "$BEFORE" --name <deliverable>
ZAZZLES_COMPARE_APPS="$SAMPLES" ZAZZLES_COMPARE_OUT="$RUN/lines.txt" ZAZZLES_COMPARE_WITH="$BEFORE/lines.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
go test ./scan/cli -run 'TestDeclaredFactSample' -count=1
python3 .zazz/evaluation/declared-facts-census.py checkpoint --judged \
  --scan "$RUN/scan" --samples "$SAMPLES" --out "$RUN" --before "$BEFORE" --name <deliverable>
```

- `$RUN` is a new folder under `<container>/_test-findings/declared-facts/<deliverable>/`. `$BEFORE` is the folder of
  the checkpoint before: for the first deliverable after 09, the baseline. The three paths are absolute.
- **The first `checkpoint`** scans each sample of `$SAMPLES` without a model, from that folder and by its relative
  name, runs `count`, and runs `compare` against `$BEFORE`. It stops when a sample of the protocol is missing,
  unless `--not-measured <sample>` names it.
- **`TestCompareApplications` fails by design when a record changed,** because a line holds the digest of its
  record. That is expected here. `compare` reads both line files and pairs each line that is gone with a new line of
  the same identity. A gone line without a pair is a lost record. A pair with another request digest is a record
  whose request changed.
- **`checkpoint --judged`** runs after the offline part, by the list and the rules of
  [D-3](#d-3--offline-and-judged): at an ordinary checkpoint only for the samples with a moved record, and it prints
  the samples and the expected requests before it starts. It then runs `count` and `compare` on the judged reports,
  and splits every changed status by "request changed or new" and "same request".

**The output.** In `$RUN`: for each sample `findings.json` and, when judged, `findings.judged.json` with its run
manifest; `counts.json`; `lines.txt`; and `checkpoint.md`. The builder copies `counts.json` to
`.zazz/evaluation/declared-facts/<deliverable>.json` and the tables of `checkpoint.md` into the results page and
into the pull request. For a held-out sample the tracked copy has totals only.

**The table for the pull request.** One line for each record that moved, on any sample and in any case. A record
moved when its offline status, a protection, a context, a guard kind, a named callee, a blocker or an entry of
`declared_facts` differs, when its judged status differs and its request changed, or when it is new or lost.

| Column | Filled by | Values |
| --- | --- | --- |
| Sample, kind, file and line, entry | The script | |
| What changed | The script | The member, with "before → after". The judged status in a column of its own |
| Direction | The script | `toward Protected`: a status enters the group Protected, or a path leaves `unknown` or `raw` for a credit. `away from Protected`: the reverse. `new record`. `lost record`. `other`: anything else |
| Class | The builder | `a credit with proof`, `a repair`, `the price of the rule`, `a new record`, `no change of meaning`, or `not explained` |
| Reason | The builder | The row and its check, or the declaration or the import that hides the name, or the missing lock entry |
| Toward the owner's goal? | By the class | See below |

| Class | Means | Toward the goal? |
| --- | --- | --- |
| A credit with proof | A checked row gives a field its credit | **Yes,** a safe record can leave Review. The evaluator checks it against rule 2 and the safe Review set |
| A repair | A credit was wrong and is withdrawn | **Yes,** a weakness is no longer hidden. The evaluator checks it under rule 4 |
| A new record | An operation that was missed is recorded, and the model is asked about it | **Yes,** if the model confirms it at a real weakness. The judged column and the evaluator say so |
| The price of the rule | A credit that was right loses its proof: no lock file, a version outside the range, a polyfill | **No. A cost.** It is counted and shown to the owner |
| No change of meaning | An entry of `declared_facts` appears, or a text differs, and no status or protection moves | Neither |
| Not explained | The builder cannot say why | **The deliverable stops** |

Below the table, for each sample: toward the goal, a cost, neither, and lost. Then the two numbers of rule 3 and the
funnel of [D-6](#d-6--the-census) against the baseline, the judged statuses by group against the baseline with the
noise of the control, and the requests that were sent. A lost record stops the deliverable, whatever its contract
says.

**Expected and found.** A contract that names the records that it moves compares its list with this table. A record
in the table that the contract did not expect is a halt of that contract.

### D-11 — Where the results live

| What | Where | Tracked? |
| --- | --- | --- |
| The protocol in short, the baseline, the census, the candidates, the package lines, each checkpoint | `.zazz/evaluation/declared-facts-results.md` (**new**) | Yes |
| The counts of the baseline and of each checkpoint | `.zazz/evaluation/declared-facts/baseline.json`, then `<deliverable>.json` | Yes. Counts, callee names of development samples, digests. No source text |
| The reports with and without a model, the run manifests, the line files, `checkpoint.md`, the per-callee list and the classes of a held-out sample | `<container>/_test-findings/declared-facts/` | No ([run artifacts](../../../standards/run-artifacts.md)). The page names the folder and the SHA-256 of each report |
| The evaluator's files: the scores, the labels, the safe Review set | `_test-findings/declared-facts/evaluator/` | No. A builder does not open it |

**The baseline revision** is the commit of the base of this branch. The page records it, and the last commit below
it that changed a file under `scan/`. The diff of this branch under `scan/` is the test file and the fixture tree
only, and a criterion checks that. So the scanner of the baseline is the scanner of `stage`.

**If the folder outside is lost,** the offline baseline is made again by checking out the baseline revision and
running the checkpoint without `--before`. Its counts must equal `baseline.json` byte for byte. A judged report
cannot be made again with the same answers, so the lead keeps that folder until the initiative ends.

**The first table of the page** is for the owner: for each language group, the three gains, the two meanings of
false positive, the two numbers of rule 3 and the costs so far, at the baseline and at the last checkpoint, each
marked "offline" or "judged". One more table compares the baseline census with the plan's numbers and the
verifier's. A difference is listed with its cause: another scanner revision, a judged report against an offline one,
or another definition. None of the three is taken as right without the comparison.

### The five questions

1. **Which pattern?** A change claims to improve findings, and the claim can only be checked against a count that
   was fixed before the change.
2. **Which rule, and three cases?** Count each record once by what it saves, compare two builds by the identity of a
   record, count a judged status only where the request changed, and let a person outside the build say what is
   right. A record with one gap for a builtin that blocks it; a record with a gap for a builtin and one for a
   function of the project; a Protected record whose flow names a builtin and that has no gap at all.
3. **Every language?** Yes. The script reads the saved report, which has one form for every language. The classes
   and their rule name no language. The cases live in one tree with one test.
   **This deliverable adds no conditional on a language in shared code.** The table of callee gaps names four kinds,
   of which one belongs to the PHP reader and one to the Python reader. It is a registration of data with one rule,
   justified here once: each reader chose its own word for the same gap before this initiative, and renaming them is
   a change of a saved word that this deliverable must not make.
4. **The simplest version?** The plan's first script: count callee names in gaps. It counts a record once for each
   callee, cannot say which records a row can reach, and sees no credit that is withdrawn. The verification showed
   what that costs: its first ranking put a builtin on top that blocks almost no record in Review. The version here
   adds the buckets, the blockers and the candidates, and nothing that guesses.
5. **How does it fail, and who sees it?** A report with a new form: the script stops on a record without a status,
   on a status word that it does not know under `--strict`, and on a callee gap outside the list of the record. A
   gap kind that a reader adds later: it is not in the frozen table, and the page says that the table is of the
   base. A wrong class: the reviewer reads the evidence of each entry. A judged difference that is noise: the
   control and the request digest show it. A sample that was fitted: the twin fails, and the held-out sample shows
   no gain.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- **Judged scans:** only the scans of the list of [D-3](#d-3--offline-and-judged), only after the lead says that the
  owner has confirmed the list, only through `checkpoint --judged`. Never print or save the key. Never start a
  stopped scan again without the lead.
- No download: a missing sample is the lead's to get.
- Never open a file of [D-8](#d-8--who-reads-a-key). Scan only the folder `<SAMPLES>` that the lead prepared.
- Copy no line of a sample that [D-2](#d-2--the-sample-set) does not mark "Yes".
- A subagent gets an explicit model, and its description starts with the model. The report lists each one. No Fable
  subagent.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- a sample of the protocol cannot be prepared at its pin, or its folder holds a key file;
- two runs of the scan without a model, or of the script, differ on one build;
- a judged scan stops, or sends more than twice its expected requests;
- the faithful cut of a case fails for the two callees with the highest rank of a group;
- an existing test, fixture, golden file or expectation differs with the change;
- the diff needs a path outside section 3, or a file under `scan/` other than the test and the fixture tree;
- the protocol of this contract cannot be built as written. Do not change a definition: report it.

## 6. Acceptance criteria

Tests of the script are in `.zazz/evaluation/test_declared_facts_census.py` and write their reports in the test, with
neutral names. Tests in Go are in `scan/cli/declared_fact_samples_test.go`.

**The script**

1. **One record, two gaps of one callee.** A report with one record that has two gaps for `f` gives `records` 1 and
   `gaps` 2 for `f`. `test_a_record_counts_once_for_a_callee`.
2. **One record, two callees.** A record with a gap for `f` and one for `g` gives `records` 1 for each,
   `records_with_named_callee` 1 and `callee_record_pairs` 2. `test_a_record_with_two_callees_is_one_record`.
3. **The sums.** On a report with records of every bucket, the six buckets add up to `records_with_named_callee`,
   the status columns of each callee add up to its `records`, and each step of the funnel is a subset of the one
   before. `test_buckets_statuses_and_funnel_add_up`.
4. **The upper bound.** A record with a builtin and a function of the project is `mixed` and outside
   `upper_bound_for_rows`. A record with a builtin and a library is `mixed` and inside it. A record with a callee
   that has no entry is outside it. `test_upper_bound_leaves_out_project_and_unclassified`.
5. **The blocker.** A callee whose gap is in `gaps` and not in `blocking_evidence` has `blocks` 0. With the gap in
   both, `blocks` is 1, and `sole_blocker` is 1 only when no other gap blocks. `test_a_callee_blocks_only_when_listed`.
6. **The rank.** A callee that blocks a Review record of the kind `input_validation_candidate` has `rank` 0. With a
   movable kind it has `rank` 1. `needs_evidence` counts as Review. `test_rank_counts_movable_review_blockers`.
7. **Only the four kinds.** A gap without a callee of each of the four kinds is counted under `(no callee)`, and a
   gap of another kind with the same detail is not counted. `test_only_the_four_kinds_name_a_callee`.
8. **A callee gap outside the list of the record** stops the script. `test_a_callee_gap_outside_the_list_stops`.
9. **The same bytes twice.** `count` on the same inputs twice, and with the inputs in another order, gives the same
   bytes. The output has no time and no absolute path. A gzip report gives the same counts as the plain one.
   `test_output_is_stable`.
10. **A broken report stops the script.** A record without a finding, a finding without a status, or a file that is
    no report gives an error that names the file, and no output file. `test_a_broken_report_stops`.
11. **Strict.** With a callee of three records, or of rank 1, that has no entry, `count --strict` fails and names
    it. An unknown status word fails it too. Without the flag both are listed. `test_strict_needs_classes_and_known_statuses`.
12. **The candidates.** A Protected record whose flow holds `name(` is a candidate for `name`. A record whose flow
    holds `rename(` or the bare word `name` is not. A text with `|name` is.
    `test_name_credit_candidates_match_a_whole_call`.
13. **The identity.** Two reports whose one record differs only in a protection give one moved record, no lost and
    no new one. Two records of one identity that become one give one lost record. `test_compare_pairs_by_identity`.
14. **The direction.** `unknown` to a credit is `toward Protected`; a credit to `unknown` is `away from Protected`; a
    changed evidence text alone is `other`. `test_compare_names_the_direction`.
15. **The line files.** A gone line and a new line of one identity are paired, and the pair says whether the request
    digest changed. A line with another number of fields than `TestCompareApplications` writes stops the script.
    `test_compare_reads_line_files`.
16. **Noise is counted apart.** A judged status that differs on a record with the same request digest is in the
    count "same request" and in no line of the table. With another digest it is a line.
    `test_a_judged_change_needs_a_changed_request`.
17. **The protocol digest.** The test holds the digest as a literal. `compare` refuses two files with different
    digests. `test_protocol_digest_is_pinned`.
18. **The judge.** With a stub in place of the scanner: `checkpoint` passes no `--judge`. `checkpoint --judged`
    passes exactly `--judge gemini --judge-model gemini-decision-1`, refuses another provider or model, puts no key
    into an argument or an output, and at a checkpoint with `--before` scans only the samples with a moved record.
    `test_checkpoint_judges_only_as_listed`.
19. **Held out.** The tracked output of a held-out sample has its totals, buckets and funnel and no callee name.
    `test_held_out_sample_has_no_callee_list`.

**The baseline and the census**

20. **The offline baseline is made.** Each of the eight samples is scanned without a model at the baseline revision,
    or is listed as not measured with its reason. `baseline.json` holds the metrics of
    [D-4](#d-4--the-metrics-defined), the census, the candidates, the protocol digest, each pin and the SHA-256 of
    each report.
21. **Twice.** The offline checkpoint is run twice at the baseline. `counts.json` is equal byte for byte. If a
    report differs between the two runs, the builder stops.
22. **The judged baseline is made.** The eight scans and the three control scans of [D-3](#d-3--offline-and-judged)
    are run once each, after the owner's confirmation. The page has, for each, the requests that were sent beside
    the expected number, the statuses by group, the census with blockers, and the noise of the control. A scan that
    was not run is listed with its reason.
23. **The table of callee gaps is complete at the base.** The recorded search of [D-6](#d-6--the-census) is in the
    pull request, with each place in the table or left out with a reason.
24. **The record types.** For each of the three types that a callee fact cannot move, the pull request names the
    place in the code that decides its status.
25. **The classes.** `count --strict` passes on the development samples, on the offline and on the judged reports.
    Each entry has its evidence. The pull request states the number of entries by class.
26. **The ranking.** The page lists, for each development sample, the callees by `rank` on the judged baseline, with
    class, `blocks` and `sole_blocker`. It is the list that the later contracts choose from.
27. **The reference census** on the saved judged reports of `docs/samples/` is on the page, with the comparison to
    the plan's and the verifier's numbers, each difference with its cause.
28. **The package lines** of [D-7](#d-7--the-complementary-count) are on the page, with their commands.
29. **The page** has the owner's first table, the sentences on what the census cannot see, the limits of the
    candidates, and the place of the files outside the repository. `go run ./tools/mdlint` and
    `go test ./tools/docguard` pass.

**The fixtures**

30. **The cases pass at the base.** `TestDeclaredFactSamples` scans each case and each twin without a model and
    finds the records of its `expected.json`. Two runs give the same result.
31. **The twins agree.** `TestDeclaredFactSampleTwins`: the subjects of each case and of its twin are equal in the
    projection of [D-9](#d-9--the-sample-fixtures).
32. **The twin guards.** With one local change that is not committed, which credits the callee of a case only when
    the file has the name that it has in the sample, `TestDeclaredFactSampleTwins` fails. The pull request shows the
    change and the failure.
33. **The rules of a case.** `TestDeclaredFactSampleCases`: every case has its case file, its licence file and its
    twin; the SPDX name is allowed; no case has more than 12 files or 600 lines; no twin holds an identifier of its
    case; no path of `architectureFixtures` lies under `testdata/declared-fact-samples`.
34. **The cut is faithful.** The page has, for each subject, the comparison with the record of the whole sample.
35. **No label of a key.** No file under `scan/testdata/declared-fact-samples/` and no tracked file of this
    deliverable holds a row, an identifier or a label of an answer key. The reviewer checks it. The builder states
    that it opened no file of [D-8](#d-8--who-reads-a-key).

**The whole**

36. **Nothing else changes.** `go test ./scan/... -count=1` passes with no edited expectation.
    `git diff --name-only <base>..HEAD -- scan` lists `scan/cli/declared_fact_samples_test.go` and paths under
    `scan/testdata/declared-fact-samples/` only.
37. **The evaluator's baseline.** For each sample the page holds: the known weaknesses that are found and missed and
    the false positives of the first meaning, from the judged baseline; the size of the set of rule 2, offline and
    judged; and the size of the safe Review set with the number of hand labels by verdict. Nothing else of a key or
    a label is on the page.

## 7. Test strategy

- **The script is tested on reports that the test writes,** a few records each. No test of the script reads a
  sample, a saved report of `docs/samples/` or a key, and none reaches a model. So CI needs nothing but the
  repository.
- **The cases are tested by the scanner itself,** in `scan/cli`, as `applicationLines` scans an application:
  `pipeline.AnalyzeWithOptions` without a model. The test writes its expected files with its own flag.
- **The measurement is not a test.** The baseline and each checkpoint are runs on samples outside the repository.
  Their evidence is the tracked counts with the digests, and for a judged scan its run manifest.
- **One mutation for the twin** (criterion 32), because the twin is the only guard against a fitted rule.
- **Each rule of counting is taken out once:** the dedup of a gap, the dedup of a record over callees, the kind
  filter, the blocker test, the movable filter, the whole-word match and the request-digest filter. With each
  removed, a named test of criteria 1 to 16 fails. The list is in the pull request
  ([evidence for shared decisions](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).
- **Not tested:** the class of a callee and a label of the evaluator. Both are reviewed data.

Commands:

```sh
(cd .zazz/evaluation && python3 -B -m unittest discover -p 'test_declared_facts_census.py')
go test ./scan/cli -run 'TestDeclaredFactSample' -count=1
go test ./scan/... -count=1
gofmt -l scan && go vet ./scan/...
go run ./tools/mdlint -all .zazz/specifications/initiatives/scan-declared-facts .zazz/evaluation/declared-facts-results.md
go test ./tools/docguard
```

## 8. Execution sequence

1. **Run first.** `go test ./scan/... -count=1` at the base. Record the baseline revision.
2. **The failing tests.** Write criteria 1 to 8 as tests. They fail: no script exists.
3. **`count`:** the gaps, the blockers, the counts, the buckets, the funnel, the stable output. Then the candidates
   and `--strict`.
4. **`compare`:** the identity, the direction, the line files, the request digest, the protocol digest. Then
   `checkpoint`, with and without `--judged`, against the stub.
5. **The recorded search** for the table of callee gaps, and the places for the three record types. Freeze the
   protocol and pin the digest.
6. **The offline baseline.** Ask the lead for `<SAMPLES>`. Run the offline checkpoint twice without `--before`. Stop
   if the two runs differ.
7. **The judged baseline.** Ask the lead whether the owner has confirmed the list. Then the eight scans and the
   three control scans, one after the other. Record the requests of each.
8. **The classes and the names.** Write `credit-names.json` from the plan and the contracts. Classify by the rule.
   Run `count --strict` on both kinds of report. Make the package lines.
9. **The cases.** Choose by the rule of [D-9](#d-9--the-sample-fixtures), cut, check that the cut is faithful, write
   the twins, write the expected files with the flag, run the mutation.
10. **Hand over to the evaluator** the folder of the baseline reports and the list of records inside
    `upper_bound_for_rows`. Take its numbers for criterion 37 into the page.
11. **The page,** the two lines of the contributor guide, and with decision 31 the sentence of the standard.
12. **The draft,** with the tables of the pull request: the counts, the requests, the entries by class, the search,
    the mutation lists, the commands and their results.

Steps 2 to 6, 8 and 9 need no model. If the owner's confirmation is late, they are finished first, and the draft
says that the judged baseline is open.

## 9. Definition of done

- [ ] Criteria 1 to 37 pass, each with its named test or evidence.
- [ ] No product code and no existing test, fixture or expectation is edited.
- [ ] Every judged scan that was run is on the list, and its requests are on the page.
- [ ] The builder states that it opened no key, and the evaluator's numbers are on the page.
- [ ] Every sample is measured or listed as not measured with its reason.
- [ ] The owner has answered decision 31 and open question 2, or the cases are limited as this contract says.
- [ ] The draft has had at least two review passes by an agent that did not write it.
- [ ] The run log, this page's change log and both index pages are current.

## 10. Open questions

1. **For the owner: [decision 31](implementation-plan.md#decisions-for-the-owner),** the exception for a case cut
   from a sample, with the sentence for the standard in [D-9](#d-9--the-sample-fixtures).
2. **For the owner: three licences that decision 31 does not fit.** What was read for this contract:
   - **vuln-symfony** is listed by decision 31 as allowed. Its source is VulnerableSymfony of Secureaks under
     **CC BY-NC-SA 4.0** (`docs/samples/vuln-symfony/metadata.json` and its `README.md`). That is neither MIT nor
     Apache, and it forbids commercial use. May a case be cut from it? This contract assumes no.
   - **vuln-django-play-plus** has no licence file, and it extends `vuln_django_play`, which has none either
     (`docs/samples/vuln-django-play-plus/README.md`). May a case be cut from the files that we wrote alone? This
     contract assumes no until the owner says which files are ours.
   - **DVWA** is excluded because it is under the GPL, version 3. The `LICENSE` of this repository is the GPL,
     version 3, too. If the licence was the only reason, DVWA may be the one PHP sample that can be copied. This
     contract keeps the plan's no.

   With three times no, PHP has no case from a sample, and its metric is measured from the checkouts only.
3. **For the owner: the list of judged scans** in [D-3](#d-3--offline-and-judged), to confirm once at sign-off: all
   eight samples at the baseline, three control scans, about 1,294 requests with `gemini-decision-1`; then at each
   checkpoint only the samples with a moved record; and all eight at the end.
4. **For the owner: rule 3.** It can pass when gaps fall and no record moved toward Protected. Shall the rule also
   ask for at least one record of the class "a credit with proof" in the group? This contract shows the number and
   leaves the rule as the plan has it.
5. **For the owner or the lead: the second section of the census.** Six other gap kinds name a call
   ([D-6](#d-6--the-census)). They are counted apart and are in no pass rule. Is that right, or shall
   `input_helper_unresolved` join the four?
6. **For the owner: [decision 35](implementation-plan.md#decisions-for-the-owner).** This contract reports both
   meanings of "false positive". The second needs the evaluator's hand labels of the Review records that a row can
   reach, once, at the baseline.
7. **For the lead: PHP has no held-out sample.** A third PHP application would need a pin and a key.
8. **For the lead: who the evaluator is,** and that it starts with no access to the builders' drafts of rows.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "09": the standards lookup, the baseline revision, the
folder `<SAMPLES>` with each pin as checked, the owner's confirmation of the list of judged scans with its date,
phase completions with commit and command result, the two offline runs with their digests, each judged scan with its
requests and its run manifest, deviations, the samples that were not measured, the statement on the keys, the review
findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement deliverable 09 of the initiative "Declared facts" in Zazzles (Code Scan): the findings baseline.
You are an Opus agent. You build a measurement. You change no product code and you write no row.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-09-findings-baseline, created by the lead
from scan-declared-facts-plan. Verify with pwd, git branch --show-current and git status before any edit. Use no
other worktree.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md, with its section on credentials and live model calls.
2. .zazz/specifications/initiatives/scan-declared-facts/09-findings-baseline.md, end to end. It is the contract.
3. The sections of the plan that its section 1 names.
4. The code of its table "Code to trace".

Never open an answer key, a detection guide of a sample, a label or a scored result. Section D-8 of the contract
lists the files. If you open one by mistake, stop and tell the lead. Scan only the folder of samples that the lead
gives you.

Do: build the script with count, compare and checkpoint; its tests; the two data files; the offline baseline of the
eight samples, run twice; the judged baseline and the control; the census with blockers and classes; the
candidates; the first cases with their twins and the three Go tests; the results page. Follow section 8 in order:
write the failing tests first.

Judged scans: run only the scans that D-3 lists, only with --judge gemini --judge-model gemini-decision-1, only
through checkpoint --judged, and only after the lead tells you that the owner has confirmed the list. Never print
or save the key. If a scan stops, report it. Do not start it again and do not try another provider or model.

Do not: change a file under scan/ other than scan/cli/declared_fact_samples_test.go and
scan/testdata/declared-fact-samples/; edit an existing test, fixture or expectation; change a definition of the
protocol; guess the class of a callee; copy a line from a sample that D-2 does not mark "Yes"; download anything.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent.

Deliver: commits on the branch, a draft pull request against scan-declared-facts-plan with the counts of the
baseline, the requests of each judged scan, the number of class entries, the recorded search for the callee gaps,
the mutation lists, your statement that you opened no key, and the commands with their results. Do not merge.
```

The evaluator gets a prompt of its own from the lead: the rows of
[D-5](#d-5--the-pass-rule-the-three-gains-and-how-each-is-computed) that name it, [D-8](#d-8--who-reads-a-key), and
the folder of the reports. It is an Opus agent, and its description starts with the model.

## 13. Implementation and review change log

No changes recorded.
