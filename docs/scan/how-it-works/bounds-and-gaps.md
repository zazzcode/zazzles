# Bounds and gaps

[How Code Scan works](../how-it-works.md) · [Settings and configuration](settings-and-configuration.md)

A scan does not see everything. This page lists what it cannot find, and the limits that keep its time and memory bounded.

## How it works

### Time and memory stay bounded

The scan does not try to read everything. It stops at fixed limits, and each limit that is reached leaves a gap with the place and, where it
can, the number that was left out. A gap is never counted as protection.

| What | Limit |
|---|---|
| Functions that nobody calls | 2,000 in a scan, each looked at once; above it a `work_limit` gap gives the number left out |
| Helpers on the way | Python: 3 levels and 24 calls for each route, and 24 more for [methods](following-values.md#python-methods). PHP: 4 levels and 256 calls for each entry |
| Values in Python and PHP | 64 ways for one value, and 2 MiB for a source file |
| Routes in JavaScript | 128 for one call, 128 mounts for one router, 32 levels of mounts, 2,000 routes made by mounts |
| GraphQL and gRPC | 10,000 records made from schemas in a scan |
| One request to the model | A record whose evidence is over the size limit is not sent and stays in Review, `evidence_too_large` |

## What it does well

- **A limit is visible.** What was left out is named with its place, and where it can be, with its number.
- **A limit never makes code look safe.** A record with a gap on its way is not Protected.
- **One failure does not end the scan.** A module or function that the scanner cannot analyze gets a gap (`python_analysis_failed`,
  `php_analysis_failed`), and the rest goes on.

## Limits and nuances

### What is not found

- **A weakness without a dangerous call.** A missing login or a missing check of an owner has no such call. These checks need a route whose
  framework has a reader ([issue 269](https://github.com/zazzcode/zazzles/issues/269)).
- **Fewer kinds below a function that nobody calls.** A field without a check, a log line or the HTML of an answer gives no record or fewer
  records there than below a route.
- **Code that is built while the program runs,** such as a function whose name is put together from text.
- **Code inside packages.** Only your project is read.
- **Rare ways to write a route.** The dangerous call is then usually still found under the function instead of the route. The
  known cases are in [entries](entries.md#limits-and-nuances) and [other entries](other-entries.md#limits-and-nuances).

The report names what it did not read: each entry and record has its gaps, and the report has a list of the rest. No finding means that
nothing was found, not that the application is safe ([coverage boundaries](../detection-capabilities.md#coverage-boundaries)).

### Limits by language

**JavaScript and TypeScript.** Routes: [values of a route](../analysis/node-inputs.md#values-of-a-route). Functions without a route:

- **Limits:** 2,000 function entries for a scan, and 1 MiB of evidence text for the records of one function and 16 MiB for a scan. A gap
  says how many dangerous calls stayed without a record, and how many records of functions were left out and why, when one is reached: one
  exported function with 2,100 dangerous calls gave 2,100 records that each carried the function whole (4.7 GB), and gives 9 records and the
  gap. Only records of functions that can be kept are charged; a route's records are not. A record of a function shows that function whole.
  The code around it shares 40 lines and 4 KB, whatever its kind: the heads of the functions and statements that enclose it (a head over
  several lines up to its body), the statement that hands it, the statements of the functions around it that write a name that it uses
  (`let mode; mode = startMode;`, `const { only } = opts`, `function setMode(m) { mode = m; }`), the nearest first, then the other statements that use such a name, but not the
  statements that hand other functions, and what the flow around it gave. A name that no function around writes (`exec`, `logger`) needs no
  statement. A part that encloses the function is cut to its head; another one is shown whole when
  it fits, else its first line, and a `work_limit` gap names what is cut or not shown. 2,100 handlers in one `try` of one function gave
  563 MB of findings and 3.6 GB of memory when each record carried the `try` whole, and give 57 MB and 0.5 GB.

**Python.** Helper calls are followed to depth 3 and 24 calls per route, and [methods](following-values.md#python-methods) to depth 3 and 24 more calls. An entry with code that the first reading leaves out,
as a branch on a value of a table, is read a second time with the same limits again. A source file can have 2 MiB, a value
64 paths with 48 steps each. At most 2,000 functions without a route are read, each once. Generated routes: 128 for each registration site, loops of 128
members, 8 factory levels and 10,000 steps per module.

**PHP.** Helper calls are followed to depth 4 and 256 calls per entry, includes to depth 8. A source file
can have 2 MiB and a value 64 paths. [Limits for Symfony](../symfony-support.md#bounds). A function without a route follows 24 helpers, and all such functions of a scan share 2,000 steps
([functions without a route](../php-support.md#functions-without-a-route)).

<a id="slow-code"></a>

### Code that takes long

- **Optional conditions, in Python and PHP.** A handler that adds 22 optional filters to one query scans in seconds. With 26 it takes more than a
  minute, and each further one multiplies the time. The same handler in JavaScript takes less than a second.
- **In Python the time follows the number of functions that the project does not call**, at most 2,000 for a scan. A package
  without routes has many: pip, setuptools, conda and pydantic scan in 4 to 7 times the time without them. So does an
  application with many service methods: 300 routes and 3,000 such methods took 2.3 s instead of 0.5 s, and 495 MB
  instead of 135 MB. The 13 sample applications take the same time.
- **Generated Python files are slower.** One expression of 20,000 terms takes about 6 seconds, and a file of 10,000
  functions about 3 GB of memory.
- **Functions that nobody calls, in JavaScript.** Juice Shop takes about 15% longer than without this step. A library takes longer: `lodash.js` alone takes about 1.4 s, where
  it took 0.2 s without this step, the whole lodash package 3.3 s instead of 1 s, the npm package 1.8 s instead of 0.9 s, and
  `corepack.cjs` 3.2 s instead of 2.2 s. The work is bounded by the limits above, not by a clock.

## Known cases in the samples

- **Juice Shop** took 9.5 seconds without a model on 2026-11-18 ([scan speed](../running-scans.md#scan-speed)).
- **What was missed there:** 18 known weaknesses are of a kind that had no check, and 12 of a kind that is checked, in a form that was not settled
  or not seen ([scanner comparison](../scanner-comparison.md#what-code-scan-misses)).
- **DVWA:** 51 records of the report of 2026-11-27 stay in Review without a request ([sample notes](../../samples/dvwa/README.md)).

## Read more

- [Coverage boundaries](../detection-capabilities.md#coverage-boundaries): the kinds of weakness without a check.
- [Request size and omitted evidence](../interpreting-results.md#request-size-and-omitted-evidence).
- [Limits of Symfony](../symfony-support.md#bounds), and the pages of [Node.js](../analysis/node-inputs.md),
  [Next.js](../nextjs-support.md#limits), [Python](../python-support.md#limits) and [PHP](../php-support.md#limits).
