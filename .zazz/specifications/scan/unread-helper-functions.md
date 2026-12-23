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
2. **The request names the calls** that were not read (`unread_helpers`), with the source of a helper when the file says which code of the project
   the call runs. One closed question, `resolve_unread_calls`, asks what the calls let through.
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
4. **Code that is shown is true.** A helper's source is added only when the source establishes it (`judge/called_code.go`): a function of the same file or of the file it is
   imported from; a function of an imported file (`links.check(x)`); a method of an object whose only assignment in the file constructs a class of the project that
   defines the method itself. A shared name is never enough. A language without these patterns gets no source, and the limit stays.
5. **Who gets the redirect question:** a record with a raw destination path whose input origin is the request's own path or URL, or is not known.
   A value known to come from the query, the body, a header or a cookie keeps today's rule and bytes.
6. **What the start answer does.** It is read only when the family policy gave Confirmed. `sender_chooses_start` keeps it. `start_fixed`, `cannot_tell` and no answer give Review. Nothing becomes Protected or Not applicable.
7. **What the answer about the calls does.** It only lowers a Confirmed finding. `value_unchanged` keeps it, and so does `still_unsafe` when the code of a call is in the
   request. `made_safe`, `cannot_tell` and no answer give Review, with the gap `unread_call_unresolved` on each call.

### What a reader of Java or Go has to record

1. The gap `input_helper_unresolved` in `Completeness.Blockers`, with `At` on the whole call, for each call that gets the request value and that
   the reader could not follow.
2. The source of each helper that it did follow, as `helper_definition` evidence in the context.
3. The origin of each input value (`http.url_path`, `http.query` and the others). An origin that it does not know is `unknown`, which asks the redirect question.
4. Optional: a definition pattern in `snapshot.definitions` (`judge/followup.go`) and the imports and constructors in `judge/called_code.go`, so that the source of a helper that was not followed is sent too.

The same list is a comment in `judge/unread_helper.go`, where the next person who adds a language works.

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

- `scan/internal/judge`: `unread_helper.go`, `called_code.go` and `destination_start.go` (new), `resolution.go`, `policy.go`, `client.go`, `trace.go`, `schedule.go`, `followup.go`, `function_origin.go`
- `scan/internal/analysispacks`: `unread_calls.go` and `destination_start.go` (new)
- Documents: `docs/scan/analysis/open-redirect.md`, `docs/scan/interpreting-results.md` where it says what is held back, `.zazz/architecture/decisions.md`, `spec-index.md`
- Not touched: the language readers, `agent/internal/codescan`, `internal/scanmeaning`

## 5. Results

All runs on 2026-12-22 with `gemini-decision-1`. Each test set was judged twice with the same build, and no status of a labeled record with an unread helper differed.

**The first design missed both marks** on the first test set (weak 4 of 9, safe 2 of 6 with the added text and 3 of 6 without). The request named the call, but no
question asked what it does. Changed after that: the question `resolve_unread_calls`; code only when the source establishes which code a call runs, now also
for a method of a project class; the start answer counts whatever the family answered; a script file is not presented as a route.

| Records with an unread helper | Weak Confirmed (mark 60 %) | Safe Confirmed (mark 10 %) |
| --- | --- | --- |
| First test set, after the change | 3 of 9 | 0 of 6 |
| Hidden test set, judged once the version was fixed | **3 of 7** | **1 of 6** |
| Django sample and vulnerable-node, labeled before the first request | 10 of 13 | 0 of 10 |
| Together | 16 of 29 (55 %) | 1 of 22 (5 %) |

**The hidden set misses both helper marks.** None was Protected. Before this step all of these records were in Review without a request.

- The safe one: the model answered `still_unsafe` for a library call whose code was not in the request. The policy now takes that answer only when code is shown. That
  changes this one record in all saved runs, to Review. It was made after the hidden set was opened, so the set does not prove it.
- The weak ones: two calls of packages, whose code is not in the project; one wrong answer about shown code; one unknown answer of the family.

**Redirects miss their mark.** Weak Confirmed: 6 of 10 and 5 of 10 (mark 80 %); none is below Review. Five of the nine others have a value that the scanner did not follow, such as a
method called on the path; that is another blocker. Safe own-path redirects Confirmed: none in the first set, one in the hidden set
(a fixed origin before the own URL). It was Confirmed before this step too. No weak redirect lost its finding because of the new question.

**Applications outside the experiment do not confirm the marks.** Helper findings are rare in real code: `vulnapp-python` has 3, PyGoat and four others none. The 3 were not
labeled before the request. By hand: one is a true finding (the name of an uploaded file). Two are **new false alarms**: `avatars/{user.id}.png`, where the
Python reader records a value from a login dependency (`Annotated[..., Depends(...)]` behind a name) as a query value. The error is in the
reader and is older than this step; the gate hid it.

**Re-scan.** Requests outside this step are byte-identical over the 19 applications. Django sample: 7 records are newly Confirmed, all weak. vulnerable-node: 3, all weak.
DVWA and Damn-Vulnerable-GraphQL-Application: no status changes because of this step. DVWA's redirect to `PHP_SELF` through a helper stays Confirmed, as before.
