# Python checks: one check for all languages, Language Adapters where they are needed

**Draft for the owner · 2026-12-24 · Code Scan.** Nothing here is approved or built.

The [Language Modules proposal](language-modules/README.md) explains where these readers would run. Its [64-case study](language-modules/evaluation.md) measures caller evidence separately from the missing check families counted here.

## Decision requested

1. **Close the Python gap by binding checks that exist or are specified,** before inventing new ones. 89 of the 138 Python weaknesses that have no check fit one of these.
2. **Build them on [Language Adapters](language-adapters.md),** the one pattern for language-specific parts in every language.
3. **Start with two steps, then measure:** [arguments of a call](#the-order), then settings. Of 20 known Python weaknesses of these two kinds, [8 or 9 can become Confirmed](#what-the-first-two-steps-can-reach).
4. **Decide separately about checks that no plan has,** above all secrets in the code, which you put out of scope on 2026-12-15.

## The gap

Code Scan detects 62 of 256 known weaknesses in two Python applications, where the other scanners detect 58 to 87. 138 of the 194 misses have no check for their kind
([the runs](../evaluation/code-scan-runs-20261223.md)). They fall into four groups:

| Group | Known Python weaknesses | What is missing |
|---|---:|---|
| **A. The check exists** for JavaScript or PHP | 72 | Python does not deliver the facts |
| **B. The check is specified,** for all languages, and not built | 17 | The build |
| **C. No plan** | 43 | Your decision, then a specification |
| **D. Left out** of this proposal | 6 | Race conditions, framing of pages, limits of a list |

**Read the numbers as an upper limit.** A weakness counts here when its *kind* fits a check. Whether each one is then recorded and confirmed, only a scan can tell. 106 of the 138 stand
in our own Django lab, which lists most weaknesses twice, in two ways of writing. So 32 of them come from code that is not ours.

### By check

"Others" is the best single result of Semgrep CE, OpenGrep, Bearer and tuned CodeQL on the same rows.

| Group | Check | Python rows | Others | Where it is specified |
|---|---|---:|---:|---|
| A | Who may read or change a record, and who may call a route | 25 | 0 | Parity [15](../specifications/scan/detection-parity/package-2-records-and-access/15-record-operations.md), [16](../specifications/scan/detection-parity/package-2-records-and-access/16-entry-access.md), [18](../specifications/scan/detection-parity/package-2-records-and-access/18-record-access.md) |
| A | Account enumeration and password recovery | 12 | 1 | Parity [24](../specifications/scan/detection-parity/package-3-check-families/24-account-flows.md) |
| A | Internal state, errors or credentials in a response | 11 | 1 | Parity [21](../specifications/scan/detection-parity/package-3-check-families/21-state-exposure.md) |
| A | Weak settings: debug mode, cookie flags | 10 | 3 | Parity [22](../specifications/scan/detection-parity/package-3-check-families/22-settings.md) |
| A | Fields that the request may write | 9 | 2 | Parity [19](../specifications/scan/detection-parity/package-3-check-families/19-field-writes.md) |
| A | How a password is stored | 5 | 2 | Parity [20](../specifications/scan/detection-parity/package-3-check-families/20-credential-storage.md) |
| B | Arguments of a call: certificate checks off, token algorithms, XML entities, any origin | 10 | 5 | Shared code [10](../specifications/report-shared-code-middleware/10-call-options.md) |
| B | Change from another site (CSRF) | 5 | 4 | Shared code [12](../specifications/report-shared-code-middleware/12-cross-site-change.md) |
| B | No limit on login attempts | 2 | 0 | Shared code [13](../specifications/report-shared-code-middleware/13-login-attempts.md), Poor practice only |
| C | Secrets in the code or in deployment files | 13 | 3 | [Issue 426](https://github.com/zazzcode/zazzles/issues/426), no specification |
| C | Missing or weak check of a token, signature or session | 10 | 1 | None |
| C | The request picks the fields of a query | 8 | 7 | None |
| C | Text for logs, tables or format strings | 6 | 2 | None |
| C | Search patterns from the request | 3 | 2 | None |
| C | Container and API description files | 3 | 1 | None |

The largest row is also the one where every other scanner finds nothing. It is the hardest too, see [Risks](#risks).

## The design

One check, one question and one kind of fact serve all languages. Where a language writes something in its own way, a **Language Adapter** reads it. The architecture, the rules and the place in the code are in the
[Language Adapters proposal](language-adapters.md) and are not repeated here.

The same weakness in three languages:

```python
app.run(debug=True)                              # Python: a keyword argument
```
```js
start(app, { debug: true })                      // JavaScript: a key of an object
```
```php
$kernel = new Kernel('prod', debug: true);       // PHP: a named argument
```

Three small adapters read three forms. One shared function saves the same fact: *an argument named `debug` with the value true, in this call*. One check asks one question about it. A fourth language later needs
its adapters, and no new question, status or repair advice.

### Which facts Python lacks

"Yes" means that code for this fact exists, often for a few frameworks only. It does not mean that all forms are read. This is a list of facts, not of adapters: one adapter can serve several facts.

| Fact | Used by | JavaScript, TypeScript | PHP | Python |
|---|---|---|---|---|
| Arguments of a call, as written | Arguments of a call; cookie flags | No | No | **No** |
| Settings in code | Weak settings | Yes | Yes | **No** |
| Settings in deployment files (shared code, no adapter) | Weak settings | No | Yes | **No** |
| Meaning of a stored field (credential, role, owner) | Password storage, written fields, responses, access | Yes | Yes | **No** ([issue 445](https://github.com/zazzcode/zazzles/issues/445)) |
| Digest applied to a password | Password storage | Yes | Yes | **No** |
| State, error or credential in a response | Responses | Yes | Yes | **No** |
| Names of written fields | Written fields | Yes | Yes | **No** |
| Record that an operation reads or changes | Access, account lookup | Yes | Yes | **No** |
| Checks that run before a handler | Access, login attempts, cross-site change | Yes | Yes | **No** |

## The order

Smallest and firmest first. Each step ends in a usable state, and you can stop after any of them.

| Step | What | Python rows, at most | Needs first | Paid requests, at most |
|---:|---|---:|---|---:|
| 1 | **Arguments of a call** (10a, then 10b), in three languages | 10, and 3 in JavaScript | [Issue 328](https://github.com/zazzcode/zazzles/issues/328), still open. Steps 1 to 4 of [Language Adapters](language-adapters.md#how-to-get-there), if you approve them | 250 |
| 2 | **Settings** in code and in deployment files | 10 | Step 1, and the fix [S11](../specifications/scan/detection-parity/standalone-fixes.md#s11-deployment-files-read-in-every-project). The plan also names 16 | 60 |
| | **Stop and measure,** see below | | Your word on the scan | About 160 |
| 3 | **Meaning of stored fields,** then password storage and responses | 16 | Issue 445. The plan also names 14 and 15 | 140 |
| 4 | **Fields that the request may write** | 9 | Step 3. The plan also names 15 and the result of [17](../specifications/scan/detection-parity/package-2-records-and-access/17-experiment-access-and-fields.md) | 120 |
| 5 | **Cross-site change and login attempts** | 7 | Steps 1 and 3 | 100 |
| 6 | **Access and account flows** | 37 | Step 3, and first the paid experiment 17 (490 requests) | 290 and the experiment |

The caps of steps 1 to 6 come from the specifications. The number for the measurement is what the two Python applications took on 2026-12-23. New records will add to it.

**Steps 2 to 4 and 6 need shorter specifications.** The parity plan builds them on packages 1 and 2, above all on specification 15, and its [contract](../specifications/scan/detection-parity/contract.md#2-performance) allows no
new code that follows values before 03a. To go first, each needs a smaller version: *Python at the level that JavaScript and PHP have today*, and what depends on the missing parts stays Review. That version is written and
reviewed before it is built. Step 1 does not belong to that plan and is not held up by it.

**One weakness, one owner.** A cookie flag in a call could be found by both of the first two steps. Step 1 saves the calls in the three places that specification 10 names, and knows no setting by name. When step 2 is
built, a cookie flag that it reports gets no second finding for the same claim at that line. Other claims of that line stay, such as a flag that is missing.

### What the first two steps can reach

I compared the 20 known places with the text of specifications 10 and 22:

| Python places | Result |
|---:|---|
| 5 | Step 1 saves them, and they can become Confirmed: a request value goes into the call |
| 3 | Step 2 saves them, and they can become Confirmed if its specification allows that for Python as it is for PHP today: debug mode is switched on |
| 3 | Step 1 saves them, as Poor practice or Review at most: cookies without flags |
| 1 | Unclear whether step 1 saves it, and Review or Poor practice at most: options given where a class is registered |
| 1 | Unclear, and Confirmed is possible: a setting with a default from the environment |
| 7 | **Not reached:** connections without certificate checks that no request value enters (2), response headers that are assigned (2), a debug mode that only the environment switches on, an open list of hosts, and a cookie setting that is missing in a settings file |

So 8 or 9 can become Confirmed. Whether the specifications should also reach some of the 7 is decided when each is prepared, by a general rule and not for these places.

### Stop and measure, after step 2

Written down before anything is built:

- **Go on when** at least 6 of the 8 places that can become Confirmed are Confirmed, at least 9 of the 11 clear places have a record, at least 9 of 10 new Confirmed places are real, and no finding of 2026-12-23 is lost.
- **Otherwise** find out whether the reading or the question failed, and decide with you before step 3.
- **Also scan Python code that nobody used during development.** Our lab cannot show how well this works elsewhere. Which application, and what it may cost, is your decision.

The people or agents who build these parts do not get the answer keys. This proposal uses the keys only to choose which checks come first, and names no code from them.

## What this changes in existing plans

- **[Detection parity](../specifications/scan/detection-parity/README.md)** keeps its specifications. Its order changes: the Python families are in package 3, behind packages 1 and 2. JavaScript and PHP have these checks without those
  packages, so Python can get them at the same level first, with the shorter specifications named above. What is general in packages 1 and 2 still comes later and replaces code. Its paid checks name `gpt-6-luna` and need the standard model of today, Gemini.
- **[Shared code, steps 10, 12 and 13](../specifications/report-shared-code-middleware/README.md)** keep their specifications. You wanted 13 right after 07. This proposal puts 10 first because 10 brings more Python rows. If you want 13 first, only the order changes.
- **[Draft pull request 616](https://github.com/zazzcode/zazzles/pull/616)** changes how open calls reach the model. Step 1 starts from `stage` and compares its files with that draft first.

## Risks

| Risk | Answer |
|---|---|
| Access checks (step 6) fail as they did before: a general question about reachable records found 16 and 20 of 32, where 80% was asked ([record reach](../learnings/detection-generalization/record-reach.md)) | That is why they come last and start with an experiment. If it fails, the records show the facts and stay in Review |
| More false positives. Today 93% of the confirmed places are real | The limit of 9 in 10 above. [Loosening our rules](../learnings/detection-generalization/overruled-answers.md) is not a way to more detections |
| Good numbers only on our own lab | The scan of unused code, and the numbers of the lab are shown apart |
| Adapters become the list of forms that we dropped before | The [design principles](../standards/design-principles.md#4-nothing-fragile): when a third review still finds a new form, the approach changes |
| Many new Review records | Each step reports how many it adds |

## Other ways, and why not

- **Write Python rules as Semgrep does.** Fast for secrets, certificates and debug mode. On these 138 weaknesses the best other scanner detects 25. Such rules name the library, and they are upkeep for good.
- **Let the model read whole files and name weak lines.** Not tested, and it stays [an open idea](../learnings/tried-and-dropped.md#not-tried-yet). It could replace adapters one day. The facts, the tests and the checks of this proposal would stay useful.
- **Finish packages 1 and 2 first,** as planned. It is cleaner and needs 19 pull requests before the first Python check.

## Decisions for the owner

| # | Decision | Recommendation |
|---:|---|---|
| 1 | Bind the existing and specified checks for Python first, in the order above, with shorter specifications ahead of packages 1 and 2 | Yes |
| 2 | Start with step 1 and approve its paid check of at most 250 requests when 10b is ready | Yes |
| 3 | Group C, which has no plan. Secrets in the code were put out of scope on 2026-12-15 | Reopen **secrets in the code** only: 13 Python rows and 3 in JavaScript, the largest row of group C. Decide on the rest after step 2 |
