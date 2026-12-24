# Checks that read only a part of a text

- **Branch** `scan-partial-text-checks`, from `stage` at `11049c07c`.
- **Owner direction** On 2026-12-24 the owner asked that a command injection behind a "starts with" check can become Confirmed, as a
  general pattern and not for one application, and chose the third way below.

## 1. The problem

`if (line.startsWith('git ')) exec(line)` also runs `git status; rm -rf /`. The scanner records the test as a guard, and no guard contract
describes it. So a vulnerable answer always ends in Review, even when the model names the bypass. The same holds for `endsWith`, and in
Python for `startswith`, `endswith` and `'git' in line`.

In JavaScript, `line.includes('git')` got the contract of an allow-list, "accepts only values equal to a listed member". That is wrong, and
it argues that the code is safe.

PHP records no guard for such a test. There a vulnerable answer is Confirmed already.

## 2. The five questions of the [design principles](../../standards/design-principles.md#before-you-build-five-questions)

1. **Pattern.** A test looks at the beginning, the end or a contained part of a text, and the whole text reaches a shell.
2. **Rule.** Such a test accepts any other characters. When it is the only control on a path, the path is judged as it is without the test.
   Three different cases: begins with, in an enclosing `if` (JavaScript); contains (`in`, Python); begins with or ends with, joined by `or`
   (Python).
3. **Languages.** One rule in `parse`. JavaScript and Python each have a Language Adapter that reads one form: which text a test looks at, what
   it is compared with, and whether it asks for a contained part. The shared code cannot read this, because a method call and the operator `in`
   are different syntax. PHP needs none, and tests hold its result.
4. **Simplest version.** Only the named text methods and Python's `in`. Without `indexOf`, `slice`, `[:3]`, `find` and `split(...)[0]`: a
   vulnerable answer beside them stays Review, as before.
5. **How it fails.** A form that is not read stays Review, and a person sees it. The failure that would do harm is safe code that becomes
   Confirmed. See [risk](#5-risk).

## 3. The ways compared

| Way | For | Against |
|---|---|---|
| 1. One more contract in the table | One row, and the model must still name a bypass | The table matches text, and text cannot tell `'git' in line` from `line in JOBS`. A Python path with a full list and a start test would get a contract for the first time, so a wrong answer about safe code could be Confirmed |
| 2. Accept a bypass that the model names, without a contract | No list of forms | Changes the question and the rule for every record. Accepting overruled answers in general found 9 more known weaknesses and raised false positives [from 17 to 36](../../learnings/detection-generalization/overruled-answers.md) |
| **3. Judge the path as if the test were not there** | The scanner does this already for a pattern whose capture lets every character through. A path with any other control is not touched | The model no longer has to name a bypass on these paths |

## 4. Decisions

- **D-1** `ApplyPartTestRule` (`scan/internal/parse/part_tests.go`) changes a path to an effective shell command from `guarded` to `raw` when
  every control on it consists only of part tests of the path's value, beside presence and runtime-type tests.
- **D-2** The tested text must be the value of the path, and what it is compared with must not mention the value. `JOBS.includes(line)`,
  `line in 'git status'` and `line.startsWith(check(line))` are no part tests of `line`.
- **D-3** Rejecting a text because it contains something is a deny-list and stays `guarded`. Several of them can cover the characters of the
  shell.
- **D-4** `x.includes('literal')` gets a contract of its own, `contains_literal`, that says what it checks. `allow_list` stays for
  `includes` with any other argument. A deny-list keeps a contract, so a bypass that the model names there can still be Confirmed.
- **Not changed:** arguments of a process without a shell, the other analyzers, the questions, their protocol and the saved format.

## 5. Risk

The scanner does not record every protection as a control: a helper that throws, a `switch` that rejects other values, a replacement that
removes characters, `list.index(value)` in a `try`. Beside a part test these paths are now `raw`, and only the model's reading of the source
keeps them from Confirmed. The same code without the part test was `raw` before too, so the rule makes no new claim about it.
`TestCommandPartTestKnownLimit` holds these cases.

In PHP the scanner also records no guard for a full list or an anchored pattern beside a command. This is older than this change and is not
part of it.

## 6. Acceptance

- [x] Weak and safe pairs in JavaScript, Python and PHP, with names that occur in no sample application. Every weak program has the path and the
      status of the same program without the test (`TestCommandPartTestIsNoGuard`, `TestCommandPartTestBesideAnotherControl`).
- [x] Each condition of the rule was removed once, 20 changes in all, and a test failed each time.
- [x] Free scans of the sample applications before and after: [results](#7-results).
- [ ] The paid check: no safe program is Confirmed.

**Paid check.** 12 requests to Gemini `gemini-decision-1`, one for each program, only after the owner's word:

| | JavaScript | Python | PHP |
|---|---|---|---|
| Weak | begins with; contains; ends with | begins with; contains | begins with |
| Safe, protection not recorded | helper; `switch`; replacement | helper; `list.index` | helper |

If a safe program is Confirmed, the rule does not ship in this form. The next version then keeps the demand that the model names a bypass.

## 7. Results

Free scans on 2026-12-24 with the scanner of `stage` at `11049c07c` and with this change, on 23 sample applications: the reports of 22 are the
same in every value. In capital one record changed, the command behind `cmd.startswith("uptime")`: its path went from `guarded` to `raw`. That
application was the reason for this work, so it does not count as proof.

The paid check has not run.
