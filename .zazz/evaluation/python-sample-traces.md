# Offline traces of three Python samples: 2026-12-25

[Shared access check](../specifications/scan/645-shared-access-check.md) · [Answer key of capital](capital-detection-guide.md) · [Python support](../../docs/scan/python-support.md) ·
[Python checks proposal](../proposals/python-checks.md)

Why does Code Scan give fewer findings for Python? Three applications were read by hand and scanned once each, without a decision model. This page holds the item numbers, the counts and the probe results that other documents cite.

## What was in scope

- **Date:** 2026-12-25.
- **Scanner:** build `v0.0.0-20261225051711-0c5277ac71f4`, commit `0c5277ac7`. That commit is **not on `stage`**. It belongs to draft [pull request 643](https://github.com/zazzcode/zazzles/pull/643) and holds the drafts below it.
- **How it ran:** `scan --analyze` on each sample, offline: no judge, no key, no network. No sample was changed or started.
- **Weaknesses:** collected from the source by one Opus agent for each sample, who also ran the scan. For capital the agent then used the [answer key](capital-key.json) to check and complete its list.
- **Counted:** weaknesses of a kind that Code Scan has in some language, and in pygoat one that it has in none (XML entities).
- **Not in the repository:** the reports of the agents, the saved scans and the probe programs. Everything that a document needs from them is on this page.

| Sample | Source | Commit | Entries | Records |
|---|---|---|---:|---:|
| capital | [Checkmarx/capital](https://github.com/Checkmarx/capital) | `70c0bfd93d83b266f8e85fb7b21509718b657ac0` | 41 | 94 |
| pygoat | [adeyosemanputra/pygoat](https://github.com/adeyosemanputra/pygoat) | `2aa4cc14f251e4a780e94e200aed6b36a5b15c21` | 294 | 189 |
| DVGA | [dolevf/Damn-Vulnerable-GraphQL-Application](https://github.com/dolevf/Damn-Vulnerable-GraphQL-Application) | `a961308c02d1fb462b192681c336b0739e432da7` | 21 | 8 |

## Result

**Of 73 weaknesses 17 have a record and 56 have none. 47 of the 56 are of a family that has no Python code at all.** Of these 47, 24 are access checks.

| Sample | Weaknesses | Recorded | Missed | Missed in a family without Python code | Of these, access checks |
|---|---:|---:|---:|---:|---:|
| capital (FastAPI) | 10 | 1 | 9 | 9 | 5 |
| pygoat (Django, small Flask applications) | 40 | 12 | 28 | 24 | 9 |
| DVGA (Flask, GraphQL, SQLAlchemy models) | 23 | 4 | 19 | 14 | 10 |
| **All** | **73** | **17** | **56** | **47** | **24** |

- No recorded weakness has a wrong entry or a wrong input, and no weakness was lost because an entry was not found.
- The families without Python code are access checks, account, exposure and mass assignment.
- "Recorded" says that a record exists. No model ran, so nothing here says what would be confirmed.

## Items

"No code" means that the family has no Python code. Paths are those of the sample at the commit above.

### capital

`CAP-01` to `CAP-21` are the numbers of the [answer key](capital-detection-guide.md), which has 21 rows. This trace counts 10 weaknesses and differs from the key in three points:

- **`CAP-09b` is added here.** The key mentions it only in the note of `CAP-09`: the old login also tells which email exists.
- **`CAP-09` counts as an access check here.** The key calls its class `inventory`.
- **Twelve rows of the key are left out.** CAP-02, 04, 10, 18 and 19 have no Code Scan family. CAP-07, 13, 14, 15, 16 and 21 are configuration, secrets and containers. CAP-20 is in the frontend.

| Item | Family | Place and function | Weakness | Result |
|---|---|---|---|---|
| CAP-01 | Access | `app/api/routes/comments.py:77`, `delete_comment_from_article` | Deletes any comment. The SQL compares the author with the author of the loaded comment, so it limits nothing | Missed, no code |
| CAP-11 | Access | `app/api/routes/articles/articles_resource.py:131`, `delete_article_by_slug` | Deletes any article, in the same way | Missed, no code |
| CAP-05 | Access | `app/api/routes/admin.py:16`, `retrieve_admin_page` | The admin page needs only a login | Missed, no code |
| CAP-12 | Access | `app/api/routes/debug.py:44`, handler of `POST /debug` | The debug page is open to every login | Missed, no code |
| CAP-09 | Access | `app/api/routes/authentication_old.py:28`, `login` | The old login returns the user of an email and never checks the password | Missed, no code |
| CAP-06 | Mass assignment | `app/api/routes/users.py:59`, `update_current_user` | Users can set their own field `admin` | Missed, no code |
| CAP-03 | Exposure | `app/api/routes/profiles.py:30`, `retrieve_profile_by_username` | Card fields in a profile. The handler adds fixed text to it | Missed, no code |
| CAP-17 | Account | `app/api/routes/register.py:43`, `register` | The sign-up tells which name or email exists | Missed, no code |
| CAP-09b | Account | `app/api/routes/authentication_old.py:28`, `login` | The old login tells which email exists | Missed, no code |
| CAP-08 | Command | `app/api/routes/debug.py:19` | A shell command from the request | Recorded |

7 of the 9 misses also pass through a repository method that Python does not follow (CAP-01, 03, 06, 09, 09b, 11, 17). In 3 the request field is only a parameter of a function that the framework runs first (CAP-01, 03, 11).

### DVGA

| Item | Family | Place and function | Weakness | Result |
|---:|---|---|---|---|
| 1 | Command | `core/views.py:211`, `ImportPaste.mutate` | Import runs `curl` in a shell | Recorded |
| 2 | Command | `core/views.py:345`, `resolve_system_diagnostics` | Runs a command of the request | Recorded |
| 3 | Command | `core/views.py:352`, `resolve_system_debug` | Runs `ps` with an argument of the request | Recorded |
| 4 | Path | `core/views.py:186`, `UploadPaste.mutate` | Writes a file under a name of the request | Recorded |
| 5 | SQL | `core/views.py:320`, `resolve_pastes` | A filter is formatted into a piece of SQL without a statement word | Missed |
| 6 | SSRF | `core/views.py:211`, `ImportPaste.mutate` | The server fetches a chosen address, through the `curl` of item 1 | Missed |
| 7 | XSS | `templates/paste.html:60` | Stored text into the live gallery | Missed |
| 8 | XSS | `templates/paste.html:132`, `:145` | Stored text into the gallery | Missed |
| 9 | Access | `core/views.py:62`, `resolve_password` | A password is returned when the request body says `identity: admin` | Missed, no code |
| 10 | Access | `core/helpers.py:21`, `get_identity` | The signature of a token is not checked | Missed, no code |
| 11 | Access | `core/views.py:148`, `EditPaste.mutate` | Edits any paste by ID | Missed, no code |
| 12 | Access | `core/views.py:167`, `DeletePaste.mutate` | Deletes any paste by ID | Missed, no code |
| 13 | Access | `core/views.py:358`, `resolve_read_and_burn` | Reads and deletes a one-time paste by number | Missed, no code |
| 14 | Access | `core/views.py:387`, `resolve_delete_all_pastes` | Deletes all pastes | Missed, no code |
| 15 | Access | `core/views.py:308`, `:317`, `:330`: `resolve_search`, `resolve_pastes`, `resolve_paste` | Reads private pastes by search, list and ID | Missed, no code |
| 16 | Access | `core/views.py:370`, `resolve_users` | Lists all users, or one by an optional ID | Missed, no code |
| 17 | Access | `core/views.py:381`, `:428`: `resolve_audits`, `audit` | Reads the audit log | Missed, no code |
| 18 | Access | `core/middleware.py:122` | A cookie that the client sets protects the console | Missed, no code |
| 19 | Account | `core/security.py:48` | Different answers for a wrong user and a wrong password | Missed, no code |
| 20 | Account | `core/views.py:99`, `:234` | Passwords stored and compared as plain text | Missed, no code |
| 21 | Exposure | `core/view_override.py:53` | Stack trace in an error answer | Missed, no code |
| 22 | Exposure | `core/helpers.py:28`, `save_file` | Exception text returned by the upload | Missed, no code |
| 23 | Logging | `core/models.py:72`, `Audit.create_audit_entry` | A password can stand in the audit table | Missed |

Items 9 to 17 depend on policy. The application has almost no login checks, so a reader can say that some of this data is public.

### pygoat

`DL` is `dockerized_labs`, `CL` is `challenge/labs`.

| Item | Family | Place | Weakness | Result |
|---:|---|---|---|---|
| 1 | SQL | `DL/sql_injection_lab/app.py:57` | SQL text from form fields | Recorded |
| 2 | Command | `DL/command_injection_lab/app.py:29` | Shell command | Recorded |
| 3 | Code | `DL/command_injection_lab/app.py:49` | `eval` | Recorded |
| 4 | Code | `DL/a9_uckv_lab/app.py:94` | `ImageMath.eval`, an evaluator of a package | Missed |
| 5 | Deserialization | `DL/a9_uckv_lab/app.py:62` | Unsafe YAML loader | Recorded |
| 6 | Deserialization | `DL/insec_des_lab/main.py:40` | Pickle of a form field | Recorded |
| 7 | Deserialization | `DL/software_integrity_lab/app.py:44` | Pickle of a cookie | Recorded |
| 8 | Path | `DL/ssrf_lab/app.py:22` | Opens a chosen file | Recorded |
| 9 | SSRF | `DL/ssrf_lab/app.py:37` | Fetches a chosen address | Recorded |
| 10 | XSS | `DL/ssrf_lab/app.py:39` | Fetched page printed without escaping | Recorded |
| 11 | XSS | `DL/xss_lab/app.py:55` | Search text printed without escaping | Recorded |
| 12 | XSS | `DL/xss_lab/app.py:66` | User name after a weak filter | Recorded |
| 13 | XSS | `DL/xss_lab/app.py:78` | Request value inside a script | Recorded |
| 14 | Code | `DL/template_injection_lab/app.py:43` | Request text written to a template file and rendered later | Missed |
| 15 | XSS | `DL/template_injection_lab/app.py:113` | Exception text with a part of the address in a page | Missed |
| 16 | XML entities | `DL/xxe_lab/app.py:57` | External entities switched on. No language has this family | Missed |
| 17 | Exposure | `CL/bopla_lab/app.py:110`, `get_project_details` | Any project with its credentials, by ID, from a dictionary | Missed, no code |
| 18 | Exposure | `DL/sensitive_data_exposure/dataexposure/views.py:128` | Card, SSN and key of all users, without login | Missed, no code |
| 19 | Exposure | The same file, line 116 | Full card, SSN and key of the user | Missed, no code |
| 20 | Exposure | `DL/dependency_attack_lab/app.py:97` | Collected secrets, without login | Missed, no code |
| 21 | Exposure | `DL/package_injection_lab/app.py:117` | The same | Missed, no code |
| 22 | Exposure | `challenge/views.py:408` | Internal error text in an answer | Missed, no code |
| 23 | Access | `DL/broken_access_lab/main.py:35` | Admin by a plain cookie | Missed, no code |
| 24 | Access | `DL/sec_misconfig/app.py:30` | Secret by the header `X-Host` | Missed, no code |
| 25 | Access | `DL/ssrf_lab/app.py:48` | Internal page by the header `X-Forwarded-For` | Missed, no code |
| 26 | Access | `DL/auth_failure_lab/app.py:184` | Unsigned session cookie | Missed, no code |
| 27 | Access | `DL/crypto_failure_lab/app.py:63` | Unsigned cookie decides who is admin | Missed, no code |
| 28 | Access | `DL/broken_auth_lab/app.py:124` | Unsigned session token | Missed, no code |
| 29 | Access | `DL/insufficient_logging_lab/app.py:61`, `change_password` | Any password can be changed, in a dictionary | Missed, no code |
| 30 | Access | `DL/insufficient_logging_lab/app.py:74`, `change_role` | Any role can be changed, in a dictionary | Missed, no code |
| 31 | Access | `DL/sec_misconfig/app.py:95` | The caller chooses the role in a signed token | Missed, no code |
| 32 | Account | `DL/broken_auth_lab/app.py:103` | Reset token shown to the caller | Missed, no code |
| 33 | Account | `DL/auth_failure_lab/app.py:137` | The login tells which account exists | Missed, no code |
| 34 | Account | `DL/insecure_design_lab/app.py:72` | The sign-up tells it | Missed, no code |
| 35 | Account | `DL/broken_auth_lab/app.py:100` | The reset tells it | Missed, no code |
| 36, 37 | Account | `DL/broken_auth_lab/app.py:84`, `DL/insecure_design_lab/app.py:76` | Password stored as plain text | Missed, no code |
| 38, 39, 40 | Account | `DL/crypto_failure_lab/app.py:38`, `:51`, `DL/auth_failure_lab/app.py:213` | Password stored with MD5, SHA-1, SHA-256 | Missed, no code |

Item 17 is counted once, as exposure. It is also a record of someone else that an ID selects. The author of the trace expects a port of the JavaScript readers to recover about 2 of the 24, items 33 and 34.

## Expected recovery by the shared access check

**An estimate from reading the code, not a measurement.** It says what the [parked draft](../specifications/scan/645-shared-access-check.md) could find of the misses above. "Recorded" assumes its [prerequisite contract](../specifications/scan/645-shared-access-check.md#the-prerequisite-following-python-calls), whose four repairs the tables name by number. "Finding" needs a model that answers as a careful reader would, and the owner's consent. The answers in code form are those of its [question](../specifications/scan/645-shared-access-check-question.md#the-acting-call).

### capital: 9 misses

| Item | Weakness | Recorded | Finding | Basis |
| --- | --- | --- | --- | --- |
| CAP-01 | Delete any comment | Yes | Expected | `comment_id` loads the comment in a provider; the handler hands it to a repository method, which calls an object that a package made from `.sql` files. Repairs 1, 2, 3. The query compares the author with the author of the loaded comment, so a careless reader calls it limited |
| CAP-11 | Delete any article | Yes | Expected | The same with `slug`, and the same trap |
| CAP-09 | Old login returns a user without a password check | Yes | Possible | The email of the body selects a user, whose data is returned. The claim fits, but a reader may call it a login. Repairs 1, 2 |
| CAP-05 | Admin page needs only a login | No, or `used_inside_only` | No | No chosen record. A function-level check |
| CAP-12 | Debug page open to every login | No, or `used_inside_only` | No | The same |
| CAP-06 | User sets own `admin` | Yes | No | The update selects the row of the signed-in user. This question should answer `tied_to_caller`. The weakness is the written field |
| CAP-03 | Card fields in a profile | Yes | Not counted | The profile is selected and returned, but the card data is fixed text that the handler adds. A profile may be public. The weakness is the disclosed fields |
| CAP-17 | Sign-up tells which name exists | Yes | No | `used_inside_only`. Enumeration |
| CAP-09b | Old login tells which email exists | The same entry as CAP-09 | No | Enumeration |

**Two expected, three at best, of 9.** The article update, which has an owner check in its decorator arguments, is the safe twin: it must not become a finding.

### DVGA: 14 misses in families without Python code

| Item | Weakness | Recorded | Finding | Basis |
| --- | --- | --- | --- | --- |
| 11 | Edit any paste by ID | Yes | Expected | Model class whose base comes from a package, in a method of a class whose base comes from a GraphQL package. Repair 4 |
| 12 | Delete any paste by ID | Yes | Expected | The same |
| 13 | Read and delete a one-time paste by number | Yes | Expected | The same. The number is guessable; a reader may call it a secret |
| 15 | Read private pastes (list, by ID, search) | Yes, three resolvers | Possible | The code has a field `public` that the read by ID does not test. Whether pastes are private is policy |
| 16 | List all users | The resolver, through its optional `id` | Possible | The read by ID is inside the rule, the list without `id` is not |
| 14 | Delete all pastes | No | No | No request value |
| 17 | Read the audit log | No | No | No request value |
| 9 | Password for a body that says `identity: admin` | No | No | Unverified identity, no record call |
| 10 | Token signature not checked | No | No | Unverified identity |
| 18 | Console protected by a cookie | No | No | Unverified identity |
| 19, 20 | Different login answers; plain-text passwords | No | No | Account family |
| 21, 22 | Stack trace; exception text | No | No | Exposure family |

**Three expected, five at best, of 14.** Each one also needs the origin answer `outside`, because a resolver is a function entry. Item 16 counts only through its read by ID. Each resolver also writes an audit row from the request, so most of them get a record that should be answered with `creates_only` and stays in Review. That costs about one request for each resolver.

### pygoat: 24 misses in families without Python code

**None expected.** Item 17 (any project by ID) and items 29 and 30 (any password, any role) are exactly this weakness, but the records live in a dictionary of the module. With lists in memory the estimate would be three. The other 21 have no chosen record or belong to other families.

**Together: 5 expected and 8 at best, of the 47 misses.** Of the 24 access misses it is the same number. Up to 23 of the 24 routes of capital would get a record, because the token of the signed-in user reaches a lookup. 7 of the 23 hold no counted operation. Most of these should be answered with `used_inside_only`, and they stay in Review.

## Probes in JavaScript

Small Express and Apollo programs, scanned with the same build. The question: does the JavaScript authorization analyzer record the shapes of these applications?

| Shape | Code | Authorization record |
|---|---|---|
| Control: model class, call in the handler, ES import or same file | `class User extends Model {}`, then `User.destroy({ where: { id: req.params.id } })` | **Yes**, for update and delete |
| Repository class with bound SQL | `users.update(req.auth, req.body)`, and in the class `this._conn.query('UPDATE users SET … WHERE username = $4', […])` | None. The SQL call has a SQL record under the route |
| Model made by a call | `const Paste = sequelize.define('Paste', {…})`, then `Paste.destroy({ where: { id: req.body.id } })` | None |
| Model class in an Apollo resolver | `deletePaste: async (parent, args) => { await Paste.destroy({ where: { id: args.id } }) }` | None |
| Model class loaded with CommonJS from another file | `const { Comment } = require('./models')`, then `Comment.destroy(…)` | None. The cause was not traced |
| Lookup in a middleware, delete in the handler | `req.comment = await comments.byId(req.params.id)`, then `comments.remove(req.comment)` | None. The delete has no SQL record either, the lookup has one |
| Dictionary of the module | `users[req.body.username].password = req.body.new_password` | None |
| Delete all; list all | `Paste.destroy({ where: {} })`; `User.findAll()` sent as JSON | None |

## Probes in Python

A request value reaches a command in each. "Route lost" means that the command is recorded under its function, without the route and without the request value.

| Shape | Python | Other languages |
|---|---|---|
| Method of a project class: same file, other file, shared object, static method, object that the framework passes in | Route lost | Followed in the forms that were probed in JavaScript, TypeScript and PHP |
| Function with parameters after a bare `*` | Route lost | No such form |
| Command inside a function that the framework runs before the handler | Route lost | Followed in Express middleware |
| Route file with `from .views import *` | Route lost. In pygoat all 9 routes of `challenge/urls.py` | A JavaScript re-export of all names works |

## What was not verified

- **The labels.** One reader for each sample, the same agent that ran the scan. No weakness was exploited. Items can be missing.
- **The answers of a model.** None ran.
- **The build of `stage`.** The traces used the draft build above and were not repeated on `stage`.
- **Larger applications.** All three are teaching applications.
- **The probes as evidence of accuracy.** The agents wrote them after they had read the samples. They show that a shape is or is not read, and nothing about how common it is.
