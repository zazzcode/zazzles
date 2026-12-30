# 31 — Python client and redirect names

[Declared facts](index.md) · [Plan and branch](implementation-plan.md#the-contracts-and-their-slices) · [History](../../index.md#declared-facts) · 2026-12-29

## Why we need this

The Python reader keeps two maps from qualified names to keyword arguments.
It also repeats seven short redirect names in a startup index. Adding a row
can leave one of the two paths behind. Move the names and their argument
keywords together and build the index once from the rows.

Michael owns the project and this deliverable. No milestone applies. This
continues T1-5 after [contract 29](29-python-path-calls.md), using the
[existing table design](20-python-command-calls.md#d-3--the-shared-types-and-the-lookup).
Keep all matching and reporting behavior unchanged. The remaining path operations
and a change in the scope of any recognized call are separate work.

## Inventory at `8d4562d15`

A fixed-string search for each qualified name in the non-test Go code of
`scan/internal/langpy` and `scan/internal/parse` found only the uses below.
The shared parser has none. The counts in the roadmap included values.
These tables have 24 keys.

| Names | Keyword | Reader |
| --- | --- | --- |
| `ftplib.FTP`, `ftplib.FTP_TLS`, `smtplib.SMTP`, `smtplib.SMTP_SSL`, `smtplib.LMTP` | `host` | `http_clients.go` |
| `poplib.POP3`, `poplib.POP3_SSL`, `imaplib.IMAP4`, `imaplib.IMAP4_SSL`, `telnetlib.Telnet`, `asyncio.open_connection` | `host` | `http_clients.go` |
| `socket.create_connection` | `address` | `http_clients.go` |
| `xmlrpc.client.ServerProxy`, `xmlrpc.client.Server` | `uri` | `http_clients.go`. Only the latter skips short-name indexing in `dangerous_calls.go`. |
| `urllib.robotparser.RobotFileParser` | `url` | `http_clients.go` |
| `flask.redirect` | `location` | `code_redirect.go` and the separate response case in `frameworks.go` |
| `django.shortcuts.redirect` | `to` | `code_redirect.go` |
| `django.http.HttpResponseRedirect`, `django.http.HttpResponsePermanentRedirect` | `redirect_to` | `code_redirect.go` |
| `starlette.responses.RedirectResponse`, `fastapi.responses.RedirectResponse` | `url` | `code_redirect.go` |
| `aiohttp.web.HTTPFound`, `aiohttp.web.HTTPMovedPermanently`, `aiohttp.web.HTTPSeeOther` | `location` | `code_redirect.go` |

The index in `dangerous_calls.go` holds the last part of each redirect name
as a literal. It already walks the client map at startup and checks full names
when the short name misses. Keep all three uses. The keyword lookup in
`redirect_start.go` also reads the redirect map. Preserve the reader's import
and shadow checks, argument precedence, saved labels and exact matches.

## Files and design

- In `scan/internal/analysispacks`, name the existing `ssrf` and `redirect`
  families in `declared_facts.go`. Add typed rows in `declared_facts_python.go`.
  Store the exception for short names on the client row. Share the Flask
  spelling with the response case. Add two inventory entries to
  `declared_facts_test.go` and check allocations in `declared_facts_python_test.go`.
- In `scan/internal/langpy`, use the rows in the five files above. Keep
  enumeration at startup and each lookup to one map read. First add
  `destination_names_test.go` on the original reader.
- Register this contract in the plan and both indexes linked above.

## Acceptance and review

1. Pin the 24 names, argument keywords, index membership and misses with
   independent expectations. Include the Flask response, prefix evidence and
   the qualified client call omitted from the short-name index. Run the tests
   on the original reader and keep them unchanged after the move. Check the
   existing call and redirect tests.
2. Require the [scoped names check](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word),
   no new exceptions, the unchanged architecture golden and zero allocations
   on hits and misses. Record words added and removed.
3. Follow the [owner's Track 1 decision](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures).
   Compare the in-worktree `scan/internal/langpy/testdata` projects with
   `TestCompareApplications` in equal mode and byte for byte. Time alternating
   runs and investigate any slower median. External projects remain unmeasured.
4. Run affected packages normally and under race. Build, vet and check the
   documentation. Preserve all scanner expectations and CI selection. Record
   results in the run log. Review both tables and every consumer independently
   under the [PR process](../../../standards/pr-process.md#review-passes-run-in-series).

## Implementation and review change log

The reader tests in `059911a3f` passed twice before and after the move.
The startup index now derives all seven redirect spellings from the table.
The word `redirect` still names the family in `code_redirect.go` and
`named_responses.go`. The other six short names, the 24 qualified names
and the keywords `uri` and `redirect_to` left the word inventory. No word
or exception was added.

The redirect reader now gets the keyword from the same lookup that identifies
the call. The client reader checks the short-name index before looking up a
qualified name, as on the original reader. The family tags refer to existing
entries in `families.go`. Neither table changes which calls are recognized.

[Pass 1 of #964](https://github.com/zazzcode/zazzles/pull/964#issuecomment-8201759630) found two package-only
tags with exported names and a long test. The tags are now private to
`analysispacks`. The test indexes its results in a helper. The case matrix,
indexing logic and assertions are unchanged. The revised tests passed twice
on the original production sources from `059911a3f` with a Go overlay and
twice on the current reader.
