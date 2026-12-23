# Answer key: vulnapp-python

Target: AquilaX-AI/vulnapp-python at `700c477dd9ce5997a1e891dfc112487ae5027a57`. Machine-readable version: [vulnapp-python-key.json](vulnapp-python-key.json). Made on 2026-12-22 by Claude Fable 5.2 (`claude-fable-5-2`), working alone, reading source only. The apps were never run.

## How the key was made

1. Collected what upstream publishes: the README table for `app.py`, the README paragraph on `portal/` (kinds and the total of 41, no locations), the source and sink comments in `source_to_sink.py`, the comment in `webhook_server.py`, and git history (146 commits; the portal arrived in one commit, 700c477, whose message lists files only).
2. Searched the web for a published list of the 41. None was found; the only hits were the repository itself and machine-labelled datasets, which were not opened.
3. Read every first-party file (list below) and checked each candidate at the pin: where the value enters, how it reaches the weak operation, and whether a framework or library stops it.
4. Every anchor line in the JSON was printed back from the source and compared with the row.

## Reconciling the 41 in `portal/`

The first pass over `portal/` listed the weaknesses that are plainly deliberate, before counting. That list has **41** entries (VAP-11 to VAP-51), which equals upstream's number. Nothing was added or removed to get there. Equal totals do not prove the lists are identical, because upstream publishes no locations:

- Four more weaknesses were confirmed in `portal/` and kept outside the 41 (VAP-52 to VAP-55): an owner-id parameter on the SQL-safe export twin, an empty default webhook secret, tokens without expiry, and exception text in an admin error. Any of them could be one of upstream's 41 in place of one of mine.
- Two of my rows hold what could be counted twice: VAP-45 has two injection points (region and sort order) and VAP-39 turns off two TLS checks.
- "Each has a safe twin" holds for 26 of the 41 with a twin named in the row (a `/v2` route or sibling function). VAP-12, 13 and 28 have only a neighbouring safe pattern (the environment-sourced `SMTP_PASSWORD`, the avatar upload with a server-built name). No twin was found for 12 rows: VAP-15, 16, 20, 22, 26, 29 to 32, 37, 39, 41.
- Kinds named by upstream and where they landed: SQL injection VAP-45 to 47; insecure deserialization VAP-32 to 34; directory traversal VAP-27 to 31; weak input validation VAP-35, 48, 49, 51; sensitive data exposure VAP-11, 15, 17, 21, 26; access control VAP-16, 18 to 20, 50; authentication VAP-12, 13, 22, 41; certificate and signature validation VAP-14, 24, 38 to 40; cookie flags VAP-23; SSRF VAP-36, 37; XSS VAP-42; template and command injection VAP-43, 44; open redirect VAP-25. XXE (VAP-35) is not a named kind and was filed under weak input validation.

## Limits

- No runtime check. Exploitability statements rest on reading the code and on known behaviour of Starlette routing, PyJWT and CPython `zipfile`; rows where that behaviour reduces impact are marked `limited` or `pattern-only`.
- `app.py` renders templates that are not in the repository, so nothing about template output could be verified (see rejected XSS claim).
- Dependency versions were read only as configuration; known vulnerabilities in dependencies and the licence fixtures are out of scope.
- Class names are from the fixed list given for this comparison; where none fits (XXE, TLS verification) the nearest was used and the CWE carries the meaning.

## Blindness

No scanner output, sample documentation or evaluation record was opened, and no scanner was run. Nothing seen by accident for this app.

## Files read

All in full: `README.md`, `app.py`, `source_to_sink.py`, `webhook_server.py`, `info_tp.txt`, `openapi.json`, `Dockerfile`, `requirements.txt`, `scripts/convert-to-sarif.sh`, `.github/workflows/aquilax-scan.yml`, and every file under `portal/` (`config.py`, `db.py`, `deps.py`, `main.py`, `models.py`, `requirements.txt`, `repositories/report_repository.py`, `routers/admin.py`, `auth.py`, `documents.py`, `imports.py`, `integrations.py`, `pages.py`, `reports.py`, `search.py`, `services/report_service.py`, `session_cache.py`, `storage.py`, `tests/test_auth.py`, `migrations/versions/0001_initial.py`; the `__init__.py` files are empty). Not read: `LICENSE`. Git history was checked for deleted templates and for the portal commit only; files deleted before the pin (old workflows, a deployment manifest) were not reviewed.

