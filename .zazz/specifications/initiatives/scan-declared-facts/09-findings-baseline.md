# Declared facts 09 — The findings baseline, the census and the sample fixtures

**Worktree / branch:** [Session B’s assigned worktree](implementation-plan.md#two-sessions-after-track-1) · `scan-declared-facts-09-findings-baseline`
**Initiative:** [Declared facts](index.md), contract 09 of the
[implementation plan](implementation-plan.md#findings-metrics)
**Deliverable:** the measurement of the initiative: the one pass rule, the frozen protocol, the baseline of eight
samples without a model and with one, the decided share, the names page from the output of `TestReaderNames`, the gap
census script, the checkpoint procedure, and the test `TestDeclaredFactSamples` with its first cases
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch and one pull request to `stage`. Which change waits for it: [the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09)
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable)
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "09" · **Tracking:** the run log only
**Implementation:** one Opus implementer, and one separate Opus evaluator for the part that reads a key. Review by Opus
([models for each role](../../../standards/project-preferences.md#models-for-each-role))

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) ·
[3 Scope](#3-scope-and-review-shape) · [4 Decisions](#4-decisions) · [Judged scans](#d-3--offline-and-judged) ·
[Pass rule](#d-5--the-pass-rule-the-gains-and-how-each-is-computed) ·
[Checkpoint](#d-10--the-checkpoint-procedure) · [Names](#d-12--the-centralization-metric) · [Five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** Every existing file, function, test, flag and saved member named here was looked up in
this checkout at `fb85dfe7b`. A name that does not exist yet is marked **new**. Two things were run for this
contract: one scan without a model of the fixture `scan/internal/langpy/testdata/command-injection`, to confirm the
command of [D-3](#d-3--offline-and-judged), and a reading of the saved reports under `docs/samples/`, to confirm the
gap kinds, the status words and the member `blocking_evidence`. The names test was read in the code of
[contract 20](20-python-command-calls.md#d-6--the-names-test). No sample was scanned for this contract. **No census number in this contract is
a result:** the numbers of the plan and of the independent verifier are quoted only where a size is
estimated, and the script is specified by what it does.

## 0. Capability

### Why we need this

The owner's goal, in the owner's words of 2026-12-28: "the goal of this work is to improve our scan findings
metrics", "we should see improved TP and reduced FP for some of our JS/TS, PHP and Python sample apps", and "we have
to demonstrate this new feature improves finding quality".

Nobody can show a change without a count from before. A count that is defined after a change is built can be made
to fit it. So this deliverable fixes what is counted, on which samples, at which revision, and what "improved"
means. Its rules bind every change of behavior from the day they are approved. Its build, the scripts, the baseline
and the control for noise, comes before the first verdict for a language group, and not before the first change:
[the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09) says what each change needs of it and what its base is until then. It is how the
initiative proves its value, or shows that it has none for a language group.

A small example of what the measurement must tell apart. A record of a sample has two gaps:

```text
unknown_call_result   call result is not modeled: Number
unknown_call_result   call result is not modeled: db.findUser
```

A row for `Number` cannot bring this record out of Review, because a function of the project is also not read. A
count of "records that name `Number`" would promise a gain that no row can give. The census counts this record once,
in the bucket `mixed`, and outside the upper bound of what rows can reach.

### The gains that the owner expects, and the number for each

The owner's headline, 2026-12-28: "we need less 'review' and more vulnerable or protected". So the first number of
every judged page is **the decided share**: the records that are no longer in Review, of all records, for each
sample and each language ([D-4](#d-4--the-metrics-defined)). It counts only with the condition of part A of the
pass rule: a decided record must be right.

Each claim below gets one number at the baseline and at every judged checkpoint. They are defined in
[D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed), as B1 to B4: three that the owner named
first, and a fourth that the owner added on 2026-12-28. The owner's first purpose,
that no name of a library or a function is hard coded in a reader, has its own count in
[D-12](#d-12--the-centralization-metric).

| The claim | The number | Needs |
| --- | --- | --- |
| Wrongly Protected weaknesses are found | Known weaknesses whose record is Protected, and the records with the class "a repair" | A key; the judged scan for the status |
| Missed records are created, the model is asked about them, and it confirms the real ones | New records; of those, the ones that were sent to the model; of those, Confirmed; of those, at a known weakness | The judged scan and a key |
| Safe records leave Review | The records labelled safe that left Review for Protected, less the records labelled safe that entered Review | The judged scan and the labels |
| Weak records leave Review for a finding | The records labelled weak that left Review for a finding, less the records labelled weak that entered Review | The judged scan and the labels |

### What changes

| Part | What it is |
| --- | --- |
| The pass rule | One rule for the whole initiative, in two parts: "no harm", which every deliverable must show, and "improved", which is claimed for a language group ([D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed)). It is text of this contract |
| The protocol | The sample set, the metrics, the identity of a record, the baseline revision and the list of judged scans, fixed here. One digest that a test pins holds them |
| The names | A page made from the output of the one counter of names, the Go test `TestReaderNames` of contract 20. This contract builds no second counter ([D-12](#d-12--the-centralization-metric)) |
| The baseline | One scan without a model and one judged scan of each of the eight samples at the base of this branch, a repeat of three for the noise, and the decided share, with the counts in a tracked file |
| The census | A script that counts, for each unread callee that a gap names, the records in each status, whether the callee blocks the record, and the class of the callee |
| The complementary count | Protected records whose recorded flow names a function that this initiative will move into a row |
| The checkpoint | One procedure with two forms: the short one for a pull request of track 1, which shows equal output and the names, and the full one for a change of track 2, with its table of moved records and a judged scan |
| The sample fixtures | `TestDeclaredFactSamples` (**new**) with the first cases cut from samples, each with a synthetic twin |

**No status changes.** This deliverable changes no product code. Its only diff under `scan/` is one test file and one
fixture tree ([the checkpoints](implementation-plan.md#the-checkpoints)).

## 1. Required reading

- [Design principles](../../../standards/design-principles.md): the four principles and the five questions. They
  bind this change and its review.
- The plan, by section: [the goals](implementation-plan.md#the-goals-in-the-owners-words);
  [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second);
  [findings metrics](implementation-plan.md#findings-metrics), all its parts, with the fresh run of 2026-12-28;
  [centralization](implementation-plan.md#centralization) and
  [enforcement by a test](implementation-plan.md#enforcement-by-a-test-not-by-a-list);
  [S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures) with
  [the licences of the samples](implementation-plan.md#the-licences-of-the-samples);
  [the answered decisions](implementation-plan.md#answered); [the order of work](implementation-plan.md#the-order-of-work);
  [verification](implementation-plan.md#verification-and-review) and
  [what is not verified](implementation-plan.md#not-verified).
- [Contract 20, the names test](20-python-command-calls.md#d-6--the-names-test): what `TestReaderNames` fails on,
  what it prints and what it cannot see.
- [Answer keys](../../../evaluation/answer-keys.md): **only its table of applications and pins.** The builder opens
  no file that the table links ([D-8](#d-8--who-reads-a-key)).
- [The comparison of two builds](../../../../docs/contributing.md#verification), the paragraph on
  `TestCompareApplications`.

| Standard | What it governs here |
| --- | --- |
| [General detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes) | Fixtures are synthetic; a key is read last. The owner approved one exception on 2026-12-28 ([D-9](#d-9--the-sample-fixtures)) |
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
| The gaps that name a callee | `scan/internal/langjs/flow_calls.go` (`unknown_transfer`, `unknown_call_result`, `input_helper_unresolved`), `helper_resolution.go` and `function_claims.go` (`input_helper_unresolved`), `scan/internal/langphp/calls.go` and `call_methods.go` (`php_call_unresolved`), `scan/internal/langpy/calls.go` (`python_call_unresolved`) |
| A gap of such a kind that names no callee | `scan/internal/langjs/xss_cross_tier.go`, `scan/internal/langpy/guards.go` |
| The one counter of names | `TestReaderNames` and `TestDeclaredFactsCount`, both of [contract 20](20-python-command-calls.md#d-6--the-names-test) |
| The gaps that block a finding | The member `blocking_evidence` of a finding in a saved report |
| The form of a script of the evaluation and of its test | `.zazz/evaluation/score-code-scan.py`, `.zazz/evaluation/test_score_code_scan.py`. CI runs `python3 -B -m unittest discover -p 'test_*.py'` in that folder |

## 2. Invariants

1. **The protocol is fixed before the first verdict.** A change of behavior that is built before this contract
   follows its rules by hand ([the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09)). The samples and their pins, the metrics of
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
   key, no guide of a sample, no label and no scored result. One evaluator does: a separate agent on Opus that is
   used for nothing else. It reports totals only.
7. **A case proves a number, and its twin proves the rule.** No case stands without a synthetic twin with other names
   and another shape.
8. **No product code, no existing test, fixture or expectation is edited**
   ([the plan's verification](implementation-plan.md#verification-and-review)).
9. **One pass rule.** The plan and every later contract cite
   [D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed). None states a rule of its own.
10. **One counter of names.** It is `TestReaderNames`. This contract counts no name by a definition of its own.

## 3. Scope and review shape

**Review shape:** one pull request of its own
([the plan's table](implementation-plan.md#the-contracts-and-their-slices)). It is in no stack, and
[the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09) says which change needs it.

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary check | `stage` after its merge |
| --- | --- | --- | ---: | --- | --- | --- |
| 09 | `scan-declared-facts-09-findings-baseline` | [`stage`](implementation-plan.md#the-contracts-and-their-slices) | 11, and the fixtures | The plan and this contract are approved. For the names page: `TestReaderNames` is in the base ([D-12](#d-12--the-centralization-metric)) | The script gives the same bytes twice, and `TestDeclaredFactSamples` passes on the base | The baseline, the census and the first cases exist. No scan output changes |

| Path | | Reason |
| --- | --- | --- |
| `.zazz/evaluation/declared-facts-census.py` | New | The subcommands `count`, `compare`, `checkpoint` and `names` ([D-6](#d-6--the-census), [D-10](#d-10--the-checkpoint-procedure), [D-12](#d-12--the-centralization-metric)) |
| `.zazz/evaluation/test_declared_facts_census.py` | New | Its tests, with hand-made reports written in the test. CI runs it |
| `.zazz/evaluation/declared-facts/credit-names.json` | New | The names of [D-7](#d-7--the-complementary-count), each with the row of the plan or the contract that it comes from |
| `.zazz/evaluation/declared-facts/callee-classes.json` | New | The class of each callee at the top of the census, with its evidence ([D-6](#d-6--the-census)) |
| `.zazz/evaluation/declared-facts/baseline.json` | New | The counts of the baseline. Counts and digests only, no source text |
| `.zazz/evaluation/declared-facts-results.md` | New | The tracked page: the protocol in short, the baseline, the census, each later checkpoint |
| `scan/cli/declared_fact_samples_test.go` | New | `TestDeclaredFactSamples`, `TestDeclaredFactSampleTwins`, `TestDeclaredFactSampleCases` |
| `scan/testdata/declared-fact-samples/` | New, fixtures | The cases and their twins ([D-9](#d-9--the-sample-fixtures)) |
| `.zazz/standards/general-detection.md` | Modified | One sentence for the exception, as [D-9](#d-9--the-sample-fixtures) gives it |
| `docs/contributing.md` | Modified | Two lines: the checkpoint command, beside the comparison of two builds |
| This page, [`index.md`](index.md), [the root index](../../index.md) | Modified | State |

The diff touches these paths and nothing else. This contract counts 11. The fixtures are counted apart.

**Out of scope**

- Any row, any change of a reader, of the pipeline or of a saved field.
- Any counter of names, and any change of `TestReaderNames`. Contract 20 owns the test.
- Any change of `TestCompareApplications`, `score-code-scan.py` or an answer key.
- [The trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28).
- Choosing what a change of track 2 does. This deliverable ranks the callees. The later contracts choose.
- A replay of saved model answers. Every judged scan here is a fresh one.

## 4. Decisions

### D-1 — What is frozen, and what holds it

The protocol is these things: the sample pins of [D-2](#d-2--the-sample-set); the status groups, the table of callee
gaps and the record types that a callee fact cannot move, of [D-6](#d-6--the-census); the identity of a record of
[D-4](#d-4--the-metrics-defined); the list of judged scans of [D-3](#d-3--offline-and-judged); and the pass rule of
[D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed).

The script holds all but the pass rule as data in one place and prints one SHA-256 over them, the **protocol
digest** (**new**). Every output file carries it. `compare` refuses two files with different digests. The test
`test_declared_facts_census.py` holds the digest as a literal. So a later deliverable that changes a pin, a gap kind
or the identity edits an existing test, and that needs the owner's decision and the test change alert, by the rule
that the repository has already ([the plan's verification](implementation-plan.md#verification-and-review)).

The pass rule is text in this contract and on the results page. It is not in the digest and not in code, because
most of its rules need a person. It changes only by an edit of this contract that the owner approves, and the plan
cites it and does not repeat it.

**Settled before the freeze.** The owner decided on 2026-12-28 that `input_helper_unresolved` is a callee gap, and
approved the pass rule in its two parts ([the answered decisions](implementation-plan.md#answered)). The fourth gain
was added on the same day.

**Rejected:** a new rule in a standard. The pinned literal uses a rule that exists.

**What may grow without the owner:** entries of `callee-classes.json` for a callee that has none yet, and entries of
`credit-names.json` for a row that a later contract adds. A changed class of an existing entry is listed by `compare`
and needs the reviewer's reading of its evidence.

### D-2 — The sample set

The eight samples of [the plan](implementation-plan.md#the-samples), at the pins of
[answer keys](../../../evaluation/answer-keys.md). The licences were read under `docs/samples/` for this contract, and this table is
their one record. The owner approved the four samples marked
"Yes" on 2026-12-28.

| Group | Sample | Pin | Role | Licence of the source | A case may be cut? |
| --- | --- | --- | --- | --- | --- |
| JavaScript and TypeScript | Juice Shop | `f189f52` | Development | MIT (`docs/samples/juice-shop/UPSTREAM-LICENSE.txt`) | Yes |
| | vuln-nextjs | `aeae20a` | Development | MIT, the owner's own | Yes |
| | oss-oopssec-store | `2d530ef` | **Held out** | MIT | No. It is held out |
| PHP | DVWA | `a1978a2` | Development | GPL, version 3, as this repository | Yes |
| | vuln-symfony | `086f81f` | Development | **CC BY-NC-SA 4.0** of Secureaks (`docs/samples/vuln-symfony/metadata.json`) | No |
| Python | ThreatByte | `ede28f2` | Development | MIT (`docs/samples/ThreatByte/SOURCE-LICENSE.txt`) | Yes |
| | vuln-django-play-plus | `70ea299` | Development | No licence file. It extends `vuln_django_play`, which has none | No, until the owner says which files are ours |
| | vulnapp-python | `700c477` | **Held out** | Apache 2.0 | No. It is held out |

- **What "held out" means here, and what it does not.** A held-out sample is scanned and counted by the same
  scripts. What is kept from every builder is its detail: the per-callee list, the classes of its callees, and its
  moved records one by one. The tracked files and every pull request hold its totals, its buckets and its numbers of
  the pass rule only. The evaluator, who writes no row, classifies its callees and gives its moved records their
  class and reason ([D-8](#d-8--who-reads-a-key)). It is a rule of conduct, like the rule on keys: the files exist on
  the computer, and a builder does not open them.
- **It is not blind.** The first census named a few callees of vulnapp-python. Those names are known and are listed
  on the page as known before the freeze. No row may be justified by them.
- PHP has no held-out sample, and the results page says so.
- **The scanned folder.** The lead prepares one folder, `<SAMPLES>`, with one folder for each sample at its pin, in a
  clean state, and without the key files that live inside two of the checkouts ([D-8](#d-8--who-reads-a-key)). For
  vuln-django-play-plus the earlier runs scanned an export of the source (`SCANNED_SOURCE` in
  `.zazz/evaluation/write-sample-copies.py`): the lead uses the same export, and the page says what was scanned.
- **The sources exist.** The fresh run of 2026-12-28 ([D-3](#d-3--offline-and-judged)) kept an archive of each of
  the eight samples at its pin, and its list of commands. The lead makes `<SAMPLES>` from those archives.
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
accurate and identify more vulnerabilities". Judged scans with `gemini-decision-1` are approved for the baseline and
for each checkpoint. Another provider or model needs approval. The owner approved the list below on the same day
([the answered decisions](implementation-plan.md#answered)).

**The fresh run of 2026-12-28, and what it gives.** The lead ran one judged scan of each of the eight samples
before this contract ([the plan has its record](implementation-plan.md#the-fresh-run-of-2026-12-28)).

| The run already gives | This contract still has to build |
| --- | --- |
| The archives of the eight sources at their pins, and the list of commands | The scripts: `count`, `compare`, `checkpoint`, `names` |
| The requests of each sample, which are the expected numbers of the list below | The identity of a record and the pairing inside a group ([D-4](#d-4--the-metrics-defined)) |
| A first decided share for each sample, and the grouping of the Review records by what blocks them | The decided share as a counted and tested number, with its net form |
| One observation on noise: on every record whose request was unchanged, the answer was the same as in the saved report | The control: a repeat of three samples at one revision, in three units |
| Nothing for a key | The evaluator's baseline: the scores, the safe Review set, the labels |

**The run is not the baseline.** It was made before the protocol was frozen, with no offline pair, no line file and
no control. This contract takes its own baseline at its own base
([the plan](implementation-plan.md#the-fresh-run-of-2026-12-28)). The page compares the two, sample by sample.

**The list of judged scans.** The expected requests are those of the fresh run. They are estimates, not limits: a
scan judges every record that needs it.

| When | Samples | Expected requests |
| --- | --- | ---: |
| **The baseline,** at the base of this branch | All eight: Juice Shop 96, vuln-nextjs 168, oss-oopssec-store 30, DVWA 392, vuln-symfony 85, ThreatByte 62, vuln-django-play-plus 126, vulnapp-python 45 | 1,004 |
| **The control,** a second scan at the same revision | One sample of each group: vuln-nextjs 168, vuln-symfony 85, ThreatByte 62 | 315 |
| **A pull request of track 1** | None. Its offline output is equal, so every request is equal | 0 |
| **A change of track 2 that moves records** | One small scan: only the samples on which the offline table has a moved record | At most 1,004 |
| **A change of track 2 that moves no record** | None | 0 |

**The ceiling.** This deliverable sends about **1,319** requests. Each change of track 2 that moves records may send
at most 1,004, and is expected to send far fewer, because it moves records on one or two samples. So the ceiling of
the initiative is a formula: **1,319 + 1,004 × n,** where n is the number of changes of track 2 that move records.
The plan owns n and [states it in one place](implementation-plan.md#the-ordered-list). An item that the plan adds
raises n by one, and the ceiling of each change stays 1,004. The page keeps the running total. A scan that is not on
this list, or one that would pass the ceiling of its line, needs the owner again. The requests of
[the trial of 2026-12-28](21-package-evidence-in-requests.md#the-trial-of-2026-12-28) and the budget of a contract
that states its own are approved apart and are not in this list.

The page states the real number of each scan from its run manifest, beside the expected one, and says why when the
two differ by more than a tenth.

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

- At a checkpoint, a judged result counts for the deliverable **only on a record whose request changed or that is
  new**. The line files of `TestCompareApplications` hold the digest of each request without a model. This holds
  for every judged number of the pass rule: a status, a weakness that is found, a wrong finding.
- A changed status on a record with the same request digest is counted apart, as noise. It is in no number of the
  pass rule, for or against.
- The control states the noise for three samples in three units: records with another status, known rows with
  another detection, and Confirmed safe places that differ
  ([D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed)). The page prints it beside every total. It
  excuses nothing: the rule does not use totals.

**The saved judged reports** under `docs/samples/` are of the scanner at `676776b3d`. The census is also run on
them, free, as a **reference**, because the plan's census was made on them. They are not the baseline.

### D-4 — The metrics, defined

A **record** is one item of `uses` of a report, with the status of the item of `findings` that has its `use_id`.

**The identity of a record** between two builds is four values: the sample; the kind of the record; the file, start
line and start byte of its operation; and the kind, method and path or name of its entry. A line of
`applicationLines` holds them.

- **The ID of a record is no part of it.** An ID can change when a record gains evidence, so no pairing is by ID.
- **The sources are no part of it.** A record that gains or loses a source is the same record, and the sources are
  reported as a change of it. With the sources in the identity, a record whose value newly depends on a second
  request field would count as lost.
- **It is not unique.** In the saved reports many records share these four values: the reviewer counted 126 of 435
  in DVWA. So records with one identity form a **group**, and the pairing inside a group is fixed:
  1. A record at the head that equals a record before in every compared member is paired with it, and is unchanged.
  2. The rest are sorted on both sides by their sorted sources, then by their protection words, then by their
     status, and are paired in that order.
  3. What is left over on the side before is lost. What is left over at the head is new.
- A moved record from a group of more than one is marked "one of n", and the table lists all moved records of the
  group together, so that a reader sees when the pairing could be read another way.
- A loss and a gain in one group do not cancel out silently: the table shows the changed pair.

**The status groups.** **Protected** is `protected_for_claim`. **Review** is `needs_review` and `needs_evidence`,
which the [guide](../../../../docs/scan/interpreting-results.md) both shows as Review. **Confirmed** is
`confirmed_vulnerability` and `confirmed_data_exposure`. Every other status word is counted under its own name. A
word that the script does not know is listed, and `count --strict` fails on it.

**The decided share** is the owner's headline number. **Decided** is every record that is not in Review: Confirmed
vulnerability, Confirmed data exposure, Poor practice, Protected and Not applicable, as the guide groups them. The
share is decided, divided by all records. `count` gives it for each sample and for each language, and it is the
first line of every judged page, in two forms:

- **Over all records.** It is marked "holds the noise of the model", because it includes records whose request did
  not change.
- **Net, on changed requests.** Among the records whose request changed or that are new: those that went from Review
  to decided, less those that went from decided to Review. This is the form that a change is judged by.

A decided record counts toward the goal only when it is right: a wrong Protected, a wrong finding or a wrong Not
applicable is worse than a Review. Part A of [the pass rule](#d-5--the-pass-rule-the-gains-and-how-each-is-computed)
is that condition, and the evaluator reads each record that became decided. The language of a record is that of the
file with its operation, as `sourceLanguage` in `scan/cli/compare_applications_test.go` names it.

`count` writes, for each sample and for each record kind, which stands for the family:

| Metric | Definition |
| --- | --- |
| Records | The number of records |
| Statuses | Records by status word and by group, and the decided share |
| Protection | Records with at least one path whose `protection` is `unknown`; records with at least one path that is `raw`; and the paths by each protection word |
| Context | Paths by output context or operand, as the record names it |
| Guards and gaps | Records by guard kind, and records by gap kind. A record with two gaps of one kind counts once for that kind |
| Blockers | Records by the kind of each gap in `blocking_evidence` of the finding |
| What a Protected rests on | The saved reference of a record to its row, once the plan's contract for [what a Protected rests on](implementation-plan.md#what-a-protected-rests-on) has defined it. Until then the script writes "absent". It reads no member that does not exist |
| The census | [D-6](#d-6--the-census) |
| Name-credit candidates | [D-7](#d-7--the-complementary-count) |
| Requests | For a judged report: the records that were sent to the model, from the assessment of the record |

Where a path of a family is saved, the builder finds by reading `scan/internal/analysis` at the base, writes the
places into one table of the script, and tests each. A family whose record has no path is counted in the first two
rows only, and the output lists such families.

`compare` adds what needs two builds: **lost records**, **new records** and **moved records**, by the identity, and
`changed-requests.json`, the places of the records whose request changed or that are new.

### D-5 — The pass rule, the gains, and how each is computed

**This is the one pass rule of the initiative.** It is fixed here, before the baseline, and the plan cites it. It
has two parts, because two different things are claimed. **Part A, no harm,** is what every deliverable must show at
its own checkpoint, whatever it builds. **Part B, improved,** is what the initiative claims for a language group. A
deliverable can pass part A and improve nothing: a move of track 1 is meant to. A group can end as "not improved",
and the page then says so. The owner approved the two parts on 2026-12-28, and added the fourth gain.

Every judged number of this rule is taken **only from records whose request changed or that are new** at that
checkpoint ([D-3](#d-3--offline-and-judged)). A changed status on the same request is the model's noise. It is
counted and shown, and it is in no rule, for or against.

**Part A · No harm.** At every checkpoint, against the checkpoint before. All of A1 to A6 hold on each of the eight
samples, or the deliverable stops. For a pull request of track 1 the whole of part A is one check: the offline
output is equal, so no record moved, and A6.

| Rule | How it is counted | Who | Needs |
| --- | --- | --- | --- |
| **A1.** No record is lost | `compare` on the offline reports: zero lost records by the identity of [D-4](#d-4--the-metrics-defined). A loss that the contract of the deliverable lists as a class, and that the owner accepted with that contract, is shown and does not stop it | The builder | Offline |
| **A2.** No known weakness becomes Protected | Among the records whose request changed or that are new: none that is Protected now, offline or judged, lies at a known row of the key, unless it was Protected at that row before | The evaluator | A key |
| **A3.** Every moved record is explained and right | Every line of the table of [D-10](#d-10--the-checkpoint-procedure) has a class other than "not explained", the class is one that the contract of the deliverable lists, and the evaluator finds each line "away from Protected" and each line "toward Protected" right against the source | The builder, then the evaluator | The source |
| **A4.** No found weakness is lost and no wrong finding is added | Among the records whose request changed or that are new: no known row that such a record detected before is undetected now, and no such record is Confirmed at a safe place that was not Confirmed there before. Each exception is listed by its record and read by the evaluator | The evaluator | Judged, a key |
| **A5.** No safe record is pushed into Review without being counted | The evaluator labels every record that **entered** Review at this checkpoint: a record whose request changed or that is new, and whose judged status is in the group Review now and was not before. The page shows entered, left and net, by label | The evaluator | Judged |
| **A6.** No name of a row comes back into a reader | `TestReaderNames` passes: no string literal of a reader holds the whole name of a row, and no reader asks a table of another language ([D-12](#d-12--the-centralization-metric)). The count of quoted words that the test prints is shown before and after. It is no gate: a rise is listed and explained by the builder | The builder | Offline |

A5 is no gate on a number. It makes the cost visible: a withdrawal that is right by the rules can still send a safe
record to a person, and the owner sees how many.

**Part B · Improved.** Stated for each language group at the end of its first change of track 2, and again after
each later one ([the plan's checkpoints](implementation-plan.md#the-checkpoints)). A group is **improved** when part
A held at every checkpoint and at least one of B1 to B4 is above zero on one of its samples.

| Gain | The number, on records whose request changed or that are new | Above zero when |
| --- | --- | --- |
| **B1.** A wrongly Protected weakness is found | Records with the class "a repair" that left Protected and that the evaluator finds right. Of those, the ones at a known row of a key, and the ones that the model Confirmed | At least one such record that is right |
| **B2.** A missed record is created and confirmed | New records; of those, sent to the model; of those, Confirmed; of those, at a known row. A new record that is Confirmed at a safe place counts against A4 | At least one new record Confirmed at a known row or found real by the evaluator |
| **B3.** Safe records leave Review | **Net:** the records labelled safe that left Review for Protected, less the records labelled safe that entered Review (A5) | The net is above zero |
| **B4.** Weak records leave Review for a finding | **Net:** the records labelled weak that left Review for a Confirmed status or for Poor practice, less the records labelled weak that entered Review. It is the mirror of B3. A fact that a result keeps the structure of the request can help the model to confirm, and such a record is in none of B1 to B3 | The net is above zero |

- **The result for a group is one of three words:** "improved", "no harm, not improved", or "harmed", with the
  numbers of B1 to B4 and the net decided share beside it. **The honest expectation:** track 1 moves no record by
  design, so after it every group is "no harm, not improved". Every gain comes from track 2, and the plan expects
  [at most tens of records](implementation-plan.md#the-scale-said-plainly).
- **Centralization is stated beside it and is no part of "improved":** the names that left a reader, by
  [D-12](#d-12--the-centralization-metric). A deliverable can centralize names and improve no finding.
- **Two offline numbers** (the records that name an unread callee, and the records with a protection `unknown`) are
  reported and are no gate. It can fall although no finding got better, for example when a reader stops
  recording a gap. The page prints it with the funnel of [D-6](#d-6--the-census).
- **A held-out sample counts like any other.** The page marks it, because a gain there was not fitted.

**The two meanings of "false positive".** Both are reported, apart. The owner decided it on 2026-12-28.

| Meaning | How it is counted here |
| --- | --- |
| **A wrong finding:** a Confirmed record at a safe place | `false_positives` of `score-code-scan.py`, by the rules of the [scanner comparison](../../../../docs/scan/scanner-comparison.md). The total is shown for reference. The rule A4 uses only the places of records whose request changed or that are new |
| **A safe record that a person must still read:** a Review record at a safe place | The **safe Review set**. At the baseline the evaluator makes it: every Review record of a judged baseline report whose nearest row of the key is a safe one, and every Review record inside `upper_bound_for_rows` of [D-6](#d-6--the-census), read in the source and labelled safe, weak or unclear. At each checkpoint the evaluator adds the records that entered Review (A5), with the same labels. The page shows, for the label safe: entered, left and net (B3). For the label weak it shows the same three numbers (B4) |

- The hand labels at the baseline are bounded by the upper bound, because only those records can be moved by a row.
  The first census counted about 82 such records in Review on seven samples. That is an estimate of the work.
- The labels are the evaluator's. They stay outside the repository. A builder sees the counts.
- A record of the set that is labelled **weak** and that becomes Protected breaks A2.

**The scorer's inputs.** `score-code-scan.py` takes a folder of runs, a folder of sources, a places file and an
output file, and it reads `<application>/**/findings.json`.

- **Runs:** `$RUN/judged`, which holds `<sample>/findings.json` for each judged report
  ([D-10](#d-10--the-checkpoint-procedure)). For the offline part of A2, `$RUN/offline`.
- **Sources:** a second folder that the lead prepares for the evaluator alone, with the eight samples at their pins
  **and with** the two key files that `<SAMPLES>` lacks. No builder gets its path.
- **The places file:** the scorer stops on a Confirmed place that has no verdict. The evaluator reads each such place
  in the source and adds its verdict to a places file of its own, in the form of
  `.zazz/evaluation/code-scan-place-review-20261224.json`. It stays in the evaluator's folder.
- **The applications:** the scorer's default list has six. The evaluator names all eight.
- **Which places count:** `compare` writes `changed-requests.json`, the places of the records whose request changed
  or that are new. The evaluator takes the detected rows, the missed rows and the Confirmed places of the scorer's
  output at both ends, and keeps for A2, A4 and B1 to B4 only those at a listed place. It reports the totals too,
  marked "for reference, with noise".

**The noise, in the unit that it is shown in.** From the two baseline scans of each control sample the evaluator
states three numbers: records with another status, known rows with another detection, and Confirmed safe places
that differ. They stand beside every total. They excuse nothing in part A and prove nothing in part B, because both
parts count only records whose request changed. Five samples have no control, and for the same reason they need
none.

### D-6 — The census

`declared-facts-census.py count` (**new**) reads report files that it is given by path, plain or gzip. It opens no
other file but the two data files of this deliverable. It needs no source of a sample, no key and no network.

**Which gaps name an unread callee.** The five kinds of the table below. Four are those of the first census. The
fifth, by the owner's decision of 2026-12-28, is `input_helper_unresolved`: a call that receives the value before its use
and that the reader did not follow. Each has the start of the detail that the reader writes
before the name. The table is data of the script and a part of the
protocol.

| Gap kind | The detail starts with | Written in |
| --- | --- | --- |
| `unknown_call_result` | `call result is not modeled: ` | `scan/internal/langjs/flow_calls.go` |
| `unknown_transfer` | `call may transform or discard its arguments: ` | `scan/internal/langjs/flow_calls.go` |
| `php_call_unresolved` | `unmodeled return/content effect: ` and `unmodeled method effect: ` | `scan/internal/langphp/calls.go`, `call_methods.go` |
| `python_call_unresolved` | `unmodeled return/content effect: ` | `scan/internal/langpy/calls.go` |
| `input_helper_unresolved` | `Unresolved call receives a `, then the origin, then ` value before this operation: `; and `call receiving checked input lacks a definition: ` | `scan/internal/langjs/flow_calls.go`, `helper_resolution.go`, `function_claims.go` |

**One detail has the start and names no callee.** `scan/internal/langjs/xss_cross_tier.go` writes `unknown_transfer`
with `call may transform or discard its arguments: own API response field …`. The table holds this text as an
exception: such a gap is `(no callee)`. The Python reader writes `input_helper_unresolved` with a detail that names
nothing, and that is `(no callee)` too.

- **The callee** is the rest of the detail, with runs of white space made one space. Nothing else is changed: no
  lower case, no cut at a dot or a bracket. `path.normalize(req.path).replace` is one callee.
- **For `input_helper_unresolved` the callee is the text of the call as the reader wrote it,** which can hold its
  arguments. It is counted as it is, and an entry of the class file is for that text.
- **A gap of one of the five kinds with another detail** names no callee, such as "response object is not modeled".
  It is counted under `(no callee)` for its kind, so that nothing is dropped without a number.
- **The builder completes the table at the base** by one recorded search: every place under `scan/internal/lang*`
  that builds the detail of one of the five kinds. A place that the table lacks is added before the baseline is
  made, and the search is in the pull request. After the baseline the table is frozen.
- **Other gaps that name a call** are counted in a second section and never in a number of the pass rule:
  `operation_from_name`, `log_transform_unresolved`, `path_unrelated_helper_limit`, `helper_call_limit` and
  `recursive_helper`. They say that a call was known by its name only, or was not followed because of a limit.

**Where the gaps of a record are.** In the list `gaps` of the record. Two gaps with the same kind, detail and place
are one. The script also searches the rest of the record for a gap of the five kinds, and stops if it finds one
that the list lacks: the definition would then be wrong, and nobody should count around it.

**A callee blocks a record** when a gap that names it is in `blocking_evidence` of the finding. The scanner lists
there what keeps the finding from a result. On a report without a model the list says what the scanner's own rules
found; on a judged report, what was still open after the answer.

**That list is an upper bound.** The review of the plan found that the report puts every gap of a record under
"blocking evidence" when the policy recorded no blocking gap (`scan/internal/report/p5_explain.go`), and that this
holds for 29 of the 33 records that the first census counted as blocked
([the plan](implementation-plan.md#the-gap-census)). So the builder reads that code at the base. If a saved finding
lets the script tell a gap that the policy stopped on from a gap that is only listed, `blocks`, `sole_blocker` and
`rank` count the first kind, and a second column counts the listed ones. If it does not, the three numbers are
printed as "listed, an upper bound", and the page says so above every ranking.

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
| For each callee: `rank` | Its movable Review records on which it is a blocker. The contracts of track 2 read their candidates from this order |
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
- For a held-out sample the evaluator classifies, by the same rule. Its entries go to the evaluator's folder
  ([D-11](#d-11--where-the-results-live)), and the builder runs `count` with that file only to get the totals.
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

`credit-names.json` (**new**) lists the names whose credit a change of track 2 checks, binds by its origin or withdraws:
the names of [the plan's roadmap and ordered list](implementation-plan.md#track-1--the-roadmap), and the seven Twig names,
the two Encore names and the 33 PHP builtins of the first plan's contracts 05, 06 and 08, which are not in the tree and can
be read in git at `75f739b9a` under `.zazz/specifications/initiatives/scan-declared-facts/`. Each entry has the name, the language group, the package or the word `language`, the
item of the plan, and the place in the plan or the contract that it was taken from. No name comes from a key or from a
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
a guide to where the withdrawals can land, not a promise. Once a record saves the row that its Protected rests on,
that reference gives the exact number for a name that is a row, and every checkpoint shows both.

**The packages behind the names.** For each sample and each package of `credit-names.json` that its manifest
declares, the page has one line: declared with an exact version or with a range, and the version in the lock file or
"not locked". The builder makes it by hand with recorded commands. The candidates of a package without a locked version are the records that
[the rule on crediting](implementation-plan.md#the-rule-on-crediting) can cost.

### D-8 — Who reads a key

The rule is the repository's: a key stays away from anyone who builds or repairs, and only a separate evaluator
reads it ([project preferences](../../../standards/project-preferences.md#evaluation),
[keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate),
[general detection](../../../standards/general-detection.md#general-patterns-not-sample-fixes),
[the plan](implementation-plan.md#who-reads-a-key)).

| Role | Model | Writes | May open |
| --- | --- | --- | --- |
| The builder of 09 | Opus | The scripts, their tests, the data files, the cases, the twins, the page | The source and the reports of the development samples, and the census. Of a held-out sample only the totals |
| A builder of a later pull request | Opus | Rows, changes of a reader, its own case | The same |
| The evaluator | Opus, a separate agent that is used for nothing else: it writes no row, no fixture and no script. The lead starts a clean one for each judged checkpoint. The owner approved it on 2026-12-28 | The numbers of A2, A4, A5 and B1 to B4, the labels, a verdict for each record of A3, and for a held-out sample the classes of its callees and of its moved records | The keys, the guides, the scored results, every report, the source of all eight samples |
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
- outside: the folder of withheld keys under `_test-findings/`, the evaluator's folder, the evaluator's folder of
  sources, and for a held-out sample its reports, its line files and its part of `checkpoint.md`. The script writes
  the held-out detail into a folder of its own, `$RUN/held-out/`, so that the rule is easy to keep.

**What the evaluator gives back: totals only.** For each sample the numbers of A2, A4, A5 and B1 to B4. The one
thing that is not a total rests on no key and no label: for each moved record that the builder listed under A3,
"right" or "not right" with one sentence from the source. For a held-out sample, the counts of its moved records by
class. It gives no row of a key, no identifier
of a row, no label of a single record and no place of a weakness that a builder did not already list.

**An agent that opened a key by mistake** says so, stops, and is replaced by a clean agent
([keep evaluation separate](../../../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate)).

**`expected.json` holds no label of a key.** It is what the scanner wrote. Nothing in a case says "weak" or "safe".

### D-9 — The sample fixtures

[S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures) gives the rule, after the owner's words:
"we can also include samples from our sample apps in the integration-regression tests for the solution". This
contract builds the layout, the test and the first cases.

**The owner decided it on 2026-12-28:** "yes, approve those four with the exception and we can make our own tests
and fixtures to cover expected behaviour.. the sample apps is just a starting point". So:

- A case may be cut from Juice Shop, ThreatByte, vuln-nextjs and DVWA, and from no other sample.
  oss-oopssec-store and vulnapp-python stay held out.
- **The project's own tests and fixtures, written for the behavior that is expected, are the main coverage** of
  every change. A case cut from a sample is a starting point beside them, and never the only proof.
- A pull request of track 1 adds no case. A change of track 2 may add or update one small case.
- `general-detection.md` gets one sentence after "Fixtures are synthetic.":

```text
One exception: a marked regression case cut from a sample, under `scan/testdata/declared-fact-samples/`, with its
licence, its pinned revision and a synthetic twin
([declared facts 09](../specifications/initiatives/scan-declared-facts/09-findings-baseline.md#d-9--the-sample-fixtures)).
```

The owner approved the exception. The words of the sentence are reviewed with this pull request.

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

**Which cases 09 adds.** One for each language group, at most three. The choice is by a rule, so that it does
not rest on anybody's first numbers:

1. Take the census of the **judged** baseline for the development samples of the group from which
   [D-2](#d-2--the-sample-set) allows a case. A callee blocks a record only after the model has answered, so the
   rank is that of the judged report. The cases are therefore cut after the judged baseline.
2. Take the callee with the highest `rank` whose class is `builtin_or_stdlib`, `library` or `framework_or_orm`. If
   no callee of the group has a rank above zero, take the name of `credit-names.json` with the most name-credit
   candidates. On a tie, the first by the bytes of the name. On the saved reports of `676776b3d` no callee of DVWA,
   vuln-symfony or ThreatByte has a rank, so this second rule probably decides for PHP and for Python.
3. Cut the route with the most of its records.

For PHP the one sample that may be copied is DVWA. A group for which the rule finds no callee and no candidate gets
no case here, and the first change of track 2 in that language adds it.

**What is cut, and how large.** The file or the route in which the name occurs, the files that the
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
kinds, the gaps with kind, detail and place, and the saved reference to a row where a record has one. The status is
there because a record that leaves Review is the owner's goal.
No judged status is in the file: the test runs without a model.

**Before and after.** 09 writes the files at the base. A later change of track 2 runs the flag for its case, and the
diff of `expected.json` is its list of moved records
([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)). That edit is the purpose of the file,
and the pull request states it. A record that disappears from an `expected.json` stops that change.

**The twin.** Each case has one, written by the builder, in the same language:

- **Other names.** No identifier, route, file name or text of the sample, apart from the unread callee itself and
  the words of the language. `TestDeclaredFactSampleCases` searches each twin for the identifiers of its case.
- **Another shape.** The callee is reached in another ordinary way than in the case, and the case file of the twin
  says which: for example the result in a variable where the case uses it inline, the call in a helper of another
  file where the case has it in the handler, or another kind of entry.
- **The same facts.** `TestDeclaredFactSampleTwins` compares the subjects of the case and of the twin by one
  **projection**: the kind of the record, the protection and the context or operand of each path, the guard kinds,
  the gap kinds with the callee that a gap names, the saved reference to a row where a record has one, and the status. Places,
  entries and evidence texts are left out, because they hold the names.

So a later change must move the case and the twin in the same way. A rule that moves the case and not the twin
was fitted to the sample, and the test fails. The twin is not the general proof of a change: the tests and fixtures
that each pull request writes for the expected behavior are. It is the guard that a sample case cannot pass alone.

**Licence.** Each sample folder has the licence file of its source, and the case file names the revision. Only the
samples that [D-2](#d-2--the-sample-set) marks "Yes" are copied. The test refuses a case whose SPDX name is not on
its list of allowed licences, which holds what the owner allowed.

### D-10 — The checkpoint procedure

It has two forms, as [the plan's checkpoints](implementation-plan.md#the-checkpoints) have.

| | A pull request of track 1 | A change of track 2 |
| --- | --- | --- |
| What it must show | Nothing moved, and the names | Each record that moved, and that it is right |
| Offline | `TestCompareApplications` with `ZAZZLES_COMPARE_EQUAL=1` against the lines of the commit before: any difference fails | The offline `checkpoint`, with its table of moved records |
| Names | `TestReaderNames` passes, with its printed lines and its word file before and after ([D-12](#d-12--the-centralization-metric)) | The same |
| Judged | **None.** An equal offline output sends equal requests | One small scan of the samples with a moved record, with the decided share first |
| Evaluator | None | Part A, and part B at the end of a language's first change |
| Needs this contract built? | No | For the commands and the page below, yes. Until then: [the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09) |

**The commands of the short form.** They are all of it. None is a script of this contract.

```sh
ZAZZLES_COMPARE_APPS="$SAMPLES" ZAZZLES_COMPARE_OUT="$RUN/lines.txt" ZAZZLES_COMPARE_WITH="$BEFORE/lines.txt" \
  ZAZZLES_COMPARE_EQUAL=1 go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
ZAZZLES_READER_WORDS="$RUN/reader-words.txt" \
  go test ./scan/cli -run 'TestReaderNames$' -count=1 -v > "$RUN/reader-names.txt"
go test ./scan/internal/analysispacks -run 'TestDeclaredFactsCount$' -count=1
```

The pull request shows that the first command passed, the printed lines of the second before and after, and the
names that left, from the two word files. Once this contract is built, `names` makes that table
([D-12](#d-12--the-centralization-metric)). Until then `diff` of the two word files does.

**The commands of the full form.**

```sh
go build -o "$RUN/scan" ./scan/cmd/scan
python3 .zazz/evaluation/declared-facts-census.py checkpoint \
  --scan "$RUN/scan" --samples "$SAMPLES" --out "$RUN" --before "$BEFORE" --name <deliverable>
ZAZZLES_COMPARE_APPS="$SAMPLES" ZAZZLES_COMPARE_OUT="$RUN/lines.txt" ZAZZLES_COMPARE_WITH="$BEFORE/lines.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
go test ./scan/cli -run 'TestDeclaredFactSample' -count=1
python3 .zazz/evaluation/declared-facts-census.py checkpoint --judged \
  --scan "$RUN/scan" --samples "$SAMPLES" --out "$RUN" --before "$BEFORE" --name <deliverable>
ZAZZLES_READER_WORDS="$RUN/reader-words.txt" \
  go test ./scan/cli -run 'TestReaderNames$' -count=1 -v > "$RUN/reader-names.txt"
go test ./scan/internal/analysispacks -run 'TestDeclaredFactsCount$' -count=1
python3 .zazz/evaluation/declared-facts-census.py names "$BEFORE" "$RUN" --moved "$RUN/moved-names.txt"
```

- `$RUN` is a new folder under `<container>/_test-findings/declared-facts/<deliverable>/`. `$BEFORE` is the folder of
  the checkpoint before: for the first change after this contract, the baseline. The three paths are absolute.
- **The first `checkpoint`** scans each sample of `$SAMPLES` without a model, from that folder and by its relative
  name, runs `count`, and runs `compare` against `$BEFORE`. It stops when a sample of the protocol is missing,
  unless `--not-measured <sample>` names it.
- **`TestCompareApplications` fails by design when a record changed,** because a line holds the digest of its
  record. That is expected here. `compare` reads both line files and pairs each line that is gone with a new line of
  the same identity. A gone line without a pair is a lost record. A pair with another request digest is a record
  whose request changed.
- **`checkpoint --judged`** runs after the offline part, by the list and the rules of
  [D-3](#d-3--offline-and-judged): after the baseline only for the samples with a moved record, and it prints
  the samples and the expected requests before it starts. It then runs `count` and `compare` on the judged reports,
  and splits every changed status by "request changed or new" and "same request".

- **The three commands on names** need no sample and no scan. The two tests are the gate. `TestDeclaredFactsCount`
  prints nothing when it passes. `names` reads the printed lines and the word file of `TestReaderNames` in both
  folders and makes the table ([D-12](#d-12--the-centralization-metric)).

**The output.** In `$RUN`: `offline/<sample>/findings.json`; when judged, `judged/<sample>/findings.json` with its
run manifest beside it; `counts.json`; `lines.txt`; `changed-requests.json`; `checkpoint.md`; and `held-out/`, with
the same files for the held-out samples, which no builder opens. The two report folders have the layout that
`score-code-scan.py` reads, so the evaluator points it at `judged/` and cannot take the offline file by mistake. The builder copies `counts.json` to
`.zazz/evaluation/declared-facts/<deliverable>.json` and the tables of `checkpoint.md` into the results page and
into the pull request. For a held-out sample the tracked copy has totals only.

**The table for the pull request.** One line for each record that moved, on any development sample and in any case.
For a held-out sample the pull request has one line of totals by direction and, from the evaluator, by class. A
record moved when its offline status, a protection, a context, a guard kind, a source, a named callee, a blocker or
its saved reference to a row differs, when its judged status differs and its request changed, or when it is new or lost.

| Column | Filled by | Values |
| --- | --- | --- |
| Sample, kind, file and line, entry | The script | |
| What changed | The script | The member, with "before → after". The judged status in a column of its own |
| Direction | The script | `toward Protected`: a status enters the group Protected, or a path leaves `unknown` or `raw` for a credit. `away from Protected`: the reverse. `new record`. `lost record`. `other`: anything else |
| Class | The builder | `a credit with proof`, `a repair`, `the request shows evidence`, `the price of the rule`, `a new record`, `no change of meaning`, or `not explained` |
| Reason | The builder | The row and its check, or the declaration or the import that hides the name, or the missing lock entry |
| Toward the owner's goal? | By the class | See below |

| Class | Means | Toward the goal? |
| --- | --- | --- |
| A credit with proof | A checked row gives a field its credit | **Yes,** a safe record can leave Review. The evaluator checks it against A2 and the safe Review set |
| A repair | A credit was wrong and is withdrawn | **Yes,** a weakness is no longer hidden. The evaluator checks it under A3 |
| The request shows evidence | The scanner gives no credit. The request to the model gains evidence that the scanner established, such as the import and the exact version of a package ([contract 21](21-package-evidence-in-requests.md)), and the model decides | **Yes,** when the record leaves Review and the evaluator finds its new status right: toward Protected it counts for B3, toward a finding for B4. **Neither** when the status stays |
| A new record | An operation that was missed is recorded, and the model is asked about it | **Yes,** if the model confirms it at a real weakness. The judged column and the evaluator say so |
| The price of the rule | A credit that was right loses its proof: no lock file, a version outside the range, a polyfill | **No. A cost.** It is counted and shown to the owner |
| No change of meaning | A reference to a row appears, or a text differs, and no status or protection moves | Neither |
| Not explained | The builder cannot say why | **The deliverable stops** |

A contract that needs a class that this table lacks adds it here, by an edit of this contract. It does not define
one of its own.

**The decided share,** first on a judged page: for each sample and each language, over all records and net on
changed requests ([D-4](#d-4--the-metrics-defined)).

**The table of names,** below the records: for each reader package, the words and places that `TestReaderNames`
printed before and after, and the words that are new and that are gone, from the two word files; the result of the
check on moved names; the rows of each table, copied from the numbers that `TestDeclaredFactsCount` holds in its
source at both commits; and the lines of the file of other meanings.

**The lines of the pass rule,** last: A1 to A6, each with "holds" or the records that break it, and after the
evaluator's work B1 to B4 for each group.

Below the table of records, for each sample: toward the goal, a cost, neither, and lost. Then the two offline numbers of [D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed), and the
funnel of [D-6](#d-6--the-census) against the baseline, the judged statuses by group against the baseline with the
noise of the control, and the requests that were sent. A lost record stops the deliverable, unless its contract
lists that loss as a class that the owner accepted (A1).

**Expected and found.** A contract that names the records that it moves compares its list with this table. A record
in the table that the contract did not expect is a halt of that contract.

### D-11 — Where the results live

| What | Where | Tracked? |
| --- | --- | --- |
| The protocol in short, the baseline, the census, the candidates, the package lines, each checkpoint | `.zazz/evaluation/declared-facts-results.md` (**new**) | Yes |
| The counts of the baseline and of each checkpoint | `.zazz/evaluation/declared-facts/baseline.json`, then one file for each change of track 2, named after its branch | Yes. Counts, callee names of development samples, digests. No source text |
| The names in the readers | A section of the results page, made by `names` from the printed lines and the word file of `TestReaderNames`, with the rows copied from the source of `TestDeclaredFactsCount`. No file of counts is tracked | The page is. The output files are not |
| The reports with and without a model, the run manifests, the line files, `checkpoint.md`, the per-callee list and the classes of a held-out sample | `<container>/_test-findings/declared-facts/` | No ([run artifacts](../../../standards/run-artifacts.md)). The page names the folder and the SHA-256 of each report |
| The evaluator's files: the scores, the places file, the labels, the safe Review set, the classes of held-out callees | `_test-findings/declared-facts/evaluator/<checkpoint>/` | No. A builder does not open it |
| The evaluator's sources: the eight samples with their key files | A folder that the lead names to the evaluator alone | No |

**The baseline revision** is the commit of the base of this branch. The page records it, and the last commit below
it that changed a file under `scan/`. The diff of this branch under `scan/` is the test file and the fixture tree
only, and a criterion checks that. So the scanner of the baseline is the scanner of `stage`.

**If the folder outside is lost,** the offline baseline is made again by checking out the baseline revision and
running the checkpoint without `--before`. Its counts must equal `baseline.json` byte for byte. A judged report
cannot be made again with the same answers, so the lead keeps that folder until the initiative ends.

**The first table of the page** is for the owner. It leads with **the decided share** for each sample and each
language, at the baseline and at the last judged checkpoint, over all records and net on changed requests, beside
the numbers of the fresh run of 2026-12-28. Then the names: for each reader package, the rows of its tables and the
words and places that the test printed, at the first commit that has the test and at the last checkpoint. Then, for
each language group: the word of part B with B1 to B4, part A with its exceptions, the two meanings of false
positive with entered, left and net, the costs so far and the requests that were sent, each marked "offline" or
"judged". One more table compares the baseline census with the plan's numbers. A difference is listed with its cause: another scanner revision, a judged report against an offline one,
or another definition. Neither is taken as right without the comparison.

### D-12 — The centralization metric

The owner's purpose, 2026-12-28: "the idea was to centralize 'names' for functions and libraries in the Go data
structure instead of scattered through the code", and "I also do not want any library or function names hard
coded". So every page of this contract shows, beside the findings, how the names stand.

**There is one counter of names, and this contract does not build it.** The owner decided it on 2026-12-28: "yes
automatic test option A" ([the plan](implementation-plan.md#enforcement-by-a-test-not-by-a-list)). The counter is the
Go test `TestReaderNames`, which [contract 20](20-python-command-calls.md#d-6--the-names-test) builds. This contract
makes a page from the output of that test. It holds no definition of a name, no list of words and no file of counts.

**What the two tests do** is stated once, in [contract 20](20-python-command-calls.md#d-6--the-names-test). This contract reads three things of them, and stops when
one has another form:

- the lines that `TestReaderNames` prints with `-v`, one for each reader package: `<package>: <n> words at <m> places`;
- the word file that it writes when `ZAZZLES_READER_WORDS` names an absolute path: one line `package<TAB>word` for
  each counted word;
- the rows by table, which no output holds when `TestDeclaredFactsCount` passes. The builder copies them from the
  source of that test.

**The three numbers of the names page, where each comes from, and what it decides.**

| Number | Source | Decides |
| --- | --- | --- |
| **C1 · Rows** | The numbers by table in the source of `TestDeclaredFactsCount`, at a commit where the test passes. The builder copies them from `scan/internal/analysispacks/declared_facts_test.go` at both commits. No output of a test holds them | The rows line of the names table. Criterion 43 |
| **C2 · Row names still in a reader** | A passing `TestReaderNames`, with the listed places of other meanings, which the page counts. [What the test cannot see](20-python-command-calls.md#what-the-names-test-cannot-see) is left to the search of each contract of track 1 and to the reviewer | A6 of the pass rule |
| **C3 · Quoted words** | The printed line of each reader, and the word file | The words and places of the names table, and the words that are new and gone. Criteria 41 and 42. It is for the trend and fails nothing, and it is no count of library names |

**What this contract builds.** One subcommand, `declared-facts-census.py names <before> <after>` (**new**). Each
argument is a folder that holds `reader-names.txt`, the printed output of `TestReaderNames`, and `reader-words.txt`,
its word file. It counts nothing itself.

- **The table.** For each reader package: the words and places before and after, from the printed lines; and the
  words that are new and the words that are gone, from the two word files. Whether the test passed in each output.
- **The check on moved names: "nothing new is unverified".** With `--moved <file>`, which holds one line for each
  name that the pull request says it moved into a row, with its package. For each name it says one of three things.
  **Moved:** the word file of the base has it for that package, and the word file of the head does not.
  **Still quoted:** the head has it. `TestReaderNames` then passes only through a line of other meanings, and the
  table shows that line. **New:** the base does not have it, so the row did not come out of the reader. A new row
  is no move without a change of behavior: the pull request must say that the row is checked, or the reviewer
  stops it. The rows as built have no status, so the script lists the new names and does not judge them.
- **Its limit.** The word file holds a name only in the forms that the collector takes. A name that stood in a
  pattern or in parts at the base is reported as new, and the builder explains it.
- It stops when a line of one of the five reader packages is missing, when a printed line has another form than
  `<package>: <n> words at <m> places`, or when a line of a word file is not a package, a tab and a word. So a
  change of what the test gives is seen at once and is repaired here, not guessed around.
- It never turns a rise of C3 into a failure. How names in readers are enforced is
  [in the plan](implementation-plan.md#enforcement-by-an-analyzer).
- A failed test in either output is copied into the table as failed. The gate is the test in CI, not this script.

**The baseline of the names.** The first line of the names section is the first commit that has the test. Before
the first slice of track 1 no test existed. The page takes the numbers before the first slice from
[contract 20](20-python-command-calls.md#d-6--the-names-test), and says "not counted" where it states none. This contract does not count the base a
second time.

**The older count.** The [inventory](../../../evaluation/unread-code-facts-inventory.md) counted names once, at
`f726a044b`: 1,849 occurrences of the nine kinds at 390 places. Its script is not tracked and its kinds were given by
hand. The page shows it beside C3 as the older reading, with the note that the two count different things. Both
leave out the words of the grammars. The inventory also left out the scanner's own kinds, gap codes and evidence
words and gave each site a kind. The test's count does neither, and it counts a word once for a package.

**What the names section needs.** `TestReaderNames` in the base of this branch. If it is not there when the
section is made, the subcommand and its test are built here, and the section is added by the first pull request
that has both.

### The five questions

1. **Which pattern?** A change claims to improve findings, and the claim can only be checked against a count that
   was fixed before the change.
2. **Which rule, and three cases?** Count each record once by what it saves, compare two builds by the identity of a
   record, count a judged status only where the request changed, and let a person outside the build say what is
   right. A record with one gap for a builtin that blocks it; a record with a gap for a builtin and one for a
   function of the project; a Protected record whose flow names a builtin and that has no gap at all.
3. **Every language?** Yes. The script reads the saved report, which has one form for every language. The classes
   and their rule name no language. The cases live in one tree with one test.
   **This deliverable adds no conditional on a language in shared code.** The table of callee gaps names five kinds,
   of which one belongs to the PHP reader and one to the Python reader. It is a registration of data with one rule,
   justified here once: each reader chose its own word for the same gap before this initiative, and renaming them is
   a change of a saved word that this deliverable must not make.
4. **The simplest version?** The first script of the planning: count callee names in gaps. It counts a record once for each
   callee, cannot say which records a row can reach, and sees no credit that is withdrawn. The verification showed
   what that costs: its first ranking put a builtin on top that blocks almost no record in Review. The version here
   adds the buckets, the blockers and the candidates, and nothing that guesses. For the names the simplest version
   is the one taken: no second counter.
5. **How does it fail, and who sees it?** A report with a new form: the script stops on a record without a status,
   on a status word that it does not know under `--strict`, and on a callee gap outside the list of the record. A
   gap kind that a reader adds later: it is not in the frozen table, and the page says that the table is of the
   base. A wrong class: the reviewer reads the evidence of each entry. A judged difference that is noise: the
   control and the request digest show it. A sample that was fitted: the twin fails, and the held-out sample shows
   no gain.

## 5. Agent implementation rules

Check the owner’s permissions for this session before starting. These instructions
grant no access to additional checkouts, downloads, samples or model calls.

- Follow [the session and base rules](implementation-plan.md#the-contracts-and-their-slices).
  Verify the assigned checkout, branch and pinned `stage` commit before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- **Judged scans:** only the scans of the list of [D-3](#d-3--offline-and-judged), which the owner approved, only on
  the lead's word for each, only through `checkpoint --judged`. Never print or save the key. Never start a
  stopped scan again without the lead.
- No download: a missing sample is the lead's to get, under [the plan's download rule](implementation-plan.md#the-download-rule).
- Never open a file of [D-8](#d-8--who-reads-a-key). Scan only the folder `<SAMPLES>` that the lead prepared.
- Copy no line of a sample that [D-2](#d-2--the-sample-set) does not mark "Yes".
- A subagent gets an explicit model, and its description starts with the model. The report lists each one. No Fable
  subagent.
- Record phases, deviations and evidence in the run log.

**Halt and ask the lead when**

- a sample of the protocol cannot be prepared at its pin, or its folder holds a key file;
- two runs of the scan without a model, or of the script, differ on one build;
- a judged scan stops, or sends more than twice its expected requests, or the total would pass the ceiling of
  [D-3](#d-3--offline-and-judged);
- `TestReaderNames` prints another form of line than [D-12](#d-12--the-centralization-metric) names;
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
7. **Only the five kinds.** A gap without a callee of each of the five kinds is counted under `(no callee)`, and a
   gap of another kind with the same detail is not counted. The detail "own API response field …" of
   `unknown_transfer` is `(no callee)`. Both starts of `input_helper_unresolved` give the text of the call.
   `test_only_the_five_kinds_name_a_callee`.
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
    no new one. A record that gains a source is one moved record, not a lost and a new one. In a group of three
    records of one identity, one unchanged, one with another status and one gone, the result is one unchanged, one
    moved and marked "one of 3", and one lost; and it is the same with the records in another order in the file.
    `test_compare_pairs_by_identity`, `test_compare_pairs_inside_a_group_in_a_fixed_order`.
14. **The direction.** `unknown` to a credit is `toward Protected`; a credit to `unknown` is `away from Protected`; a
    changed evidence text alone is `other`. `test_compare_names_the_direction`.
15. **The line files.** A gone line and a new line of one identity are paired, and the pair says whether the request
    digest changed. A line with another number of fields than `TestCompareApplications` writes stops the script.
    `test_compare_reads_line_files`.
16. **Noise is counted apart.** A judged status that differs on a record with the same request digest is in the
    count "same request" and in no line of the table. With another digest it is a line, and its place is in
    `changed-requests.json`, as is the place of a new record. `test_a_judged_change_needs_a_changed_request`.
17. **The protocol digest.** The test holds the digest as a literal. `compare` refuses two files with different
    digests. `test_protocol_digest_is_pinned`.
18. **The judge.** With a stub in place of the scanner: `checkpoint` passes no `--judge`. `checkpoint --judged`
    passes exactly `--judge gemini --judge-model gemini-decision-1`, refuses another provider or model, puts no key
    into an argument or an output, and at a checkpoint with `--before` scans only the samples with a moved record.
    `test_checkpoint_judges_only_as_listed`.
19. **Held out.** The tracked output and `checkpoint.md` have for a held-out sample its totals, buckets and funnel,
    no callee name and no line of a single record. Its detail is written under `held-out/` only.
    `test_held_out_sample_has_totals_only`.

**The baseline and the census**

20. **The offline baseline is made.** Each of the eight samples is scanned without a model at the baseline revision,
    or is listed as not measured with its reason. `baseline.json` holds the metrics of
    [D-4](#d-4--the-metrics-defined), the census, the candidates, the protocol digest, each pin and the SHA-256 of
    each report.
21. **Twice.** The offline checkpoint is run twice at the baseline. `counts.json` is equal byte for byte. If a
    report differs between the two runs, the builder stops.
22. **The judged baseline is made.** The eight scans and the three control scans of [D-3](#d-3--offline-and-judged)
    are run once each. The page has, for each, the requests that were sent beside the expected number, the decided
    share, the statuses by group, the census with blockers, the noise of the control, and the comparison with the
    fresh run of 2026-12-28. A scan that
    was not run is listed with its reason.
23. **The table of callee gaps is complete at the base.** The recorded search of [D-6](#d-6--the-census) is in the
    pull request, with each place in the table or left out with a reason.
24. **The record types.** For each of the three types that a callee fact cannot move, the pull request names the
    place in the code that decides its status.
25. **The classes.** The builder classified no callee of a held-out sample. `count --strict` passes on the development samples, on the offline and on the judged reports.
    Each entry has its evidence. The pull request states the number of entries by class.
26. **The ranking.** The page lists, for each development sample, the callees by `rank` on the judged baseline, with
    class, `blocks` and `sole_blocker`, and with the words "listed, an upper bound" where [D-6](#d-6--the-census)
    asks for them. It is the list that the contracts of track 2 choose from.
27. **The reference census** on the saved judged reports of `docs/samples/` is on the page, with the comparison to
    the plan's numbers, each difference with its cause.
28. **The package lines** of [D-7](#d-7--the-complementary-count) are on the page, with their commands.
29. **The page** has the owner's first table, which leads with the decided share, the sentences on what the census cannot see, the limits of the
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
    the false positives of the first meaning, from the judged baseline; the known weaknesses whose record is
    Protected, offline and judged; the size of the safe Review set with the number of hand labels by verdict; and
    the noise of the control in its three units. Nothing else of a key or a label is on the page. The scorer was
    run on `judged/` with the evaluator's sources and its own places file.

**The decided share, the fourth gain and the names**

38. **The decided share.** On a report with one record of each status word, decided is every record that is not
    `needs_review` or `needs_evidence`, and the share is that number divided by all records, for the sample and for
    each language. `test_decided_share_counts_every_status_that_is_not_review`.
39. **The net share.** Of three records that went from Review to a decided status, one with an unchanged request,
    and one record that went from decided to Review with a changed request, the net is 1.
    `test_net_decided_share_counts_changed_requests_only`.
40. **The fourth gain has its input.** `compare` lists, among the records whose request changed or that are new,
    each that left Review for a Confirmed status or for Poor practice, and each that entered Review, apart from the
    ones that left for Protected. `test_compare_splits_review_exits_by_where_they_went`. The labels that make B3
    and B4 of these lists are the evaluator's.
41. **The names table reads what the test gives and counts nothing.** From two folders, each with a printed output
    and a word file that the test writes in the form of [D-12](#d-12--the-centralization-metric), it gives for each
    reader package the words and places before and after, and the words that are new and gone. A missing package
    line, a printed line of another form or a malformed line of a word file stops it. A higher count is shown and
    does not fail. A failed test is shown as failed. `test_names_table_reads_the_test_output`.
42. **The check on moved names.** A name that the base word file has for its package and the head lacks is "moved".
    One that the head still has is "still quoted". One that the base lacks is "new", and the table lists it.
    `test_moved_names_are_checked_against_the_word_file_of_the_base`.
43. **The names section,** where the test is in the base ([D-12](#d-12--the-centralization-metric)): the page has
    the printed lines of `TestReaderNames` at the baseline revision, the SHA-256 of its word file, and the rows by
    table as the source of `TestDeclaredFactsCount` holds them there. Both tests pass on this branch. The real
    output of the commands of [D-10](#d-10--the-checkpoint-procedure) was read by `names` without a stop. The diff
    holds no script, list or file that counts names by another definition.

**The rule**

44. **One rule, and it can be followed.** The page holds the pass rule as [D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed)
    has it, with a line for each of A1 to A6 and B1 to B4. At the baseline every line that needs two builds says
    "baseline", and the lines of the evaluator hold its first numbers.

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
  filter, the blocker test, the movable filter, the whole-word match, the request-digest filter and the Review test
  of the decided share. With each removed, a named test of criteria 1 to 16, 38 or 39 fails. The list is in the pull request
  ([evidence for shared decisions](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).
- **The names table is tested on texts that the test writes,** in the forms that `TestReaderNames` prints and
  writes. Criterion 43 adds one real run, so that a wrong form in the test cannot hide. The
  counter itself is tested by contract 20, and not again here.
- **Not tested:** the class of a callee and a label of the evaluator. Both are reviewed data.

Commands:

```sh
(cd .zazz/evaluation && python3 -B -m unittest discover -p 'test_declared_facts_*.py')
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
5a. **The decided share and the names table.** Write criteria 38 to 42 as tests, then the code. Take the form of the
   printed lines and of the word file from a real run of the test, not from memory. If `TestReaderNames`
   is in the base, save its output and make the names section.
6. **The offline baseline.** Ask the lead for `<SAMPLES>`. Run the offline checkpoint twice without `--before`. Stop
   if the two runs differ.
7. **The judged baseline.** On the lead's word: the eight scans and the three control scans, one after the other.
   Record the requests of each. Compare with the fresh run of 2026-12-28.
8. **The classes and the names.** Write `credit-names.json` from the plan and the contracts. Classify by the rule.
   Run `count --strict` on both kinds of report. Make the package lines.
9. **The cases,** after the judged baseline. Choose by the rule of [D-9](#d-9--the-sample-fixtures), cut, check that the cut is faithful, write
   the twins, write the expected files with the flag, run the mutation.
10. **Hand over to the evaluator** the folder of the baseline reports and the list of records inside
    `upper_bound_for_rows`. Take its numbers for criterion 37 into the page.
11. **The page,** the two lines of the contributor guide, and the sentence of the standard.
12. **The draft,** with the tables of the pull request: the counts, the requests, the entries by class, the search,
    the mutation lists, the commands and their results.

Steps 2 to 6 and 8 need no model, and they are finished first.

## 9. Definition of done

- [ ] Criteria 1 to 44 pass, each with its named test or evidence.
- [ ] No product code and no existing test, fixture or expectation is edited.
- [ ] Every judged scan that was run is on the list, and its requests are on the page.
- [ ] The builder states that it opened no key, and the evaluator's numbers are on the page.
- [ ] Every sample is measured or listed as not measured with its reason.
- [ ] The owner has approved this contract.
- [ ] The draft has had at least two review passes by an agent that did not write it.
- [ ] The run log, this page's change log and both index pages are current.

## 10. Open questions

The owner answered the earlier questions of this contract on 2026-12-28
([the answered decisions](implementation-plan.md#answered)): the pass rule in two parts with a fourth gain, both
meanings of "false positive", the evaluator, the list of judged scans, `input_helper_unresolved` as a gap kind, the
four samples for cases, the one counter of names, and the decided share as the first number. These are open:

1. **For the owner, only if a case from it is wanted:** which files of vuln-django-play-plus are ours.
2. **For the lead:** PHP has no held-out sample. A third PHP application would need a pin and a key.
3. **For the owner:** the approval of this contract as a whole.

A6 of the pass rule rests on `TestReaderNames`. How names in readers are enforced later is
[in the plan](implementation-plan.md#enforcement-by-an-analyzer), and it is not asked here.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "09": the standards lookup, the baseline revision, the
folder `<SAMPLES>` with each pin as checked, the lead's word for each judged scan,
phase completions with commit and command result, the two offline runs with their digests, each judged scan with its
requests and its run manifest, deviations, the samples that were not measured, the statement on the keys, the review
findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement contract 09 of the initiative "Declared facts" in Zazzles (Code Scan): the findings baseline.
You are an Opus agent. You build a measurement. You change no product code and you write no row.

Use only the assigned worktree for session B. The lead creates scan-declared-facts-09-findings-baseline
from the stage commit pinned for this slice under “The contracts and their slices” in the implementation plan.
Verify the path, branch, status and commit before editing. Follow the plan’s rechecks after a merge.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md, with its section on credentials and live model calls.
2. .zazz/specifications/initiatives/scan-declared-facts/09-findings-baseline.md, end to end. It is the contract.
3. The sections of the plan that its section 1 names.
4. The code of its table "Code to trace".

Never open an answer key, a detection guide of a sample, a label or a scored result. Section D-8 of the contract
lists the files. If you open one by mistake, stop and tell the lead. Scan only the folder of samples that the lead
gives you.

Do: build the script with count, compare, checkpoint and names; its tests; the two data files; the decided share;
the offline baseline of the eight samples, run twice; the judged baseline and the control; the census with blockers
and classes; the candidates; the first cases with their twins and the three Go tests; the results page, which leads
with the decided share. Do not count names yourself: TestReaderNames of contract 20 is the only counter, and the
names table is made from its output. Follow section 8 in order:
write the failing tests first.

Judged scans: run only the scans that D-3 lists, only with --judge gemini --judge-model gemini-decision-1, only
through checkpoint --judged, and only on the lead's word for each. Never print
or save the key. If a scan stops, report it. Do not start it again and do not try another provider or model.

Do not: change a file under scan/ other than scan/cli/declared_fact_samples_test.go and
scan/testdata/declared-fact-samples/; edit an existing test, fixture or expectation; change a definition of the
protocol; guess the class of a callee; copy a line from a sample that D-2 does not mark "Yes"; download anything.

Stop and report to the lead on any halt condition of section 5.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent.

Do not open the detail of a held-out sample: its reports, its callee list, its moved records. The script writes them
under held-out/, and the evaluator reads them.

Deliver: commits on the branch, a draft pull request against stage with the counts of the
baseline, the decided share, the names table, the lines of the pass rule, the requests of each judged scan, the number of class entries, the recorded search for the callee gaps,
the mutation lists, your statement that you opened no key, and the commands with their results. Do not merge.
```

The evaluator gets a prompt of its own from the lead: the rows of
[D-5](#d-5--the-pass-rule-the-gains-and-how-each-is-computed) that name it, [D-8](#d-8--who-reads-a-key), and
the folder of the reports. It is an Opus agent, and its description starts with the model.

## 13. Implementation and review change log

| Date | Source | Change |
| --- | --- | --- |
| 2026-12-28 | Review pass 1 of pull request #894, finding P1-Spec-1 | Brought into line with the second plan and the owner's answers of 2026-12-28. D-3: the list of judged scans without the first plan's deliverables, and what the fresh run gives. D-4 and D-11: the decided share first. D-5: the fourth gain, B4. D-12: no second counter of names; the page is made from the output of `TestReaderNames`. D-9: the four approved samples. Section 10: only what is open. |
| 2026-12-28 | Review pass 2 of pull request #894, findings P2-Spec-1, P2-Spec-4, P2-Spec-5, P2-Spec-8, P2-Std-1 and P1-Std-4 | D-10: the short form of the checkpoint for track 1 has one list of commands and no script of this contract, and a seventh class of a moved record, "the request shows evidence". D-12 and criteria 41 to 43: what the two tests print and write, as they were run, and the rows copied from the source of the count test. D-3: the ceiling as a formula on the plan's count. D-4: the identity of a record. The heading of D-5 names no number of gains. The header holds no workflow state. |
| 2026-12-28 | Review pass 3 of pull request #894, findings P3-Spec-1, P3-Spec-2 and P3-Std-1 | Whether a change waits for this contract is stated once, in the plan, and the header, the reason, invariant 1, section 3 and D-10 link to it: the rules bind every change of track 2, and the build comes before the first verdict for a language group. No acceptance criterion changes. Restatements of other documents are replaced by links: what the two tests do (contract 20), the totals of the fresh run and the trial (the plan), the plan's count of changes, and the question on the gate of the names test (contract 20). |
| 2026-12-29 | Review pass 4 of pull request #894, the last, finding P4-Spec-5, and the owner's answers to the questions of contract 20 | D-6, D-9 and D-12 state their own rules without citing plan text that does not exist: the five gap kinds, at most three cases, what is cut, and the three numbers of the names page. The gate of the names test is named as decided after the launch. No criterion changes. |
| 2026-12-29 | Review pass 2 of pull request #904, finding P2-Spec-1 | D-12 and section 10 no longer say that a gate on the count of the names test is still to be decided. They link to [the plan](implementation-plan.md#enforcement-by-an-analyzer), which is the place of record. No criterion changes. |

### 2026-12-30 23:24 UTC — Start independent work from stage

**Source.** The owner’s [two-session decision](implementation-plan.md#two-sessions-after-track-1)
and [review of #1015](https://github.com/zazzcode/zazzles/pull/1015#issuecomment-8237905599).

**Changed sections.** Updated the header and sections 3, 5 and 12.

**Rationale.** The original planning branch predates the reader changes already on stage.

**Summary.** Use the checkout assigned to session B and the stage commit recorded for this slice.
Target `stage` with the independent PR. The prerequisites and expected results stay the same.

**Verification impact.** Check the checkout, base and PR target together. Repeat affected
comparisons after either session merges a change.
