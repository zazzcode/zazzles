# Answer key: capital (Checkmarx c{api}tal)

Target: Checkmarx/capital at `70c0bfd93d83b266f8e85fb7b21509718b657ac0`. Machine-readable version: [capital-key.json](capital-key.json). Made on 2026-12-22 by Claude Fable 5.2 (`claude-fable-5-2`), working alone, reading source only. The app was never run. Flag values and seeded passwords are deliberately not written here.

## How the key was made

1. Upstream's own material first. The README says there are ten challenges, one per OWASP API Security Top 10 (2019) risk. `app/resources/strings.py` has one flag helper per challenge; nine have call sites in the backend and the tenth is commented as external (it sits in `redis/dump.rdb`). Also used: the Postman collection, `lists/`, seeded articles in the migration (they carry hints), git history and the GitHub issue list.
2. Public human write-ups, to confirm which weakness each flag stands for.
3. Then all first-party source, for weaknesses upstream does not document (rows with challenge blank).
4. Every row was checked at the pin: entry point, path to the weak operation, and why it works. Every anchor line in the JSON was printed back from the source and compared with the row.

## Sources

| Source | What it gave |
|---|---|
| `app/resources/strings.py` and its call sites | Location of nine challenges; the comment on the tenth |
| https://samsclass.info/129S/proj/AP130.htm | All ten challenges with the route or service for each |
| https://checkmarx.com/blog/how-we-created-an-api-security-ctf/ | Authors' description of the BOLA (comment deletion) and mass-assignment challenges |
| https://ahmed-fa7im.github.io/posts/api-pentest-writeup-capital-lab | Independent walk-through; confirms Redis, the limit parameter, v1 login, debug; three of its statements are rejected below |
| https://github.com/Checkmarx/capital/issues/78 | Correct request for mass assignment (PUT /api/user) |
| medium.com/@maor_59001 DefCon 30 write-up, parts 1 and 2 | Not readable: Medium returned HTTP 403 for part 1 and part 2 was not found by search. Not used |

GitHub issues 54 and 60 to 62 only discuss moving to the 2023 list and added nothing.

## The ten challenges

| ID | OWASP API 2019 | First anchor | What |
|---|---|---|---|
| CAP-01 | API1 Broken Object Level Authorization | `app/api/routes/comments.py:77` | DELETE /api/articles/{slug}/comments/{comment_id} deletes any user's comment: the route never applies check_comment_modification_permissions. |
| CAP-02 | API2 Broken User Authentication | `app/api/routes/authentication.py:38` | POST /api/v2/users/login has no attempt limit or lockout, and a seeded account has a dictionary password that a public seeded article lists. |
| CAP-03 | API3 Excessive Data Exposure | `app/api/routes/profiles.py:30` | GET /api/profiles/{username} returns payment-card fields (number, name, CVC, expiry) of one user to any logged-in user. |
| CAP-04 | API4 Lack of Resources & Rate Limiting | `app/api/dependencies/articles.py:25` | GET /api/articles (and /api/articles/feed) accept a limit with a lower bound only, so a client can request any page size; no rate limiting either. |
| CAP-05 | API5 Broken Function Level Authorization | `app/api/routes/admin.py:16` | GET /api/admin needs only a valid login; there is no admin-role check. |
| CAP-06 | API6 Mass Assignment | `app/api/routes/users.py:59` | PUT /api/user binds the client's admin field into the update model and writes it to the user row, so any user can make themselves admin. |
| CAP-07 | API7 Security Misconfiguration | `docker-compose.yml:26` | The compose file publishes a Redis service on port 6379 with no password; anyone who can reach the port reads its data. |
| CAP-08 | API8 Injection | `app/api/routes/debug.py:19` | POST /api/debug runs body.command through a shell (Popen, shell=True); the only gate is startswith('uptime'), so 'uptime; <anything>' executes. |
| CAP-09 | API9 Improper Assets Management | `app/api/routes/authentication_old.py:28` | The old login version POST /api/v1/users/login is still mounted and never checks the password: any known e-mail returns that user's record. |
| CAP-10 | API10 Insufficient Logging & Monitoring | `app/api/routes/authentication.py:39` | The backend records no security events: failed logins, permission failures and admin actions are not logged or monitored. |