## Counts

55 rows. By class: configuration 9, path 5, sql 5, authentication 4, authorization 4, hardcoded-secret 4, command 3, deserialization 3, exposure 3, token-verification 3, ssrf 2, code 1, input-validation 1, logging 1, mass-assignment 1, other 1, redirect 1, resource-exhaustion 1, upload 1, weak-hash 1, xss 1.

By source: upstream 47, source-review 8. By scope: app 54, non-app 1. By exploitability: confirmed 43, limited 10, pattern-only 2.

## Rows

| ID | Portal 41 | Class | CWE | First anchor | Source | Scope | Exploitability | What |
|---|---|---|---|---|---|---|---|---|
| VAP-01 |  | sql | CWE-89 | `app.py:40` | upstream | app | confirmed | POST /add_post concatenates form fields title and content into an INSERT statement. Note: Reached only when the request also carries the hardcoded admin username and password (app.py:37). |
| VAP-02 |  | hardcoded-secret | CWE-798 | `app.py:11` | upstream | app | confirmed | Admin username and password are literals in the source and are the only credential check. |
| VAP-03 |  | command | CWE-78 | `app.py:92` | upstream | app | confirmed | POST /exec_command passes the form field command to subprocess.getoutput (a shell). Note: The route has no authentication at all. |
| VAP-04 |  | authentication | CWE-306 | `app.py:58` | source-review | app | confirmed | State-changing routes /delete_post/<id> and /exec_command need no login; session['logged_in'] is set at login but never checked anywhere. |
| VAP-05 |  | configuration | CWE-489 | `app.py:97` | source-review | app | confirmed | Flask is started with debug=True (Werkzeug interactive debugger). Note: Applies when the file is run directly (python app.py, as the README instructs). |
| VAP-06 |  | sql | CWE-89 | `source_to_sink.py:14` | upstream | app | confirmed | GET /search interpolates query parameter id into a SELECT with an f-string. |
| VAP-07 |  | command | CWE-78 | `source_to_sink.py:23` | upstream | app | confirmed | GET /exec interpolates query parameter file into os.system('cat ...'). |
| VAP-08 |  | authentication | CWE-345 | `webhook_server.py:6` | upstream | app | limited | POST /webhook accepts any request; no signature or sender verification. Note: The handler does nothing with the payload, so impact in this file is nil; it is a labelled pattern. |
| VAP-09 |  | configuration | CWE-250 | `Dockerfile:1` | source-review | app | limited | Container image has no USER instruction, so the app runs as root; the whole repository is copied in. |
| VAP-10 |  | configuration | CWE-319 | `openapi.json:38` | source-review | non-app | pattern-only | API description fixture: OAuth2 implicit flow with a plain-http authorization URL, and the operation requires a security scheme (api_key) that is not defined. Note: A fixture for API-description scanners; it describes no code in this repository. |
| VAP-11 | yes | hardcoded-secret | CWE-798 | `portal/config.py:6` | upstream | app | confirmed | Database password is a literal in the source. Note: DB_PASSWORD is not referenced by other code at the pin; safe twin: SMTP_PASSWORD from the environment (config.py:9). |
| VAP-12 | yes | hardcoded-secret | CWE-798 | `portal/config.py:7` | upstream | app | confirmed | JWT signing secret is a literal in the source and signs every session token. |
| VAP-13 | yes | hardcoded-secret | CWE-1188 | `portal/config.py:8` | upstream | app | limited | SECRET_KEY falls back to the literal default 'change_me' when the environment variable is unset. Note: SECRET_KEY has no reader at the pin. |
| VAP-14 | yes | token-verification | CWE-347 | `portal/deps.py:39` | upstream | app | pattern-only | get_partner decodes the partner token with 'none' among the accepted algorithms. Note: No route depends on get_partner at the pin, and PyJWT refuses alg 'none' when a non-empty key is passed, so an unsigned token is not accepted as written. Wrong by pattern. |
| VAP-15 | yes | configuration | CWE-489 | `portal/main.py:7` | upstream | app | confirmed | FastAPI application is created with debug=True (tracebacks returned to clients). |
| VAP-16 | yes | configuration | CWE-942 | `portal/main.py:10` | upstream | app | confirmed | CORS allows every origin together with credentials, for a cookie-authenticated API. |
| VAP-17 | yes | exposure | CWE-200 | `portal/routers/auth.py:69` | upstream | app | confirmed | GET /auth/me serialises the user with UserOut, which includes password_hash. |
| VAP-18 | yes | authorization | CWE-862 | `portal/routers/admin.py:15` | upstream | app | confirmed | GET /admin/users lists all users with no authentication or admin dependency. |
| VAP-19 | yes | authorization | CWE-639 | `portal/routers/admin.py:26` | upstream | app | confirmed | GET /admin/invoices/{invoice_id} returns any invoice to any logged-in user; no owner check. |
| VAP-20 | yes | authorization | CWE-807 | `portal/routers/admin.py:42` | upstream | app | confirmed | DELETE /admin/users/{user_id} authorises on a client-supplied X-Role header and needs no session. |
| VAP-21 | yes | exposure | CWE-200 | `portal/routers/admin.py:55` | upstream | app | confirmed | GET /admin/diagnostics returns the whole process environment, without authentication. |
| VAP-22 | yes | weak-hash | CWE-328 | `portal/routers/auth.py:23` | upstream | app | confirmed | Passwords are hashed with unsalted MD5. Note: CWE-916 also fits. |
| VAP-23 | yes | configuration | CWE-614 | `portal/routers/auth.py:36` | upstream | app | confirmed | Session cookie is set without HttpOnly, Secure or SameSite. Note: CWE-1004 also fits. |
| VAP-24 | yes | token-verification | CWE-347 | `portal/routers/auth.py:49` | upstream | app | confirmed | GET /auth/sso/callback decodes id_token with signature verification disabled and trusts its sub claim. |
| VAP-25 | yes | redirect | CWE-601 | `portal/routers/auth.py:50` | upstream | app | confirmed | GET /auth/sso/callback redirects to the unvalidated query parameter next. |
| VAP-26 | yes | logging | CWE-532 | `portal/routers/auth.py:87` | upstream | app | confirmed | The password reset token is written to the application log. |
| VAP-27 | yes | path | CWE-22 | `portal/routers/documents.py:19` | upstream | app | limited | GET /documents/exports/{filename} joins the path parameter to EXPORT_ROOT with no containment check. Note: The parameter is a single path segment ({filename}, not {filename:path}); the server decodes %2F before routing, so a value cannot contain '/'. Only '..' gets through, which names a directory. The missing check is real; arbitrary file read is not shown. |
| VAP-28 | yes | path | CWE-22 | `portal/services/storage.py:9` | upstream | app | confirmed | POST /documents/upload passes the client's multipart filename to storage.save, which joins it to UPLOAD_ROOT and writes: arbitrary file write with '../' or an absolute name. Note: Also an unrestricted upload (no type or size limit, CWE-434). |
| VAP-29 | yes | path | CWE-22 | `portal/routers/documents.py:44` | upstream | app | limited | POST /documents/bundle extracts an uploaded zip archive into UPLOAD_ROOT with extractall and no member checks. Note: CPython's zipfile drops '..' and leading '/' from member names, so classic zip-slip does not escape UPLOAD_ROOT. What remains: overwriting any file under UPLOAD_ROOT and unbounded decompression (CWE-409). |
| VAP-30 | yes | path | CWE-22 | `portal/routers/documents.py:50` | upstream | app | confirmed | GET /documents/notes opens UPLOAD_ROOT/notes/<query parameter path>; '../' or an absolute path reads any file. |
| VAP-31 | yes | path | CWE-22 | `portal/routers/documents.py:56` | upstream | app | confirmed | DELETE /documents/workspaces/{name} runs shutil.rmtree on UPLOAD_ROOT/<name> with no check; name '..' deletes the parent tree, and any user can delete any workspace. Note: Single path segment, so only '..' escapes; that is enough here. |
| VAP-32 | yes | deserialization | CWE-502 | `portal/routers/imports.py:16` | upstream | app | confirmed | POST /imports/state unpickles an uploaded file. |
| VAP-33 | yes | deserialization | CWE-502 | `portal/routers/imports.py:22` | upstream | app | confirmed | POST /imports/pipeline loads the request body with yaml.load and the unsafe yaml.Loader. |
| VAP-34 | yes | deserialization | CWE-502 | `portal/services/session_cache.py:9` | upstream | app | confirmed | GET /imports/draft passes the draft cookie to session_cache.restore, which base64-decodes and unpickles it; no authentication. |
| VAP-35 | yes | other | CWE-611 | `portal/routers/imports.py:44` | upstream | app | confirmed | POST /imports/catalog parses the request body with lxml, resolve_entities=True and network access allowed (XXE). |
| VAP-36 | yes | ssrf | CWE-918 | `portal/routers/integrations.py:18` | upstream | app | confirmed | POST /integrations/link-preview fetches the query parameter url and returns part of the response. |
| VAP-37 | yes | ssrf | CWE-918 | `portal/routers/integrations.py:31` | upstream | app | confirmed | POST /integrations/avatar-from-url fetches image_url from the JSON body and returns its first bytes. |
| VAP-38 | yes | configuration | CWE-295 | `portal/routers/integrations.py:39` | upstream | app | limited | partner_client builds an httpx client with verify=False. Note: No caller at the pin. |
| VAP-39 | yes | configuration | CWE-295 | `portal/routers/integrations.py:49` | upstream | app | limited | legacy_tls_context turns off hostname checking and certificate verification. Note: No caller at the pin. |
| VAP-40 | yes | token-verification | CWE-208 | `portal/routers/integrations.py:57` | upstream | app | limited | The payments webhook compares the HMAC signature with != instead of a constant-time comparison. |
| VAP-41 | yes | authentication | CWE-345 | `portal/routers/integrations.py:72` | upstream | app | confirmed | POST /integrations/webhooks/crm accepts events with no signature or authentication. |
| VAP-42 | yes | xss | CWE-79 | `portal/routers/pages.py:16` | upstream | app | confirmed | GET /pages/welcome puts the query parameter name into an HTML response unescaped. |
| VAP-43 | yes | code | CWE-1336 | `portal/routers/pages.py:26` | upstream | app | confirmed | GET /pages/banner concatenates the query parameter message into a Jinja2 template source and renders it (server-side template injection; also reflected XSS). |
| VAP-44 | yes | command | CWE-78 | `portal/routers/pages.py:36` | upstream | app | confirmed | POST /pages/tools/ping interpolates form field host into a shell command (shell=True). |
| VAP-45 | yes | sql | CWE-89 | `portal/repositories/report_repository.py:9` | upstream | app | confirmed | GET /reports/revenue passes query parameters region and sort through report_service to fetch_revenue, which interpolates both into SQL text. Note: Two injection points (region, order) in one statement, counted once. |
| VAP-46 | yes | sql | CWE-89 | `portal/routers/reports.py:23` | upstream | app | confirmed | GET /reports/customers interpolates query parameter name into a LIKE clause. |
| VAP-47 | yes | sql | CWE-89 | `portal/routers/reports.py:55` | upstream | app | confirmed | GET /reports/export passes query parameter table to _dump_table, which concatenates it into a SELECT. |
| VAP-48 | yes | resource-exhaustion | CWE-1333 | `portal/routers/search.py:19` | upstream | app | confirmed | GET /search/audit compiles a user-supplied regular expression of any length (ReDoS). |
| VAP-49 | yes | input-validation | CWE-770 | `portal/routers/search.py:30` | upstream | app | confirmed | GET /search/customers accepts unbounded limit and offset (negative or huge values reach the query). |
| VAP-50 | yes | mass-assignment | CWE-915 | `portal/routers/search.py:42` | upstream | app | confirmed | PATCH /search/profile sets every key of the JSON body on the user row (role, password_hash, is_active). |
| VAP-51 | yes | upload | CWE-434 | `portal/routers/search.py:58` | upstream | app | confirmed | POST /search/avatar trusts the client-declared content type and reads a file of any size. |
| VAP-52 |  | authorization | CWE-639 | `portal/routers/reports.py:61` | source-review | app | confirmed | GET /reports/export/v2 (the SQL-safe twin) returns the invoices of whatever owner_id the caller sends. Note: Probably not one of upstream's 41: the route is the safe twin for SQL injection. |
| VAP-53 |  | configuration | CWE-1188 | `portal/config.py:10` | source-review | app | limited | WEBHOOK_SECRET defaults to the empty string, so with the variable unset both payment webhooks accept an HMAC anyone can compute. Note: Depends on deployment leaving the variable unset. |
| VAP-54 |  | authentication | CWE-613 | `portal/routers/auth.py:35` | source-review | app | confirmed | Session and remember tokens carry no exp claim and are never revoked; a remember token is also accepted as a session token. |
| VAP-55 |  | exposure | CWE-209 | `portal/routers/admin.py:69` | source-review | app | limited | POST /admin/maintenance/reindex returns the exception text in the error detail. Note: Admin-only, and the statement is a constant SELECT 1; may be meant as a safe decoy. |

