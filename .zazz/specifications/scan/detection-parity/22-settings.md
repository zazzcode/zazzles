# 22 — Weak settings in code and deployment files

Branch `scan-settings`, base `scan-state-exposure`. Wave 5. Pattern 24.
Parent: [plan](README.md) · [shared contract](contract.md)

Shorter. The checks exist; this file says how each language reads them.

## 1. Capability

Session cookie flags, debug mode, switched-off CSRF protection, directory listing and deployment files are read for every project, whatever its language.

## 2. Behavior

1. **Deployment files** (`deployconf`: Dockerfile, Apache, nginx, cron, deployed environment files) run once for each project from the pipeline, not from PHP. PHP records keep their IDs and requests. Other languages get a record when a check applies to them; `session_authenticated` and similar joined facts come from [16](16-entry-access.md).
2. **Cookie flags by the standard.** `HttpOnly`, `Secure` and `SameSite` are defined by the cookie standard. An option or setting with the name `httpOnly`, `http_only`, `HTTPONLY`, `secure` and the literal `false`, inside a call or setting that writes a cookie or configures a session, is the fact, in any package. Whether it is the session cookie is a joined fact: the same
   call names a session, or the value is a caller value of 16. Without it the record is Review.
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

## 5. Measurement

At most 60 requests, with 20 safe forms, standard pass rule.

## 6. What stays specific, and why

The names of settings that a framework defines in a file or a settings object: Symfony YAML, Flask and Django settings. Nothing in the project's code says what they mean. Three new entries for Python are planned in the register. `serve-index` stays, because the package itself makes the listing.

## 7. Out of scope

A candidate for each written cookie and the code that reads it back: issue 212 builds on this file. Missing headers, committed secrets, container user.

## 8. Change log

- 2026-12-15 · Drafted. About 36 counted files.
