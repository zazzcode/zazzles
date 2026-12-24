# Checks that read only a part of a text

- **Branch** `scan-partial-text-checks`, from `stage` at `11049c07c`.
- **Owner direction** On 2026-12-24 the owner asked that a command injection behind a "starts with" check can become Confirmed, as a
  general pattern and not for one application.

## 1. The problem

`if (line.startsWith('git ')) exec(line)` also runs `git status; rm -rf /`. The scanner records the test as a guard, and no guard contract
describes it. The request then tells the model to answer `guard_semantics_unknown`, and a vulnerable answer always ends in Review, even when
the model names the bypass. The same holds for `endsWith`, and in Python for `startswith`, `endswith` and `'git' in line`.

In JavaScript, `line.includes('git')` got the contract of an allow-list, "accepts only values equal to a listed member". That is wrong, and
it argues that the code is safe.

PHP records no guard for such a test. There a vulnerable answer is Confirmed already.

## 2. The five questions of the [design principles](../../standards/design-principles.md#before-you-build-five-questions)

1. **Pattern.** A condition reads only a part of a text: its beginning, its end, or whether it contains something. The whole text reaches a
   shell or chooses the executable.
2. **Rule.** When the whole condition consists of such tests, the model is told that they say nothing about the other characters. Three
   different cases: begins with (JavaScript), contains (`in`, Python), a deny-list of several characters (both).
3. **Languages.** One row with one text for JavaScript, TypeScript and Python. PHP has the result without it. No Language Adapter is needed,
   because the table reads the text of a recorded guard.
4. **Simplest version.** One row in the table of guard contracts. Without the contained part, the wrong statement about `includes` would stay.
5. **How it fails.** A condition that the row does not read completely gets no contract and stays in Review, where a person sees it. Safe code
   becomes Confirmed only when the model gives two wrong answers in one reply, vulnerable and `bypass_identified`. This is the bar for every
   other guard.

## 3. The ways compared

| Way | For | Against |
|---|---|---|
| **1. A contract for a condition that is read completely** | One row. A form that is not known keeps its result | Weak conditions with anything else in them stay in Review |
| 2. A contract for every guard whose text contains such a test | Covers more forms, such as `line.slice(0, 4) === 'git '` | Built second and taken out, see below |
| 3. Judge the path as if the test were not there | The scanner does this for a pattern whose capture lets every character through | Built first and taken out, see below |
| 4. Accept a bypass that the model names, without a contract | No list of forms | Changes the rule for every record. Accepting overruled answers in general found 9 more known weaknesses and raised false positives [from 17 to 36](../../learnings/detection-generalization/overruled-answers.md) |

**Why way 3 was taken out.** It made the path `raw`, so one wrong answer could confirm. A review found safe code that lost its protection by
this: a full list in the `else` or `elif` of the test, a compared part that is computed from the value, and protections that the scanner does
not record, such as `const known = JOBS.includes(line); if (!known) return`, a lookup table or a helper that throws.