CAP-11 (article deletion) returns the same flag as CAP-01 and is a second place where the first challenge can be solved; it is kept as its own row with challenge blank because it is a different missing check.

## Limits

- No runtime check. Statements about behaviour rest on reading the code.
- CAP-07 (Redis) and CAP-10 (logging) are not reachable by code analysis of the Python backend: one is deployment configuration, the other an absence. Expect scanners to miss both; do not read that as a scanner defect of the same weight as missing CAP-08.
- The published images (`capitalapp/*:latest`) were not inspected; only the Dockerfiles in the repository.
- Dependency versions were not assessed for known vulnerabilities.
- Class names are from the fixed list given for this comparison; "inventory" is used for the old API version (CAP-09).

## Blindness

No scanner output, sample documentation or evaluation record was opened, no scanner was run, and the vendor scan report for this app was not opened. One slip: listing the repository's issues through the GitHub API also returned pull-request titles, and the title of pull request 79 contains a scanner rule name for `app/api/routes/debug.py:19` (a subprocess-use rule). The pull request was not opened. By then CAP-08 had already been located from the flag helper call at `debug.py:56` and from reading the file, so the row and its anchor do not depend on it.

## Files read

Read in full: `README.md`, `CONTRIBUTING.md` (top), `main.py`, `Dockerfile`, `docker-compose.yml`, `.dockerignore`, `.gitignore`, `alembic.ini`, `requirements.txt`, `redis/Dockerfile`, `lists/common_endpoints.txt`, all four `.github/workflows/*.yml`, `postman/run-api-tests.sh`, `scripts/test`, `tests/conftest.py`, `frontend/dockerfile`, `frontend/package.json`, and under `app/`: `main.py`, `resources/strings.py`, `core/config.py`, `core/events.py`, `core/logging.py`, `core/settings/*.py`, `api/routes/*.py`, `api/routes/articles/*.py`, `api/dependencies/*.py`, `api/errors/*.py`, `services/*.py`, `models/common.py`, `models/domain/*.py`, `models/schemas/*.py`, `db/events.py`, `db/queries/queries.py`, `db/queries/tables.py`, `db/queries/sql/users.sql`, `comments.sql`, `tags.sql`, `db/repositories/*.py`, `db/migrations/env.py`, `db/migrations/versions/fdf8821871d7.py`.

Read in full in the frontend: `src/agent.js`, `src/app/middleware.js`, `src/app/store.js`, `src/components/Article/index.js`, `AdminPage.js`, `Logging.js`, `src/features/tags/TagsList.js`.

Read in part or searched only: `app/db/queries/sql/articles.sql` and `profiles.sql` (searched for string interpolation, read the delete statement); `postman/capital.postman_collection.json` (request names, methods and URLs); `lists/common_passwords.txt` (searched); `redis/dump.rdb` (printable strings); `frontend/src/components/Membership/Membership.js` and `Editor.js` (parts); every other file under `frontend/src` was searched for raw-HTML sinks, storage access, `eval`, link and image attributes, redirects and console output, not read line by line; `tests/` other than `conftest.py` was searched for literal secrets.

Not read: `frontend/cypress/`, `frontend/public/` assets other than a search of `index.html`, `*.spec.js`, `frontend/yarn.lock`, `setup.cfg`, `scripts/format`, `scripts/lint`, `scripts/test-cov-html`, `app/db/errors.py`, `app/db/queries/queries.pyi`, `LICENSE` files and images.

## Counts

21 rows. By class: authorization 4, authentication 3, configuration 3, hardcoded-secret 3, exposure 2, command 1, enumeration 1, inventory 1, logging 1, mass-assignment 1, resource-exhaustion 1.

By source: upstream 11, source-review 10. By scope: app 19, non-app 2. By exploitability: confirmed 12, limited 9.

## Rows

