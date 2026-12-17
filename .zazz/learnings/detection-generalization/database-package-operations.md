# Recording database calls by package origin

**Finding.** Following a call's receiver back to the package import records MongoDB driver calls without a list of methods
or client forms: 0 to 57 of 57 vulnerable lab routes, and 0 to 7 records on NodeGoat. NodeGoat was scanned before its source
was opened; its records needed entry rules that were then built on it.
A package costs one table line. This is in the scanner since 2026-11-26
([PR #54](https://github.com/zazzcode/zazzles/pull/54)), for JavaScript and TypeScript and the package `mongodb` only.

2026-11-25 and 2026-11-26. [Specification](../../specifications/scan/detection-generalization/19-database-package-operations.md) ·
[Results](../../evaluation/detection-generalization-results/19.md). How the records are judged is in
[the MongoDB request](document-operation-request.md). SQL calls are recorded in another way, by their text:
[SQL driver independence](sql-driver-independence.md).

All numbers are from the `vuln-nextjs` lab at `aeae20a` (57 vulnerable routes, 71 controls) unless NodeGoat is named. The lab has been
read by the sessions that built on it. NodeGoat was scanned before its source was opened; then the entry rules below were built on
it, so it is not held out for them.

## Recording: what worked

| Idea | Result | Why it worked |
|---|---|---|
| **Follow definitions backwards from the receiver to the package import**, as a may-path | 0 to 57 of 57 vulnerable routes recorded; 66 of 71 controls | It needs no list of driver methods or client forms. `??=`, a global promise, an async function called in place, `.bind`, destructuring, a class field and a callback parameter are all "a name is defined as an expression" |
| One table entry per package: package to query language | `mongodb` is the only driver-specific line | The scanner states the binding; the judge names no package |
| Record any call on a derived value that receives request data | `count`, `db.command({ mapReduce })`, `db.collection(name)` recorded with no method name | The judge answers what the call is (`operation`); all 135 judged calls were answered, none `cannot_tell` |
| A wrapper rule on structure: the helper passes its own parameter, used once, to a verified forwarding wrapper | 62 of 62 lab route helpers resolved | No helper name; a helper that calls the handler twice is refused |
| Side walks on a copy of the flow, keeping only these records | Class methods, loop iterables, renamed properties and closure arguments reached | Every other family stays byte-identical: 0 records missing, added or changed in nine samples |
| Leave the scanner's own reading limits to the judge for these records, and never answer Protected on them | 31 records that were held (`JSON.parse lacks a definition`, `Object.hasOwn`, a callback) became judgeable | A limit of the scanner is not a limit of a reader. Protected still needs what the scanner read |
| Test on forms another session wrote | 51 of 52 binding forms and look-alikes behaved as designed at the first run; the one miss (`import x = require()`) was a real gap | Forms the implementer writes pass trivially |

## Recording: what did not work, or cost more than expected

- **A list of forms, however long** (specification 18, 683 lines): 0 of 30 on the second lab batch. Each layer hid the next.
- **Improving the flow itself for everyone.** Binding a renamed destructured property in the main flow was correct and changed three
  Juice Shop requests and one XSS test. It is confined to these records. A general flow fix needs its own evidence per family.
- **A new record on an entry changes the identifiers of that entry's other records**, because the invocation key includes the
  controls a query record adds. Saved answers of other families on such an entry no longer match. It is existing behaviour.
- **A join kept one alternative's fields.** `cond ? JSON.parse(x) : { team: 'floor' }` then `.team` lost the request value. Fixed for a
  conditional value and a conditional statement. This is the unsoundness PR 52 names: a join keeps one branch's text.
- **Entries are the first layer everywhere.** NodeGoat, scanned before its source was opened: 1 entry and 0 records on `stage` and on this work, before any
  database question. Routes on an app passed to another module, and handlers that are methods of constructed objects, needed
  connector rules, which were built on NodeGoat. After them: 20 entries, 7 NoSQL records, and records of other families (three `eval` calls) that were never seen.

Supports [the goal](../../standards/general-detection.md#the-goal-general-patterns-and-the-decision-model) and the first step of
[when something is not detected](../../standards/general-detection.md#when-something-is-not-detected): check the entry first.

## How firm it is

| Statement | Evidence |
|---|---|
| **Firm.** Recording by package origin reaches code a list of forms does not | Lab 0 to 57 of 57; NodeGoat 0 to 7; 52 forms another session wrote |
| **Firm.** It held on forms it was not written against and on NodeGoat's different shapes | The same |
| **Not tested.** A second database is one table entry, one query-language note and one set of answer choices | `mongodb` is still the only entry (2026-12-15) |
| **Promising, one measurement.** Route entries and class methods for every family, not only these records | NodeGoat went from 1 entry to 20 and showed three `eval` calls no family had seen. It needs its own specification and evidence per family |

## What is not shown

No held-out MongoDB application with a key written before scanning. NodeGoat has only three true NoSQL records, and its seven
records were labelled by the implementing session after the run. Python and PHP are not covered. Mongoose and MarsDB keep their
contracts and the general protocol.

Since 2026-11-27 the owner no longer requires held-out applications
([series contract §3](../../specifications/scan/detection-generalization/contract.md#3-held-out-protocol)); results then say
that accuracy outside development is not measured.