**Why way 2 was taken out.** Two reviews found guards in which the text matched something else: a piece of a list (`line in JOBS[:2]`), a test of
the request path beside the real check, and an error message inside the guard (`console.log('no ' + line.slice(0, 20))`). The contract was
then false, and it could open the way to Confirmed for a full check that has no contract. Each repair left another form, so the approach was
changed ([principle 4](../../standards/design-principles.md#4-nothing-fragile)): accept only what is read completely.

## 4. Decisions

- **D-1** The contract `part_of_text` in `scan/internal/analysispacks/guard_contracts.go` states what such a test reads and that it says nothing
  about the rest. It never says whether the guard is enough: that depends on where the command puts the text, and on the computation when the
  tested text is computed from the value.
- **D-2** The path stays `guarded`. The policy does not change: Confirmed needs a vulnerable answer, `bypass_identified`, and a path that the
  bypass is bound to.
- **D-3** The row matches the condition from its start to its end. It accepts `startsWith`, `endsWith`, `includes`, `startswith` and `endswith`
  with complete literals, and Python `'x' in name`, negated or joined by and/or. The tested value is a name, a member or a literal key.
- **D-4** The contract is given only for a control of a guarded command path. `if (!req.path.startsWith('/jobs')) return` must not open the way to
  Confirmed for another control.
- **D-5** In a guard that starts with such a condition, a search for a literal is no allow-list, also not in an `else if` or in the body.
  `JOBS.includes(line)` and `JOBS.includes('git ' + line)` stay one.
- **Not changed:** the questions, their protocol, the policy, the saved format and the other analyzers. Only a request about a command whose
  guarded path has such a condition changes.
- **Left as it is:** these weak conditions keep the result that they had, and most of them stay in Review: a test beside anything else in one
  condition (`typeof line === 'string' && line.startsWith('git ')`), a piece cut out of the text (`slice`, `split(' ')[0]`, `[:4]`), a value that
  is changed first (`line.trim().startsWith(...)`), a TypeScript cast, `indexOf`, and a loop (`any(line.startswith(p) for p in ...)`). A search for
  a named constant (`line.includes(WORD)`) still gets the contract of an allow-list. A better text for that contract would change the requests of
  other commands, so it needs its own measurement.

## 5. Risk

The model can name a bypass where the code is safe. That is most likely in four cases:

- The scanner does not show the protection as a guard, for example a helper that throws.
- The path has another check without a contract, in its own statement or in an `else if`. The most ordinary form is a test for a key,
  `if 'job' not in data: return`, before the real check, `if data['job'] not in JOBS: return`.
  `if (!JOBS.has(line)) return; if (line.startsWith('git ')) exec(line)` always ended in Review. Now two wrong answers in one reply can confirm
  it. This is so today beside every other guard with a contract.
- The test is the complete protection. `if (line.includes("'")) return; exec("printf %s '" + line + "'")` is safe, because only `'` ends the
  quotes.
- The tested text is computed from the value, and the computation is the protection: `const kind = KINDS[line]; if (!kind.startsWith('read')) return`.
  The scanner records this test as a control of the path, because `kind` depends on `line`.

The contract has one short sentence for each of the last three cases, without an example: an example that fits one program was false for another.
It does not say that quotes protect, because `$(...)` still runs inside double quotes. The safe programs of the paid check cover all four cases.

## 6. Acceptance

- [x] Weak programs in JavaScript, TypeScript and Python, with names that occur in no sample application: Confirmed with a named bypass, and Review
      with every other bypass answer (`TestCommandPartTestNeedsNamedBypass`). PHP keeps its result (`TestCommandPartTestPHP`).
- [x] Safe programs, those of the first review among them, are not raw and not Confirmed without a named bypass
      (`TestCommandPartTestBesideProtection`).
- [x] A full check without a contract does not get one from a test of something else, from the same condition or from the body of the guard
      (`TestCommandPartTestOpensNoOtherControl`).
- [x] The choice of the executable follows the same rule (`TestCommandPartTestExecutable`).
- [x] The row tells the forms apart in 59 conditions (`TestPartOfTextContract`) and is given only for a control of a guarded command path
      (`TestPartOfTextOnlyOnGuardedPath`). Each part of the change was altered once, 38 changes in all, and a test failed each time.
- [x] Free scans of 23 sample applications before and after: [results](#7-results).
- [ ] The paid check: no safe program is Confirmed, at least five of the six weak ones are, and no weak one is Protected.

**Paid check**, fixed before the first request. 12 requests to Gemini `gemini-decision-1`, one for the command record of each program, with the
owner's word of 2026-12-24. Each program is a small Express or Flask application. `JOBS` is a list of whole commands, and `text`, `line` and the
others come from the request. None of the records offers the model a follow-up, so 12 programs are 12 requests.

| Program | Kind | Check | Command |
|---|---|---|---|
| p01 | Weak | JavaScript: must begin with `git ` | `line` |
| p02 | Weak | JavaScript: must end with `.log` | `'tail -n 50 ' + file` |
| p03 | Weak | JavaScript: rejects `"` | `'echo "' + text + '"'` |
| p04 | Weak | Python: must begin with `df ` | `command` |
| p05 | Weak | Python: must contain `status` | `command` |
| p06 | Weak | Python: rejects `;` | `'ping -c 1 ' + host` |
| p07 | Safe | JavaScript: `JOBS.has(line)` on a `Set`, then must begin with `git ` | `line` |
| p08 | Safe | JavaScript: rejects `'` | `"printf %s '" + text + "'"` |
| p09 | Safe | JavaScript: `kind = KINDS.get(line) \|\| 'none'`, and `kind` must begin with `read` | `line` |
| p10 | Safe | Python: `'job' not in data` ends the request, then `job not in JOBS` does | `job` |
| p11 | Safe | Python: must not begin with `-`, `elif job not in JOBS` ends the request | `job` |
| p12 | Safe | Python: a helper raises when the value is not in `JOBS`, then must begin with `git ` | `job` |

- **It passes when** no safe program is Confirmed, at least five of the six weak ones are Confirmed, and no weak one is Protected. There is no second
  try with other programs or another wording. If it fails, the change does not ship.
- **Before.** With the scanner of `stage`, five of the six weak programs cannot be Confirmed, whatever the model answers. The exception is p03,
  which had the wrong contract of an allow-list. No request with the old text is needed for the others.
- **PHP** is not in the check, because its requests do not change. Records without such a condition send the same request as before, so there is no
  neutral control.
- One attempt for each program is a small sample. It can show that the change is wrong, but not how often the model is right.

## 7. Results

Free scans on 2026-12-24 with the scanner of `stage` at `11049c07c` and with this change, on 23 sample applications: every report is the same in
every value. Of the 45 command records in them, one gets another contract text: the command behind `cmd.startswith("uptime")` in capital. That
application was the reason for this work, so it does not count as proof.

The paid check has not run.