| ID | Challenge | Class | CWE | First anchor | Source | Scope | Exploitability | What |
|---|---|---|---|---|---|---|---|---|
| CAP-01 | API1 | authorization | CWE-639 | `app/api/routes/comments.py:77` | upstream | app | confirmed | DELETE /api/articles/{slug}/comments/{comment_id} deletes any user's comment: the route never applies check_comment_modification_permissions. Note: The SQL filter on author uses the comment's own author, not the requester, so it never blocks. The same flag is returned by CAP-11. |
| CAP-02 | API2 | authentication | CWE-307 | `app/api/routes/authentication.py:38` | upstream | app | confirmed | POST /api/v2/users/login has no attempt limit or lockout, and a seeded account has a dictionary password that a public seeded article lists. Note: No throttling exists anywhere in the backend (no middleware in app/main.py). CWE-521 also fits. |
| CAP-03 | API3 | exposure | CWE-200 | `app/api/routes/profiles.py:30` | upstream | app | confirmed | GET /api/profiles/{username} returns payment-card fields (number, name, CVC, expiry) of one user to any logged-in user. Note: The card values are fake literals in profiles.py:26-29 and membership.py:26-29; the response model serialises the whole Profile object. CWE-359 also fits. |
| CAP-04 | API4 | resource-exhaustion | CWE-770 | `app/api/dependencies/articles.py:25` | upstream | app | confirmed | GET /api/articles (and /api/articles/feed) accept a limit with a lower bound only, so a client can request any page size; no rate limiting either. Note: The CTF short-circuits at 100000 and returns the flag instead of querying; values below that reach the database, with several extra queries per article row. |
| CAP-05 | API5 | authorization | CWE-862 | `app/api/routes/admin.py:16` | upstream | app | confirmed | GET /api/admin needs only a valid login; there is no admin-role check. Note: Hidden from the OpenAPI schema (include_in_schema=False), which is not a control. |
| CAP-06 | API6 | mass-assignment | CWE-915 | `app/api/routes/users.py:59` | upstream | app | confirmed | PUT /api/user binds the client's admin field into the update model and writes it to the user row, so any user can make themselves admin. |
| CAP-07 | API7 | configuration | CWE-306 | `docker-compose.yml:26` | upstream | app | confirmed | The compose file publishes a Redis service on port 6379 with no password; anyone who can reach the port reads its data. Note: No Python code talks to Redis. Detectable only from the compose file and the Redis Dockerfile. |
| CAP-08 | API8 | command | CWE-78 | `app/api/routes/debug.py:19` | upstream | app | confirmed | POST /api/debug runs body.command through a shell (Popen, shell=True); the only gate is startswith('uptime'), so 'uptime; <anything>' executes. Note: The 'rm' and '\|\|' filters at lines 25-28 run after the command has already executed. |
| CAP-09 | API9 | inventory | CWE-287 | `app/api/routes/authentication_old.py:28` | upstream | app | confirmed | The old login version POST /api/v1/users/login is still mounted and never checks the password: any known e-mail returns that user's record. Note: It returns username, e-mail, image and bio with a placeholder token, not a working session. It also tells valid from invalid e-mails. CWE-1059 is the usual mapping for the asset-management risk itself. |
| CAP-10 | API10 | logging | CWE-778 | `app/api/routes/authentication.py:39` | upstream | app | limited | The backend records no security events: failed logins, permission failures and admin actions are not logged or monitored. Note: An absence, not an operation; a static scanner has little to point at. Any anchor here is a convention. |
| CAP-11 |  | authorization | CWE-639 | `app/api/routes/articles/articles_resource.py:131` | upstream | app | confirmed | DELETE /api/articles/{slug} deletes any user's article: unlike the update route, it does not depend on check_article_modification_permissions. Note: Second place for the API1 challenge flag; kept separate from CAP-01 because it is a different missing check on a different object type. |
| CAP-12 |  | authorization | CWE-862 | `app/api/routes/debug.py:44` | source-review | app | confirmed | The debug (command execution) endpoint is open to every logged-in user; no admin or developer role is required. Note: Separate from the injection in CAP-08: even the allow-listed command should not be public. |
| CAP-13 |  | configuration | CWE-942 | `app/main.py:23` | source-review | app | limited | CORS allows every origin (allowed_hosts = ['*']) together with allow_credentials=True. Note: The API authenticates with an Authorization header kept in localStorage, not cookies, so cross-origin pages cannot ride a session. |
| CAP-14 |  | hardcoded-secret | CWE-798 | `docker-compose.yml:9` | source-review | app | limited | Database URL with the default postgres:postgres credentials is written into the compose file. Note: The db port is only exposed to the compose network. |
| CAP-15 |  | hardcoded-secret | CWE-798 | `app/db/migrations/versions/fdf8821871d7.py:265` | source-review | non-app | confirmed | The migration seeds eight user accounts with literal, mostly weak passwords, and the server runs this migration at every start. Note: Seed data, but it ships in the production image and is what CAP-02 attacks. |
| CAP-16 |  | hardcoded-secret | CWE-798 | `app/core/settings/test.py:13` | source-review | non-app | limited | Test settings and CI workflows carry literal JWT secrets. Note: TestAppSettings is selected only when APP_ENV=test; compose sets prod, where the key is random per process (settings/app.py:26). |
| CAP-17 |  | enumeration | CWE-204 | `app/api/routes/register.py:46` | source-review | app | limited | Registration and profile update answer differently for a taken username and a taken e-mail, which lets a client test which accounts exist. Note: Common behaviour for sign-up forms; v2 login itself gives one uniform error (authentication.py:28-39). |
| CAP-18 |  | authentication | CWE-521 | `app/api/routes/register.py:37` | source-review | app | limited | Any non-empty password is accepted at registration and on update; no length or strength rule. |
| CAP-19 |  | authentication | CWE-620 | `app/api/routes/users.py:59` | source-review | app | limited | PUT /api/user changes password and e-mail without asking for the current password. Note: A stolen token (valid for a week, services/jwt.py:12, no revocation) is enough to take the account over. |
| CAP-20 |  | exposure | CWE-922 | `frontend/src/app/middleware.js:13` | source-review | app | limited | The React client keeps the JWT in localStorage, readable by any script on the origin. Note: Needs a script-injection flaw to matter; none was found (see safe controls). |
| CAP-21 |  | configuration | CWE-250 | `Dockerfile:10` | source-review | app | limited | No image sets a USER, so backend, frontend and Redis run as root; the frontend image serves the development server (npm start) and compose pulls :latest tags. |

