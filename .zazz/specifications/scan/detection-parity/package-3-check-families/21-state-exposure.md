# 21 Server state, errors and credential fields in a response

Branch `scan-state-exposure`, base `scan-field-writes`. Package 3, wave 2, lane A. Patterns 22 and 23.
Parent: [package 3](README.md) · [shared contract](../contract.md)

[06](../package-1-following-code/06-functions-and-elements.md) and [07](../package-1-following-code/07-bindings-and-objects.md) carry the values; this file defines the two facts. The lead completes this file in place from the merged facts, and has it reviewed, before its branch starts.

## 1. Capability

A response that contains the environment, runtime state, an error trace, or a stored credential gives a record, at any depth of the response, in three languages.

## 2. Behavior

1. **State value**: a fact on a value, with its subject: `environment` (whole `process.env`, `os.environ`, `getenv()`), `runtime_state`, `configuration`, `stack` (`err.stack`, `traceback.format_exc()`, `getTraceAsString()`, the exception object when it is turned into text by the language). One named variable of the environment is a configured value of today and not a state value.
2. **An error value** is the parameter of a `catch`, an `except … as e`, a handler that the language or the connector calls with an error: four parameters in Express, `errorhandler` in Flask, `set_exception_handler` in PHP, or an error handler of an unknown framework registered with a function.
3. **Arrival**: a response of the connector, at any depth of objects, lists, text, templates and JSON. The record names the path inside the response. The message of an error alone is no state value: no language reports it today, and a new check is out of scope.
4. **Questions and policy**: the two of today. Contracts: the two of today for their records, and `server-state-output-v1`, neutral, for the new ones; `judge/exposure.go:23` accepts it.
5. **Credential field in a row** (existing kind, `data_exposure` with `response_fields`): an operation of 15 whose result is `sent`, where the selected columns or the model's fields contain a field that [20](20-credential-storage.md) proves to be a credential, and no listed selection removes it. `SELECT *` counts as all known fields of the container.
6. The reader of whole arguments in `langjs/exposure.go:78-132` is removed. The three ORM readers in `langjs/response_disclosure_*.go` are removed where the general way gives the same records; selection rules of an ORM that only its reader knows keep it.

## 3. Cost

Facts on values. One request for each distinct response with state or a credential field, expected 0 to 5 for a typical application. Equal requests of an error handler that serves many entries are shared.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Each subject as the whole body, inside an object, in a list, in text and in a template, in three languages |
| AC-2 | Safe: state written to a log only; one named variable; a trace sent only when a development setting holds (guard recorded); a fixed error text |
| AC-3 | Credential rows: `SELECT *`, named columns without the credential, a field deleted before sending, a projection by name, a list in memory, an invented ORM |
| AC-4 | Error handlers of a known and of an invented framework |
| AC-5 | Today's records keep their requests; no lost record |

AC-1 to AC-4 are package tests; AC-5 is `recorddiff --requests`.

## 5. Measurement

At most 80 requests, half of them safe forms, standard pass rule.

## 6. What stays specific, and why

`errorhandler`, `swagger-ui-express` and the metrics client of today produce their output themselves, so no code of the project shows it. Symfony and Twig outputs belong to their connector. An unknown diagnostic package is not recognized; its mount is listed as `unknown_package`.

## 7. Change log

- 2026-12-15 · Drafted. About 32 counted files.
- 2026-12-15 · Review 1: package 3; the error message alone is not recorded, because no language has that check.