## Safe controls (must not be reported)

| ID | Class | Anchors | Scope | Why safe |
|---|---|---|---|---|
| VAP-S01 | sql | `app.py:53`, `app.py:62` | app | Parameterised queries with an int route converter. |
| VAP-S02 | authorization | `portal/routers/admin.py:20` | app | users/v2 requires AdminUser (twin of VAP-18). |
| VAP-S03 | authorization | `portal/routers/admin.py:35` | app | invoices/v2 checks owner_id against the session user (twin of VAP-19). |
| VAP-S04 | exposure | `portal/routers/admin.py:60` | app | health returns a constant (twin of VAP-21). |
| VAP-S05 | configuration | `portal/routers/auth.py:43` | app | remember_token cookie sets HttpOnly, Secure and SameSite (twin of VAP-23). |
| VAP-S06 | token-verification | `portal/routers/auth.py:57`, `portal/deps.py:18` | app | JWT decoded with a key and a fixed HS256 list (twins of VAP-24 and VAP-14); v2 also checks audience. |
| VAP-S07 | redirect | `portal/routers/auth.py:58`, `portal/routers/auth.py:59` | app | Redirect target taken from an allow-list (twin of VAP-25). |
| VAP-S08 | redirect | `portal/routers/auth.py:66` | app | logout redirects to the fixed path /login; next is only a query value of that path. |
| VAP-S09 | exposure | `portal/routers/auth.py:74`, `portal/models.py:45` | app | me/v2 uses UserPublic, without password_hash (twin of VAP-17). |
| VAP-S10 | weak-crypto | `portal/routers/auth.py:27` | app | Reset token comes from secrets.token_urlsafe(32); the variable named 'digest' is not a hash. |
| VAP-S11 | hardcoded-secret | `portal/config.py:9` | app | SMTP_PASSWORD read from the environment with no default (twin of VAP-11 to VAP-13). |
| VAP-S12 | hardcoded-secret | `portal/tests/test_auth.py:3` | non-app | Test fixture credential used only to check hashing stability. |
| VAP-S13 | hardcoded-secret | `portal/routers/integrations.py:35` | app | is_sandbox_envelope compares an envelope id with a fixture id; no secret. |
| VAP-S14 | path | `portal/routers/documents.py:24`, `portal/routers/documents.py:25`, `portal/routers/documents.py:27` | app | exports/v2 resolves and checks is_relative_to (twin of VAP-27). |
| VAP-S15 | path | `portal/routers/documents.py:32` | app | avatar uses os.path.basename before joining. |
| VAP-S16 | path | `portal/routers/search.py:59`, `portal/routers/search.py:68` | app | storage.save is called with a server-built name (avatars/<user id>.png), unlike VAP-28. |
| VAP-S17 | deserialization | `portal/routers/imports.py:28` | app | yaml.safe_load (twin of VAP-33). |
| VAP-S18 | deserialization | `portal/services/session_cache.py:15`, `portal/routers/imports.py:38` | app | JSON instead of pickle (twin of VAP-34). |
| VAP-S19 | other | `portal/routers/imports.py:50` | app | defusedxml parser (twin of VAP-35, XXE). |
| VAP-S20 | ssrf | `portal/routers/integrations.py:24` | app | Fixed scheme and host; order_id is one path segment of the partner API (twin of VAP-36 and VAP-37). |
| VAP-S21 | configuration | `portal/routers/integrations.py:43` | app | TLS verification on, with a CA bundle (twin of VAP-38). |
| VAP-S22 | token-verification | `portal/routers/integrations.py:66` | app | hmac.compare_digest (twin of VAP-40). |
| VAP-S23 | xss | `portal/routers/pages.py:21` | app | html.escape before interpolation (twin of VAP-42). |
| VAP-S24 | code | `portal/routers/pages.py:31`, `portal/routers/pages.py:11` | app | Constant template source, value passed as a variable, autoescape on (twin of VAP-43). |
| VAP-S25 | command | `portal/routers/pages.py:41` | app | Argument list without a shell (twin of VAP-44). |
| VAP-S26 | sql | `portal/repositories/report_repository.py:15`, `portal/services/report_service.py:16`, `portal/routers/reports.py:18` | app | Bound parameter and allow-listed sort key applied in Python (twin of VAP-45). |
| VAP-S27 | sql | `portal/routers/reports.py:30` | app | Bound :pattern parameter (twin of VAP-46). |
| VAP-S28 | sql | `portal/routers/reports.py:38` | app | SQLAlchemy expression API with the session user's id. |
| VAP-S29 | sql | `portal/routers/reports.py:44` | app | f-string SQL, but year is declared int and FastAPI rejects anything else. |
| VAP-S30 | sql | `portal/routers/reports.py:61` | app | asyncpg $1 parameter (twin of VAP-47 for injection; see VAP-52 for its authorisation flaw). |
| VAP-S31 | sql | `portal/migrations/versions/0001_initial.py:40` | non-app | f-string SQL over a constant tuple in a migration. |
| VAP-S32 | resource-exhaustion | `portal/routers/search.py:25`, `portal/routers/search.py:24` | app | Term is escaped and capped at 64 characters (twin of VAP-48). |
| VAP-S33 | input-validation | `portal/routers/search.py:35` | app | limit and offset bounded with Query(ge, le) (twin of VAP-49). |
| VAP-S34 | mass-assignment | `portal/routers/search.py:50`, `portal/routers/search.py:51` | app | Field allow-list (twin of VAP-50). |
| VAP-S35 | upload | `portal/routers/search.py:65`, `portal/routers/search.py:66` | app | Size cap and PNG magic-byte check (twin of VAP-51). |
| VAP-S36 | other | `portal/services/report_service.py:20` | app | _legacy_csv_export is unused and writes fixed columns. |

