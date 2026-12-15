# 22 Weak settings in code and deployment files

Branch `scan-settings`, base `scan-document-databases`. Package 3, wave 1, lane A. Pattern 24.
Parent: [package 3](README.md) · [shared contract](../contract.md)

The checks exist; this file says how each language reads them. The lead completes this file in place from the merged facts, and has it reviewed, before its branch starts.

## 1. Capability

Session cookie flags, debug mode, switched-off CSRF protection, directory listing and deployment files are read for every project, whatever its language.

## 2. Behavior

1. **Deployment files** (`deployconf`: Dockerfile, Apache, nginx, cron, deployed environment files) run once for each project from the pipeline, not from PHP. PHP records keep their IDs and requests. Other languages get a record when a check applies to them; `session_authenticated` and similar joined facts come from [16](../package-2-records-and-access/16-entry-access.md).
2. **Cookie flags by the standard.** `HttpOnly`, `Secure` and `SameSite` are attributes that the cookie standard defines. The fact is structural: a key whose name, ignoring case, `_` and `-`, is one of these attributes, with a literal `false` (or `none` for `SameSite`), in an object literal or keyword arguments passed to a call into a package. No list of cookie or session packages is written.
   - A connector that knows the call, as today for `express-session`, `cookie-session` and the PHP session functions, may give Confirmed as today.
   - Any other package call with such a key gives a record capped at Review, with the package and member path. Whether the call writes a cookie is not claimed; the record says that the flag is set off in a call into this package.
   - If [29](../package-2-records-and-access/29-experiment-package-operations.md) passed and classifies such calls, its answer is shown; the cap stays.
   - Whether it is the session cookie is a joined fact: the same call names a session, or a value of the call is a caller value of [16](../package-2-records-and-access/16-entry-access.md). Without it the record is Review.
3. **Framework settings in Python**: `app.config[...]`, `app.config.update(...)`, `from_object` and `from_mapping` of a project class or module, `app.run(debug=…)`, Django settings modules, `FastAPI(debug=…)`. Read as assignments with literal values, through the value flow, with the conditions around them.
4. **An unknown framework**: a keyword `debug` with a true literal in a call to the application constructor or its start function gives the check `debug_enabled` in Review with the note that the framework is not known.
5. An absent setting is not recorded, as today.
6. **Questions and policy**: the three of today. The effect sentence of `csrf_disabled` and `debug_enabled` names Symfony and PHP (`analysispacks/configuration.go:80-98`). New records take a neutral sentence from a contract on the record. PHP text stays byte-identical.
7. The readers of `express-session` and `cookie-session` are replaced by rule 2 when the records are equal.

## 3. Cost

Files: the lists and limits of today, read once. One request for each setting, expected 0 to 4 for a typical application.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Each check in JavaScript, Python and PHP, or a written reason: Express has no debug setting |
| AC-2 | Safe: a value only under a development condition, an override with the safe value later, a test settings module, `httpOnly: false` on a cookie that carries a language choice (Review at most) |
| AC-3 | An invented session package in each language |
| AC-4 | A JavaScript and a Python project with a Dockerfile and an nginx file get the deployment checks |
| AC-5 | PHP and Symfony records and requests are byte-identical; no lost record |
| AC-6 | A cookie flag key in a call into an invented package is Review with the package named, never Confirmed, with stubbed answers at 0.99 |

AC-1 to AC-4 and AC-6 are package and judge tests; AC-5 is `recorddiff --requests`.

## 5. Measurement

At most 60 requests, with 20 safe forms, standard pass rule.

## 6. What stays specific, and why

The names of settings that a framework defines in a file or a settings object: Symfony YAML, Flask and Django settings. Nothing in the project's code says what they mean. Three new entries for Python are planned in the register. `serve-index` stays, because the package itself makes the listing.

## 7. Out of scope

A candidate for each written cookie and the code that reads it back: issue 212 builds on this file. Missing headers, committed secrets, container user.

## 8. Change log

- 2026-12-15 · Drafted. About 36 counted files.
- 2026-12-15 · Review 1: cookie flags by structure, capped at Review outside a known connector; first in lane A.
