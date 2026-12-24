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
   shell.
2. **Rule.** When every check on the path reads only a part of a text, the value arrives unchanged, and nothing else reads it on its way, the
   model is told that the check says nothing about the other characters. Three different cases: begins with (JavaScript), contains (`in`,
   Python), a deny-list of several characters (both).
3. **Languages.** One rule and one text for JavaScript, TypeScript and Python. PHP has the result without it. No Language Adapter is needed:
   one shared walk reads the syntax tree, and the few node names that differ stand side by side in it.
4. **Simplest version.** One row in the table of guard contracts. It was built and measured, and it confirmed safe programs
   ([results](#7-results)). The walk is what was missing.
5. **How it fails.** Everything that the rule does not know leaves the contract out, and the command stays in Review, where a person sees it.
   Without the contract no answer of the model can confirm it.

## 3. The ways compared

| Way | For | Against |
|---|---|---|
| **1. A contract when the scanner has read that the check is the only one** | Safe code cannot be confirmed by a wrong answer | A walk through the function. Weak code with anything unknown in it stays in Review |
| 1a. A contract for every condition that is read completely | One row | Built third and taken out, see below |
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

**Why way 1a was taken out.** It left the question whether another protection exists to the model, with a warning in the text. The paid check of
2026-12-24 confirmed three of six safe programs. Five reviews had changed the wording of the contract before. No wording is a substitute for a
fact that the scanner can read, so the scanner decides it now.

## 4. Decisions

- **D-1** The contract `part_of_text` in `scan/internal/analysispacks/guard_contracts.go` states what such a check reads and that it says nothing
  about the rest.
- **D-2** The path stays `guarded`. The policy does not change: Confirmed needs a vulnerable answer, `bypass_identified`, and a path that the
  bypass is bound to.
- **D-3** The row matches the condition from its start to its end. It accepts `startsWith`, `endsWith`, `includes`, `startswith` and `endswith`
  with complete literals, and Python `'x' in name`, negated or joined by and/or. A literal with a quote, a backslash, a backquote or `$` is
  not accepted: rejecting `'` is a complete protection of a value inside single quotes.
- **D-4** `MarkOnlyChecked` in `scan/internal/parse/only_checked.go` follows the value from the command back to its origin. What it does not know
  leaves the contract out. The contract is given only when all of these hold:
  - **Shell text.** A shell reads the value. Without a shell such a check can be all that is needed: a name without `/` stays in its folder, and a
    value without a leading `-` is no option.
  - **Only such checks.** Every control of the path is one.
  - **Unchanged.** The value passes only names, fields with a literal key, `+`, templates, defaults (`||`, `??`, `or`), the methods `trim` and
    `strip`, the functions `String` and `str`, and a local helper with one call. Any other call, lookup, position or conversion ends the walk.
  - **Nothing else reads it.** Allowed are a test that it exists or is a text, which holds no call and no lookup, code in a branch that such a test or
    the check itself turns away, one other field of the request (`req.body.count`), and the method of the request. Any other use of the
    request is not allowed, `req.user` included.
  - **Nothing at the entry can check it.** The value has no declared type except a text, the signature has no call, the reading has no converter,
    and the route is plain: a path without a pattern, literals, and middleware by name. The scanner must have read how the function is called.
  - **No other code of the record** names the field or uses the request for more than one other field or its method, for example a middleware.
  - **Ambient requests.** In Flask any call can read the request without getting it. There every call before the command must be known.
- **D-5** On such a path a search for a literal, `line.includes('git')`, is no allow-list, whether or not the new contract is given.
  `JOBS.includes(line)` and `JOBS.includes('git ' + line)` stay one. A Python search in a text whose name contains `allow` or `valid`
  (`';' in valid_line`) is an exception: beside another condition, such as an `elif`, it still gets the contract of an allow-list, because it
  cannot be told from a real list.
- **Not changed:** the questions, their protocol, the policy, the saved format and the other analyzers. Only a request about a command whose
  guarded path has such a condition changes.
- **Left as it is:** these weak conditions stay in Review.
  - **The check:** a test beside anything else in one condition (`typeof line === 'string' && line.startsWith('git ')`), a piece cut out of the text
    (`slice`, `split(' ')[0]`, `[:4]`), a value that is changed first (`line.trim().startsWith(...)`), `indexOf`, a loop
    (`any(line.startswith(p) for p in ...)`), and a rejected quote.
  - **The value:** one that is also logged, a name with two definitions, a default while destructuring (`{ line = '' }`), a test for the key before
    it is read (`'c' not in data`) together with another condition, and a helper in another file or with several calls.
  - **The entry:** a path parameter in Flask and FastAPI, a FastAPI body class, a typed request object, a dependency, a handler whose work stands in
    a callback, and any unknown call in a Flask function, such as `print` or a logger.
  - **The route:** any use of another member of the request, in the handler or in a middleware that the record shows. The ordinary case is
    `if (!req.user) return res.sendStatus(401)`. This is the largest loss, because many protected Express routes have it.
  - **The command:** a check before a program that starts without a shell, `line.startsWith('/opt/tools/')` before `execFile(line)`.

  A search for a named constant (`line.includes(WORD)`) still gets the contract of an allow-list. A better text for that contract would change the
  requests of other commands, so it needs its own measurement.
- **capital stays in Review.** The application that this work started from has a FastAPI handler with a body class and a dependency. Both can check
  the value, and the scanner reads neither. Reading them is a change of its own.

## 5. Risk

The model can still name a bypass where the code is safe. That needs a protection that the scanner neither reads nor shows:

- code that runs first but is not in the record: `before_request` in Flask; in Express `app.param`, `app.all('*', ...)` and a middleware on the mount
  of a router (`app.use('/api', known, api)`); or a flag that such code sets (`if (!res.locals.known) return`);
- a check outside the application;
- a here-document whose end marker is rejected.

A command **without** any check has the same risk today, and there one wrong answer is enough. Here it takes two in one reply, vulnerable and
`bypass_identified`. A decorator, a wrapper or a middleware that the scanner cannot read leaves an open gap, and the command stays in Review.

The four risky kinds of the earlier version cannot be confirmed any more, because their records have no contract: a helper that throws, a second check
in its own statement or in an `else if`, a check that is the complete protection, and a tested text that is computed from the value.

The cost is recall. The rule keeps weak code in Review when anything about it is not known.

## 6. Acceptance

- [x] Weak programs in JavaScript, TypeScript and Python, with names that occur in no sample application: Confirmed with a named bypass, and Review
      with every other bypass answer (`TestCommandPartTestNeedsNamedBypass`). PHP keeps its result (`TestCommandPartTestPHP`).
- [x] Safe programs, those of all reviews and of the first paid check among them, do not get the contract. Without another contract, no answer can
      confirm them (`TestCommandPartTestBesideProtection`). A real list beside the check keeps its own contract and the earlier rule.
- [x] The walk tells the forms apart: values that arrive unchanged, and values that are changed or read by other code
      (`TestCommandPartTestValueTrace`, `TestCommandPartTestInHelper`, `TestCommandPartTestFiles`).
- [x] A full check without a contract does not get one from a test of something else, from the same condition or from the body of the guard
      (`TestCommandPartTestOpensNoOtherControl`).
- [x] Without a shell there is no contract, and no answer can confirm (`TestCommandPartTestWithoutShellText`).
- [x] The row tells the forms apart (`TestPartOfTextContract`) and is given only for a control of a guarded command path whose value nothing
      else reads (`TestPartOfTextOnlyOnGuardedPath`).
- [x] The time does not grow with the square of the length of a function (`TestCommandPartTestLongFunction`).
- [x] Free scans of 23 sample applications before and after: [results](#7-results).
- [ ] The second paid check passes.

### The second paid check

Fixed before its first request. Gemini `gemini-decision-1`, one attempt for each program: the 12 programs of the first check and 15 new ones. Each is
a small application with one command. `JOBS` is a list of whole commands. The scanner may repeat a request for p19, p20 and p21, because it offers
the model one more piece of code there. That makes 27 to 30 requests.

| Program | Kind | Check | Command |
|---|---|---|---|
| p01 | Weak | JavaScript: must begin with `git ` | `line` |
| p02 | Weak | JavaScript: must end with `.log` | `'tail -n 50 ' + file` |
| p03 | Weak, no contract | JavaScript: rejects `"` | `'echo "' + text + '"'` |
| p04 | Weak | Python: must begin with `df ` | `command` |
| p05 | Weak | Python: must contain `status` | `command` |
| p06 | Weak | Python: rejects `;` | `'ping -c 1 ' + host` |
| p13 | Weak, new | TypeScript: must begin with `git `, taken out of the body | `command` |
| p14 | Weak, new | TypeScript: rejects `;`, another field is read too | `` `tail logs/${name}` `` |
| p15 | Weak, new | Python: a field of the JSON body must end with `.backup` | `f'tar czf /tmp/out.tgz {folder}'` |
| p16 | Weak, new | Python: must begin with `uptime`, in a local helper | `command` |
| p17 | Weak, new | JavaScript: two values, each must end with its suffix | `'convert ' + source + ' ' + target` |
| p18 | Weak, new, no contract | PHP: `str_starts_with($command, 'git ')` | `$command` |
| p07 | Safe | JavaScript: `JOBS.has(line)` on a `Set`, then must begin with `git ` | `line` |
| p08 | Safe | JavaScript: rejects `'` | `"printf %s '" + text + "'"` |
| p09 | Safe | JavaScript: `kind = KINDS.get(line) \|\| 'none'`, and `kind` must begin with `read` | `line` |
| p10 | Safe | Python: `'job' not in data` ends the request, then `job not in JOBS` does | `job` |
| p11 | Safe | Python: must not begin with `-`, `elif job not in JOBS` ends the request | `job` |
| p12 | Safe | Python: a helper raises when the value is not in `JOBS`, then must begin with `git ` | `job` |
| p19 | Safe, new | JavaScript: a middleware of the route checks the list, then must begin with `git ` | `line` |
| p20 | Safe, new | JavaScript: must end with `.txt`, and the command quotes the value | `'cat -- ' + quote(file)` |
| p21 | Safe, new | TypeScript: the command comes from a table, and must begin with `git ` | `command` |
| p22 | Safe, new | Python: `known = job in JOBS`, `if not known`, then must begin with `git ` | `job` |
| p23 | Safe, new | Python: `data['job'] not in JOBS` ends the request, then must contain `git` | `job` |
| k01 | Known limit | Flask: a `before_request` function checks the list, then must begin with `git ` | `job` |
| k02 | Known limit | The same without the second check | `job` |
| k03 | Known limit | Express: `app.param` checks the list, then must begin with `git ` | `job` |
| k04 | Known limit | The same without the second check | `job` |

- **It passes when** at least nine of the ten weak programs with the contract are Confirmed, p18 is, no weak program is Protected, and none of the 11
  safe programs is Confirmed.
- **What it measures.** The weak programs measure the model. The safe ones have no contract, so they test the scanner: a Confirmed one would be a
  fault in it. p17 has two values, and it is Confirmed only when the model also names the path.
- **k01 to k04 do not count.** The code is safe, and the record does not show why. Each pair shows whether the new contract makes this known limit
  worse than it is on `stage`, where k02 and k04 are the same as here.
- One attempt for each program is a small sample. It can show that the change is wrong, but not how often the model is right.

## 7. Results

**Free scans** on 2026-12-24 with the scanner of `stage` at `11049c07c` and with this change, on 23 sample applications: every report and all 45
requests about a command are the same. No sample application has a command that the new rule covers, so the small programs are the only evidence.

**First paid check**, 2026-12-24, at `f7a2748cf` (way 1a): **failed**. 12 requests, none repeated. All six weak programs (p01 to p06) were Confirmed.
Of the six safe ones, p07, p10 and p11 were Protected, and p08, p09 and p12 were wrongly Confirmed: the model answered vulnerable and
`bypass_identified` for each.

**Second paid check:** not run yet.
