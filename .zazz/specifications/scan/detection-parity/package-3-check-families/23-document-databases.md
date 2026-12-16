# 23 Document databases in Python and PHP

Branch `scan-document-databases`, base `stage` after package 2. Package 3, wave 1, lane A, first. Pattern 25.
Parent: [package 3](README.md) · [shared contract](../contract.md)

It repeats a measured design in two languages. The lead completes this file in place from the merged facts, and has it reviewed, before its branch starts.

## 1. Capability

A MongoDB operation that receives request data is recorded and judged in Python and PHP as it is in JavaScript: by the package the call comes from, with no method list.

## 2. Behavior

1. **Recognition**: a call on an object whose origin ([12](../package-2-records-and-access/12-operation-names.md)) is a package in one table: package → query language. First lines: `pymongo`, `motor`, `mongodb/mongodb` and the PHP extension classes. A wrapper library that returns objects of these packages needs no line.
2. **Request**: protocol `document-operation-v3`, its two questions and its policy, unchanged. The contract text gets a neutral twin, `mongodb-document-query-v2`, for records outside JavaScript: the same sentences without the words about the Node.js driver. JavaScript keeps v1 and its bytes.
3. **Entry notes** for Flask, FastAPI, Django and PHP, and one for an unknown framework ("any value may arrive"). They state what a request value can be: `request.args` gives text, `request.json` any JSON value, `$_GET['a']` text or an array, because brackets in a query string build arrays.
4. **Shapes** of [08](../package-1-following-code/08-standard-operations.md) apply: a value of shape `any` bars Protected.
5. The same facts feed [15](../package-2-records-and-access/15-record-operations.md).
6. Another document database is one table line, one query language text and one set of answers, with its own measurement. None is added here. Records name the database in full.

## 3. Cost

No new walk. One request for each distinct operation, expected 0 to 10 in a project that uses MongoDB, else none.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Thirty operation forms of the JavaScript tests, written in Python and PHP: whole filter, operator in a field, `$where`, pattern, name, written fields, bound text, typed value, constant table |
| AC-2 | Client made in a function, held in a class, injected into a handler, imported from another module |
| AC-3 | `redis.get`, `cache.find` of an invented package, and a list method named `find` give no MongoDB record |
| AC-4 | JavaScript requests are byte-identical |
| AC-5 | Both readers accept the new contract; no lost record |

AC-1 to AC-3 are package tests; AC-4 is `recorddiff --requests`; AC-5 is reader tests and `recorddiff`.

## 5. Measurement

Sixty forms in each language, half safe, written by an agent that does not implement: 120 requests with `gpt-6-luna`. Pass for each language: at least 75% of the vulnerable forms are findings, none is Protected, and at most 25% of the safe forms are findings. JavaScript on this judge had 46 of 57 and 15 of 71.
If a language fails, its records ship as Review.

## 6. What stays specific, and why

One table line for each package and one text for each query language. The method names are not needed. An unknown document database is an unknown package: [29](../package-2-records-and-access/29-experiment-package-operations.md) and [04](../package-1-following-code/04-visible-stops.md) decide what is shown.

## 7. Change log

- 2026-12-15 · Drafted. About 24 counted files.
- 2026-12-15 · Reviews 1 to 3 of the plan applied; the plan's change log says what changed.