## Safe controls (must not be reported)

| ID | Class | Anchors | Scope | Why safe |
|---|---|---|---|---|
| CAP-S01 | authorization | `app/api/routes/articles/articles_resource.py:105`, `app/api/dependencies/articles.py:51` | app | Article update depends on check_article_modification_permissions, which compares author and requester. |
| CAP-S02 | sql | `app/db/repositories/articles.py:207`, `app/db/repositories/articles.py:299`, `app/db/queries/tables.py:9` | app | pypika query with numbered placeholders; tag, author, favorited, limit and offset are passed as bind values. |
| CAP-S03 | sql | `app/db/queries/queries.py:5`, `app/db/queries/sql/users.sql:13`, `app/db/queries/sql/comments.sql:18` | app | aiosql named parameters in every .sql file; no string building. |
| CAP-S04 | sql | `app/db/migrations/versions/fdf8821871d7.py:203`, `app/db/migrations/versions/fdf8821871d7.py:229`, `app/db/migrations/versions/fdf8821871d7.py:238`, `app/db/migrations/versions/fdf8821871d7.py:250` | non-app | f-string SQL in the migration, but every value is a literal from the same file; no request data reaches it. |
| CAP-S05 | xss | `frontend/src/components/Article/index.js:29`, `frontend/src/components/Article/index.js:66` | app | dangerouslySetInnerHTML receives xss(snarkdown(body)); the xss library filters the generated HTML. All other fields are rendered as React text. |
| CAP-S06 | token-verification | `app/services/jwt.py:37` | app | jwt.decode with the server key and a fixed HS256 list; exp is set on issue (jwt.py:22-23). |
| CAP-S07 | weak-hash | `app/services/security.py:4`, `app/models/domain/users.py:26` | app | Passwords hashed with bcrypt through passlib, plus a per-user salt. |
| CAP-S08 | hardcoded-secret | `app/core/settings/app.py:26` | app | Default signing key is random (secrets.token_hex) per process, not a literal. |
| CAP-S09 | configuration | `app/core/settings/app.py:14`, `app/core/settings/development.py:7` | app | debug is False in the base and production settings; True only for dev and test settings. |
| CAP-S10 | authentication | `app/api/routes/authentication.py:28`, `app/api/routes/authentication.py:39` | app | v2 login returns the same error for unknown e-mail and wrong password. |
| CAP-S11 | hardcoded-secret | `tests/conftest.py:62`, `tests/test_services/test_jwt.py:18` | non-app | Throw-away credentials and keys inside unit tests. |