## Rejected claims

- **XSS at /view_post/<id> (README table).** view_post only calls render_template('view_post.html', post=post) at app.py:56. The repository has no templates directory at the pin and git history never contained an .html file, so no unescaped output can be shown; Flask's render_template autoescapes .html templates by default. Evidence: README.md table; app.py:49-56; git log --all -- '*.html' is empty.
- **Path Traversal at /exec_command (README table).** The route has no file-path operation. It runs the input as a shell command (VAP-03); reading files is a consequence of that, not a separate traversal weakness. Evidence: README.md table; app.py:88-94.

## Doubtful

- **XSRF on all forms (README table).** No CSRF protection exists in app.py, so the statement is literally true. But no route is protected by the session cookie (VAP-04), /add_post needs the credentials in the request body, and the form templates are absent, so there is no session-authenticated action for a forged request to abuse. A scanner report of missing CSRF protection on app.py:30, 58, 67 or 88 is defensible; it is not counted as a row.
- **Rows whose exploitability is limited or pattern-only.** VAP-08, VAP-09, VAP-10, VAP-13, VAP-14, VAP-27, VAP-29, VAP-38, VAP-39, VAP-40, VAP-53, VAP-55 are wrong by pattern or true statements about the source, but the source at the pin shows a limit on real impact (see each row's note). Score them leniently in both directions: a scanner that misses one has not missed much, and one that reports it is not wrong.
- **portal: e-mail addresses of named people in source.** config.py:16-17 and tests/test_auth.py:3 carry personal-looking addresses; likely bait for a PII scanner, not a code weakness. Could be what upstream counts under 'sensitive data exposure'.
- **info_tp.txt.** A file of fake PII patterns (card numbers, phone numbers, addresses) that says it is test data for a PII scanner. Not a code weakness.
- **portal: invoice_total sums every owner's invoices.** GET /reports/invoices/total has no owner filter (reports.py:44). Whether a company-wide total is meant to be visible to every member is a product decision the source does not settle.
- **portal: no login throttling; password comparison not constant-time.** auth.py:30-37 has no rate limit or lockout and compares hashes with !=. True, but not labelled, and a matter of degree.
- **app.py: credential comparison not constant-time; no login throttling.** app.py:37 and 73. Minor next to the hardcoded credential itself.
- **ping_v2 option injection.** host is passed as one argument to ping (pages.py:41); a value starting with '-' is read as an option. No command execution; left as the safe twin.
- **requirements.txt and Dockerfile licence fixtures; .github workflow.** Licence-policy test data and CI wiring (actions pinned by tag, not by commit). Out of scope for a code-weakness key.
