# A finding with an unread helper function is sent to the decision model

Held-back findings · step 1 of 3 · contract 2026-12-22 · [issue 291](https://github.com/zazzcode/zazzles/issues/291).
The project owner is the deliverable owner. One draft pull request to `stage`. Human merge only.

## 0. Capability

### Why we need this

A scanner blocker without a question of its own fixes a record as Review before any request. The blocker `input_helper_unresolved` says
that a call gets the request value and that the scanner did not follow it. Most such calls have nothing to do with the operation:

```python
folder.mkdir(parents=True)            # the blocker
open(folder / request.GET['name'])    # Review today, and the model is never asked
```

Measured on 2026-12-22 with every held-back record sent once: 12 of 14 weak and 3 of 15 safe records of this blocker became Confirmed. The three
are one line, `redirect(request.path)`, and the redirect policy caused them, not the model. That run says little about helpers that
really check the value: the records had almost none.

### What changes

1. **The record is sent.** An unread helper is a limit that is left to the model. It can become Confirmed or stay in Review, never Protected.
   A record that another blocker holds back stays held back.
2. **The request names the calls** that were not read (`unread_helpers`), with the source of a helper when the reader knows exactly which code of
   the project the call runs. One closed question, `resolve_unread_calls`, asks what the calls let through.
3. **A redirect to the request's own path is told from a redirect that the sender steers.** One closed question,
   `resolve_destination_start`, asks whether the sender can choose the characters at the start of the destination.

### Not in this step

Templates (step 2), stored values (step 3), `php_value_unresolved` and `query_structure_unresolved`.

## 1. Rules

1. **One rule for every language.** The gate, the policy, the request field and the question live in `scan/internal/judge` and
   `scan/internal/analysispacks`. They read shared records only: the kind of a gap, the origin of an input value, the lines of a registration.
   No rule or question names a language, a framework, a package or a property. A reader of a new language (Java and Go are planned) gets
   the behaviour when it records the gap `input_helper_unresolved` and the input origins; nothing in this step changes for it.
2. **Requests that are sent today keep their bytes**, except redirect records that get the new question (rule 5).
3. **Only a blocker that fixes the outcome moves.** A helper on the path of an operand, which the path families judge already, keeps its treatment.
4. **Code that is shown is true.** The reader of the language records what an unread call is (`analysis.UnreadCall`), from its own syntax tree, imports and scopes: whether its result is
   used, whether it only receives the result of the operation, and which code it runs. The code is recorded only when the reader resolves it exactly: a function of the same file or an
   imported one, a function of an imported module, or a method of an object that a known class constructs. A shared name is never enough.
   A definition is never cut, and none is recorded where code of the file can replace names while it runs, such as a file that calls . The judge reads these facts and guesses nothing.
5. **Who gets the redirect question:** a record with a raw destination path whose input origin is the request's own path or URL, or is not known.
   A value known to come from the query, the body, a header or a cookie keeps today's rule and bytes.
6. **What the start answer does.** It is read only when the family policy gave Confirmed. `sender_chooses_start` keeps it. `start_fixed`, `cannot_tell` and no answer give Review. Nothing becomes Protected or Not applicable.
7. **What the answer about the calls does.** It only lowers a Confirmed finding. `value_unchanged` keeps it, and so does `still_unsafe` when the request
   has the code of every named call. `made_safe`, `cannot_tell` and no answer give Review, with the gap `unread_call_unresolved` on each call.
8. **The request states an unread helper as a limit, not as a blocker.** The model is told that nothing can fill a blocker, so it answered `unknown` to its other
   questions too. The request also says when nothing uses the result of a call. A call that only receives the result of the operation, as in
   `send(render(x))`, runs after it: it is not asked about and holds nothing back. A call that gets the operation inside a function, such as a validator with a callback, runs first and is asked about.
9. **A redirect that only a flow gap holds back** (a call that the scanner does not follow, such as `path.lower()`) is asked the existing flow question and the question
   about the start, when the reader recorded that the value is the path of the request. Only a verified `value_preserved` together with `sender_chooses_start` can give
   Confirmed. An unknown origin is not asked: it is often the full address of the request. This goes beyond "another blocker stays held back" for this one case.
10. **What the scanner can compute about the start of a redirect, it does not ask.** A reader records the fixed text that the code writes at the start of the destination
    (`redirect_literal_start`) and a destination that is the full address of the request itself (`redirect_own_address`). `analysispacks.LiteralStart` puts attack values
    after the text and reads the result as a browser does. When no value can change the host, a Confirmed finding becomes Review. When the text is only a
    slash directly before a raw value and the model answers `sender_chooses_start`, an answer of the family that names a restriction, or no control, is not taken against
    it. The request does not contain these facts. Nothing becomes Protected by them.

### What a reader of Java or Go has to record

1. The gap `input_helper_unresolved` in `Completeness.Blockers`, with `At` on the whole call, for each call that gets the request value and that
   the reader could not follow.
2. The source of each helper that it did follow, as `helper_definition` evidence in the context.
3. The origin of each input value (`http.url_path`, `http.query` and the others). An origin that it does not know is `unknown`, which asks the redirect question.
4. The two facts of rule 10, with `analysispacks.LiteralStartEvidence` for the first one.
5. Optional: `analysis.UnreadCall` for each gap of point 1. Without it the call is named without its code, and a call around the operation is asked about.

The comments at `analysis.UnreadCall` and in `judge/unread_helper.go` say the same for the next person who adds a language.

## 2. Acceptance

| # | Proof |
| --- | --- |
| 1 | A record held back only by an unread helper is sent; with a second blocker it is not |
| 2 | An unsafe answer gives Confirmed; a safe answer gives Review, in every family of the gate |
| 3 | Hand-built records with files of every supported language and of Java and Go give the same outcome |
| 4 | The request of every other record is byte-identical, over the sample suite (free comparison) |
| 5 | A helper has its source in the request when rule 4 establishes it; a package function of the same name, two definitions, a parent class, a reassigned object or an unknown language has not |
| 6 | `res.redirect('/' + req.query.url)` stays Confirmed; `redirect(request.path)` under a fixed route is Review; under a route that accepts any path it is Confirmed |
| 7 | Both readers accept a judged report that holds such records |

## 3. Measurement (marks fixed on 2026-12-22, before the first request)

Judge: `gemini-decision-1`. Labels from source, with a hash, before sending.

- **Helpers:** at least 60 % of the weak records Confirmed, at most 10 % of the safe ones, none Protected. Reported apart for helpers whose code is in the
  request, helpers of the project whose code is not, and helpers of a package. If the package group misses the mark, it goes back behind the gate.
- **Request form:** the same records with and without rule 2 of "What changes". The added text is kept only if it is not worse on either side.
- **Redirects:** no labeled attack below Review and at least 80 % of them Confirmed; no labeled safe own-path redirect Confirmed. The answers of the three family
  questions on labeled records do not lose a true finding.
- **An application outside the experiment** confirms the helper marks before the pull request is marked Ready.
- **Then a re-scan** of the Django sample, DVWA, vulnerable-node and one of NodeGoat or Damn-Vulnerable-GraphQL-Application, each changed row checked by hand.

Java and Go cannot be measured until their readers exist. Row 3 above is the proof for them.

**After the measurement** (owner, 2026-12-22): the Django sample `vuln-django-play-plus` gets pairs of a weak and a safe example as permanent tests, in a pull
request of its own repository: a project function, a method of a project class and a library call that reject a bad value or only seem to, and
a redirect to the request's own path under a fixed route and under one that accepts any path. The sample `vuln-nextjs` gets the
same kinds of pairs in JavaScript, in a pull request of its own repository. None of them is part of the proof of this step, because their author
knows its results.

## 4. Files

- `scan/internal/judge`: `unread_helper.go` and `destination_start.go` (new), `resolution.go`, `policy.go`, `client.go`, `trace.go`, `schedule.go`, `code_redirect.go`, `path.go`
- `scan/internal/analysispacks`: `unread_calls.go` and `destination_start.go` (new)
- Documents: `docs/scan/analysis/open-redirect.md`, `docs/scan/interpreting-results.md` where it says what is held back, `.zazz/architecture/decisions.md`, `spec-index.md`
- Facts of the readers: `analysis/unread_calls.go`, `parse/unread_calls.go`, the resolvers in `langpy` and `langjs` (rule 4); `langpy/redirect_start.go` and `code_redirect.go` of `langpy`, `langjs` and `langphp` (rule 10)
- Not touched: `agent/internal/codescan`, `internal/scanmeaning`

## 5. Results

All runs on 2026-12-22 with `gemini-decision-1`. Five test sets with labels from source and a hash, each written by an author who did not see the scanner. A set proves a
build only while nobody who changes the build has opened it. Sets one to three were used to find and fix errors; four and five were opened after the build that they measure was fixed.

### Helpers meet the marks

| Records with an unread helper | Weak Confirmed (mark 60 %) | Safe Confirmed (mark 10 %) |
| --- | --- | --- |
| Set two, unseen by the first build | 3 of 7 (43 %) | 1 of 6 (17 %) |
| Set three, unseen by the second build | 10 of 18 (56 %) | 2 of 19 (11 %) |
| **Set four, unseen by the third build** | **13 of 18 (72 %)** | **1 of 18 (6 %)** |
| Set four, the final build after both reviews | 12 of 18 (67 %) | 1 of 18 (6 %) |
| Django sample and vulnerable-node, labeled before the first request | 9 of 13 (69 %) | 0 of 10 |

None was Protected. Before this step all of these records were in Review without a request. The first independent review changed how the code of a call is found (rule 4), so the final build
was measured again on all sets. The second review made that rule stricter; the three sets with a changed request were measured once more.

Set four by group:

| Set four, final build | Weak Confirmed | Safe Confirmed |
| --- | --- | --- |
| A call of a package | 2 of 3 | 0 of 11 |
| A call of the project without its code | 3 of 6 | 1 of 5 |
| A call that has nothing to do with the operation, such as a log | 6 of 6 | 0 of 0 |
| The code of the call is in the request | 1 of 3 | 0 of 2 |

The package group meets the mark, so it stays in front of the gate. The request form without the named calls was compared only for the first design (safe 3 of 6 Confirmed without them, 2 of 6 with them).

What changed between the builds: the request no longer states the helper as a blocker; the question says that a call which converts or parses can raise; the scanner
states when a result is not used; the reader records which code a call runs.

### Redirects miss the mark

The mark is 80 % of the attacks Confirmed. The step does not reach it, and it did not raise the number of attacks that are found. It removes most of the false findings:

| All five sets | Before this step | Final build |
| --- | --- | --- |
| Attacks Confirmed | 38 of 68 | 37 of 68 |
| Safe redirects Confirmed | 27 of 69 | 8 of 69 |

On set five, unseen by the build it measured, the numbers were 13 of 24 attacks (16 before the step) and 6 of 24 safe redirects (6 before). Two rules were corrected after
that set was opened: rule 9 asks only for a known path, and rule 10 also covers the answer "no control". The final build has 14 and 4 there. **No unseen set
proves this last correction.** Two attacks of set five that were Confirmed before are in Review now, because the model answers that their start is fixed.

What holds the other attacks back is older than this step, and each is work of its own:

- the entry has no registration that the scanner reads, such as a middleware, so the model cannot know which paths reach the code;
- a check whose effect is not established, such as an address parser that finds no host in `///evil.example`;
- the Python reader does not record that `request.path` of Django is a path, so rule 9 does not ask about it;
- fixed text without a closing slash before a value that arrives through a variable;
- the JavaScript and PHP readers do not record the full address of the request (rule 10).

### Other findings of the measurement

- **The JavaScript reader records an unread helper for few handlers, and the PHP reader for none.** Where they do not, the finding is judged as before this step, and a check in a function that was
  not read is not named to the model. The rules of this step apply as soon as a reader records the gap.
- **Applications outside the experiment** hardly have such records: `vulnapp-python` 3, PyGoat and four others none. Two of the three are **new false alarms**
  (`avatars/{user.id}.png`): the Python reader records what a login dependency provides as a query value. A correction was built and taken out again, because it also lost true
  findings where the dependency passes a query value on. It gets its own pull request. These records are too few to confirm the marks, so the unseen set four is the proof
  instead of an outside application. This replaces a condition of section 3, and the owner decides whether to accept it.
- **A Python validator that gets the operation in a `lambda`**, stands on the same line as the operation or in the condition of a `while` is not recorded as an unread helper, as before this step.
- **Python projects in a subfolder.** A module that is imported from a folder other than the repository root or `src/` is not resolved, so its calls are named without code.
- **Re-scan of the samples.** Django sample: 6 records are newly Confirmed, all weak. vulnerable-node: 3, all weak. Damn-Vulnerable-GraphQL-Application and PyGoat: none.
  DVWA, old and new build judged on the same day: its redirect to `PHP_SELF` through a helper has 8 records that went up, 8 that went down and one that went from poor practice to
  Confirmed, all of one line. The model answers that line differently from record to record; this step does not correct it.
- **Record ids.** The id of a redirect record changes when a reader records one of the facts of rule 10, because the id covers the context of the record.