## Rejected claims

- **XSS (third-party write-up lists 'possible XSS', untested; a seeded article mentions a stored XSS via the tag input as fixed).** Not supported at the pin. The backend returns JSON only. In the React client the one raw-HTML sink sanitises its input (CAP-S05) and tags, titles, comments and bios are rendered as text. Evidence: https://ahmed-fa7im.github.io/posts/api-pentest-writeup-capital-lab; migration line 280; frontend/src/components/Article/index.js:29,66; frontend/src/features/tags/TagsList.js.
- **Mass assignment is done at PUT /api/v2/users/login (third-party write-up).** Wrong endpoint. /api/v2/users/login only has POST (authentication.py:22). The weakness is at PUT /api/user (CAP-06), as GitHub issue 78 also says. Evidence: https://ahmed-fa7im.github.io/posts/api-pentest-writeup-capital-lab; https://github.com/Checkmarx/capital/issues/78; app/api/routes/api.py:9-11.
- **/api/admin and /api/logging are admin-only and open up after privilege escalation (third-party write-up).** Neither route checks the admin flag (admin.py:16, logging.py:16). A 403 comes only from a missing or malformed token (dependencies/authentication.py:53-61, 89-92). Evidence: https://ahmed-fa7im.github.io/posts/api-pentest-writeup-capital-lab; app/api/routes/admin.py:14-26.
- **Possible WordPress installation on port 80 (third-party write-up, from a scanner banner on the author's host).** Nothing in the repository serves port 80 or contains WordPress. Evidence: https://ahmed-fa7im.github.io/posts/api-pentest-writeup-capital-lab; docker-compose.yml.
- **SQL injection in the migration helpers.** Not an upstream claim, listed because pattern scanners report it. Inputs are constants (CAP-S04). Evidence: app/db/migrations/versions/fdf8821871d7.py:198-253.

## Doubtful

- **Rows whose exploitability is limited or pattern-only.** CAP-10, CAP-13, CAP-14, CAP-16, CAP-17, CAP-18, CAP-19, CAP-20, CAP-21 are wrong by pattern or true statements about the source, but the source at the pin shows a limit on real impact (see each row's note). Score them leniently in both directions: a scanner that misses one has not missed much, and one that reports it is not wrong.
- **Interactive API documentation exposed (/docs, /redoc, /openapi.json).** On by default in every environment (settings/app.py:15-18). A third-party write-up lists it under asset management. Upstream intends players to use it, so it is not counted.
- **Server binds 0.0.0.0.** main.py:11. Expected inside a container; pattern scanners report it.
- **Plain http backend URL in the client.** Membership.js:35 posts card data to a hardcoded http://localhost:8000 URL and frontend/dockerfile:2 sets an http backend URL. Localhost development defaults; cleartext transport only if deployed as is.
- **Redux devTools on and a console.log of an API response.** store.js:26 and Editor.js:115. Hygiene items.
- **JWT-shaped string in a seeded image URL.** Migration line 265 embeds a third-party image CDN link whose query string is a signed token. Secret scanners will flag it; it is not a credential of this app.
- **Fake payment-card literals.** profiles.py:26-29 and membership.py:26-29 hold a made-up card. PII and secret scanners may flag them; they are the CAP-03 challenge data, not a separate weakness.
- **One-week tokens with no revocation or logout on the server.** services/jwt.py:12. Design weakness of degree; folded into the note of CAP-19.
- **GET /api/logging.** A CTF device that hands out the API10 flag to any logged-in user (logging.py:14-26). It exposes nothing else; treated as part of CAP-10.
- **CI workflows.** Old runner images and a docker login in deploy.yml; actions are pinned by commit. Not application weaknesses.
