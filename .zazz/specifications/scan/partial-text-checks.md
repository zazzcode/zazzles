# Checks that read only a part of a text

- **Branch** `scan-partial-text-checks`, from `stage` at `11049c07c`.
- **Owner direction** On 2026-12-24 the owner asked that a command injection behind a "starts with" check can become Confirmed, as a
  general pattern and not for one application.

## 1. The problem

`if (line.startsWith('git ')) exec(line)` also runs `git status; rm -rf /`. The scanner records the test as a guard, and no guard contract
describes it. The request then tells the model to answer `guard_semantics_unknown`, and a vulnerable answer always ends in Review, even when
the model names the bypass. The same holds for `endsWith`, for a piece cut out of the text, and in Python for `startswith` and `'git' in line`.

In JavaScript, `line.includes('git')` got the contract of an allow-list, "accepts only values equal to a listed member". That is wrong, and
it argues that the code is safe.

PHP records no guard for such a test. There a vulnerable answer is Confirmed already.

## 2. The five questions of the [design principles](../../standards/design-principles.md#before-you-build-five-questions)

1. **Pattern.** A test reads only a part of a text: its beginning, its end, whether something occurs in it, or a piece cut out of it. The
   whole text reaches a shell.
2. **Rule.** The model is told that such a test says nothing about the other characters. Three different cases: begins with (JavaScript),
   contains (`in`, Python), a deny-list of one character (both).
3. **Languages.** One contract with one text for JavaScript, TypeScript, Python and PHP. No Language Adapter is needed, because the table reads
   the text of a recorded guard.
4. **Simplest version.** One row in the table of guard contracts. Without the contained part, the wrong statement about `includes` would stay.
5. **How it fails.** A form that the row does not know gets no contract and stays in Review, where a person sees it. Safe code becomes
   Confirmed only when the model gives two wrong answers, vulnerable and `bypass_identified`. This is the bar for every other guard.

## 3. The ways compared

| Way | For | Against |
|---|---|---|
| **1. One more contract in the table** | One row and no new code that reads syntax. The model must still name a bypass | A guard that joins such a test with a check that has no contract, such as Python `line in JOBS`, now has a contract too, so a wrong bypass answer can count there. In JavaScript this is so today |
| 2. Accept a bypass that the model names, without a contract | No list of forms | Changes the question and the rule for every record. Accepting overruled answers in general found 9 more known weaknesses and raised false positives [from 17 to 36](../../learnings/detection-generalization/overruled-answers.md) |
| 3. Judge the path as if the test were not there | The scanner does this for a pattern whose capture lets every character through | Built first and taken out, see below |

**Why way 3 was taken out.** It made the path `raw` when every recorded guard was such a test. A review of about 100 small programs found safe
code that lost its protection by this:

- a full list in the `else` or `elif` of the test, which the recorded guard holds but the rule did not read;
- a compared part that is computed from the value, such as a signature;
- a helper whose parameter has the name of another variable;
- protections that the scanner does not record, such as `const known = JOBS.includes(line); if (!known) return`, a default value, a lookup
  table, a helper that throws or a `switch`.

One wrong answer would then confirm safe code. Each form needed its own repair, which is the list that never ends of
[principle 4](../../standards/design-principles.md#4-nothing-fragile).

## 4. Decisions

- **D-1** The contract `part_of_text` in `scan/internal/analysispacks/guard_contracts.go` states what such a test reads and that it says nothing
  about the rest. It never says whether the guard is enough.
- **D-2** The path stays `guarded`. The policy does not change: Confirmed needs a vulnerable answer, `bypass_identified`, and a path that the
  bypass is bound to.
- **D-3** A search for one complete literal, such as `x.includes('git')`, is no allow-list. `JOBS.includes('git ' + line)` and a template with a
  value stay one.
- **Not changed:** the questions, their protocol, the policy, the saved format and the other analyzers. Only a request about a command whose
  recorded guard has such a test changes.

## 5. Risk

The model can name a bypass where another protection stops it, most likely where the scanner does not show the protection as a guard. The
contract therefore ends with "Every other guard on the path still applies". The paid check has six such programs.

## 6. Acceptance

- [x] Weak programs in JavaScript, TypeScript and Python, with names that occur in no sample application: Confirmed with a named bypass, and Review
      with every other bypass answer (`TestCommandPartTestNeedsNamedBypass`). PHP keeps its result (`TestCommandPartTestPHP`).
- [x] Safe programs, those of the review among them, are not Confirmed without a named bypass (`TestCommandPartTestBesideProtection`).
- [x] The row tells the forms apart in 27 conditions (`TestPartOfTextContract`). Each part of it was removed once, 16 changes in all, and a test
      failed each time.
- [x] Free scans of 23 sample applications before and after: [results](#7-results).
- [ ] The paid check: no safe program is Confirmed.

**Paid check.** 12 requests to Gemini `gemini-decision-1`, one for each program, only after the owner's word:

| | JavaScript | Python | PHP |
|---|---|---|---|
| Weak | begins with; contains; first word | begins with; contains | begins with |
| Safe | named result of a full list; lookup table; helper that throws | full list beside the test; full list in `elif` | helper that throws |

If a safe program is Confirmed, the change does not ship in this form.

## 7. Results

Free scans on 2026-12-24 with the scanner of `stage` at `11049c07c` and with this change, on 23 sample applications: every report is the same in
every value. Of the 45 command records in them, one gets another contract text: the command behind `cmd.startswith("uptime")` in capital. That
application was the reason for this work, so it does not count as proof.

The paid check has not run.
