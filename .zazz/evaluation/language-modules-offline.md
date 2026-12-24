# Offline language comparison

**The baseline matched 42 of 64 programs.** The [Python example](#python-example-after-the-baseline) brings the count to 44. Both calls to one shared helper must retain their own input even when they have the same entry. In the JavaScript example the first call acquired the second call’s input and conversion. In Python the second call disappeared. The saved cards agreed with the records in all 64. Correct cards can therefore conceal a missing call.

## Method

The [contract](../specifications/scan/language-modules.md) and [eight pairs](../proposals/language-modules/evaluation.md) define this test. Product revision `d47affbb3` includes stage through `11049c07c`. The initial run used Go 1.27.3 on darwin/arm64. No application or model ran. The [CLI test](../../scan/cli/language_modules_test.go) analyzes temporary files, validates the published bundle and reads the saved JSON. A repeat reverses file creation order and checks the complete parsed report including IDs. This tests ordering stability under that perturbation. An inventory can sort the files again.

Two separate implementation sessions using GPT-6.2 Sol each froze 32 programs before measurement, A with 84 relationship rows and B with 80. The authors shared the protocol and prior research. Each ran their own set before exchange. Both authors then ran the same exchanged test files with shuffled tests, one with GOMAXPROCS set to 1 and the other to 4. Their 81 sorted observations were byte-identical, including the 17 follow-ups, with no unresolved author disagreement. The programs are now seen. The [initial freeze](https://github.com/zazzcode/zazzles/tree/090d37a9a3cde066d63c4a052128629839a8753c/scan/cli/testdata/language-modules) used `shasum -a 256 scan/cli/testdata/language-modules/[AB]-*.txt | shasum -a 256` from the root. The initial digest was `3fd7afe2d0ec03e54cdb63f28b485e8a8e993d321ed0b6b17727fc2d0d1482d1`.

**Correction after review.** The original eight Python A cases concatenated an integer directly with text. That branch would fail before the operation. We kept the original bytes and results at the linked revision, converted the value with `str(value)` in all nine helper definitions and froze the files again. The same digest command now gives `ef46534fed7256a556a15ce471e23b4cfe277eced5259ce93f9a12c467c623ad`. Source expectations stayed fixed. An independent check of the PHP records also showed that the comparator had mistaken a later array projection for a request field in both B3 programs and the variant. The corrected reader requires a projection to enclose the request source. Both fields were recorded. These corrections left the 42 matches and initial 37 discrepancies unchanged.

**Additional relationship check.** Pass 4 exposed a missed duplicate in the PHP runtime case. The revised comparison reads the project calls and handover evidence of every recorded function entry. It compares distinct direct source sites per definition against the full list, including multiplicity, independently from use counts. Imports have their own role. A missing function entry has no readable list. PHP A2a and A2b had three empty lists where the source had calls. PHP A4b repeated the same handover. This adds four differences to the original panel, taking the count to 41, with the same 42 exact programs. The A2a PHP variant also had an empty call list. No program or source expectation changed in this step.

The first comparator reported 202 differences in A and 254 in B. These totals include harness errors. The corrected comparison uses PHP file entry paths, both call and parameter evidence vocabularies, named Python parameters and the actual structural rule for string-built SQL. It distinguishes a path without a conversion from one with it. A handler body as a whole supplies no control. A conversion in the evidence shows its source location only. For example, JavaScript may still describe the transfer as unknown. A Python type check does not prove a framework ran a range check. Raw assessments stay unjudged. String-built SQL is Poor practice even for numeric inputs. These tests cannot establish real-world precision.

Each archive in [testdata](../../scan/cli/testdata/language-modules) names its programs with `==` and source files with `--`. Before the files, each row gives entry, declaration, call, function, definition, operation, input, control and relation. Locations are one-based. A question mark marks a partial control. An at sign names a function entry. For each failing program the [open discrepancies](../../scan/cli/testdata/language-modules/issues.txt) record the source expectation and observation in comparison order, including the first difference. The test rejects a new or changed difference and requests review when a line becomes obsolete. Keep the source rows independent.

```sh
go test -count=1 -v -run '^TestLanguageModule' ./scan/cli ./scan/internal/pipeline ./scan/internal/judge ./agent/internal/codescan
ZAZZLES_MODULE_STRICT=1 go test -count=1 -run '^TestLanguageModules$' ./scan/cli
```

The second command deliberately fails on every remaining source discrepancy. The environment setting exists only in test code.

## Baseline results after correction

Each cell shows **a / b**. A tick means the member matched. A letter identifies its first difference. The descriptions cover all subsequent differences too.

| Pair | JS | TS | Python | PHP |
| --- | --- | --- | --- | --- |
| A1 caller | ✓ / C | ✓ / C | ✓ / M | ✓ / M |
| A2 definition | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ | D / D |
| A3 handover | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ | ✓ / H |
| A4 runtime choice | ✓ / U | ✓ / U | ✓ / U | ✓ / U + duplicate |
| B1 outside control | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ |
| B2 second operation | E / ✓ | E / ✓ | ✓ / ✓ | E / ✓ |
| B3 returned member | V / V | V / V | V / V | V / V |
| B4 partial control | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ | ✓ / ✓ |
| Exact programs | 11/16 | 11/16 | 12/16 | 8/16 |
| Differences | 8 | 8 | 6 | 19 |
| Missing direct calls without local limit | 0 | 0 | 1 | 5 |
| Missing runtime-choice diagnostic | 1 | 1 | 1 | 1 |

The 48 core programs had 30 matches. The 16 extension programs had 12. Of 144 expected direct call–operation relationships six were absent without a diagnostic at the call. The four runtime choices are separate. A function entry does not establish that a dynamic call reached that function. The comparison checks source lines within these fixtures and exact operation byte ranges for card membership. It does not resolve multiple operations sharing a line.

- **C** means the first call took both the second input and the second conversion. **M** means only the first call remained. No second caller should appear on a card.
- **D** means both PHP aliases lost the direct call. A function entry appeared at each definition instead, one in a and two in b. Each of these function entries listed zero project calls. Equal names alone do not show that the card reader merged them.
- **H** means PHP did not record the function entry for the callback. Both direct callers remained. JS and TS recorded the app registration. Python recorded the handover without a saved registration row. The control evidence and the identity of the object owning a route are separate.
- **U** means no local dispatch diagnostic for the third entry. The first two calls remained. In PHP the string key and its callable value produced two identical handovers at the same site. **E** means a second operation appeared for the caller passing false.
- **V** means both input fields reached the recorded operation for each caller, even after reversing the selection. Both members have two discrepancies each.

### Independent variants

For each of the 17 affected pair and language combinations the other author wrote one new form before seeing its result. [A variants](../../scan/cli/testdata/language-modules/variants-A.txt) and [B variants](../../scan/cli/testdata/language-modules/variants-B.txt) are outside the 64. Fifteen repeated the lost distinction. Reversing the order of conversion in the JS and TS repeated-call variants made the conversion disappear from the first call. The PHP callback variant retained the handover. The PHP early return excluded the second operation correctly. Do not generalize these two losses to every form.

### Isolation and request probes

A full analysis of the Express route fixture walked once and called the JS runner. Its unbound app and malformed source yielded zero entries and one gap. The route golden test entered both other route functions. In separate coverage-instrumented processes both initialized PHP and Python tables. Route and full test processes took 0.34 and 0.12 seconds and peaked at 30,867,456 and 35,028,992 bytes respectively. Different operations and single runs cannot support a startup optimization. The [pipeline probes](../../scan/internal/pipeline/language_modules_test.go) also check scopes, embedded locations and configuration-only routes. The [Agent tests](../../agent/internal/codescan/language_modules_test.go) validate three bundles and reject contradictory runner lists in both readers.

[Offline Gemini-format recording](../../scan/internal/judge/language_modules_test.go) compared preview, trace and transport. For two callers the first and second request sizes in bytes were 17,569 and 17,579 for JS, 17,577 and 17,587 for TS, 15,270 and 15,288 for a Python cursor and 15,316 and 15,326 for PHP. Repeats matched. A separate Python connection example produced two identical 4,380-byte requests containing both handlers. The probe changes both connection location and call form. It cannot isolate the cause. These ten sends per pass belong to five probes, separate from the unjudged panel.

The unchanged written-ways suite measured usable requests in 494/583 weak cases, a request and relevant line in 160/187 middleware cases and requests in 49/180 harmless cases and 0/15 fixed controls. Existing architecture, shared-code, report, registration and coverage tests remain separate. Two synthetic saved reports also passed the optional reader check. No private application replay or paid quality estimate was attempted.

## Decision after the baseline

Investigate B3 in Python first. Both named keys and a positional variant lost caller-specific selection. The control case is an unknown key, where discarding plausible inputs could hide a relevant dependency. Inspect the reader before changing the shared consumer. Keep repeated calls separate because a change there can affect use identity. A reader startup change lacks cost evidence. This panel only tests known operations. The [161 absent checks among 226 misses](code-scan-runs-20261223.md#why-226-known-weaknesses-are-missed) remain a separate reason to measure a new check family.

## Python example after the baseline

The [module draft](https://github.com/zazzcode/zazzles/pull/635) preserved the 64 baseline outputs. The [Python reader](../../scan/internal/langpy/member_selection.go) corrects B3a and B3b on that parent. **44 of 64 programs now match, including 14 of 16 in Python.** The table above remains the original measurement. The current panel has 37 discrepancies across 20 programs. The 17 variants retain 24 differences in 15 programs. The separate positional variant still reports both inputs. These are results on known synthetic programs.

| Program | First caller | Second caller |
| --- | --- | --- |
| B3a | `left` selects `rear` | `right` selects `upper` |
| B3b | `right` selects `front` | `left` selects `lower` |

The entry passes direct input reads and a plain string to a standalone final call. The reads share one container and source text. Mixed containers keep all paths so the question retains each source. Only an optional literal return can follow. The first assignment uses that parameter as the only subscript on a direct helper call. Its one return builds a dictionary from ordinary parameters. The next and final statement must pass the assigned value to a call, optionally converted to text and surrounded by plain strings. A cross-file call must import the named function directly from an unambiguous root file. Re-exports and competing packages keep both inputs. The reader checks both existing call bindings and reuses the evaluated member at this exact call. A later read could otherwise replace the original source before validation. A check between the assignment and use could lose a diagnostic. The reader keeps the prior result in both cases and when project references fail the [direct-use check](../architecture/evidence-and-claims.md#python-dictionary-members-in-sql-text). The operation is recognized before the SQL text reader selects a path. The shared return remains unchanged, including for logging. The ordinary helper return, projection and assignment still appear on the path. Both arguments remain in the caller excerpt. Dynamic keys, ambiguous returns, aliases, transformed values and missing source locations keep the old behavior. The [reader tests](../../scan/internal/langpy/member_selection_test.go) exercise renamed inputs, reversed calls, separate validation and fallback. An existing lookup of the empty member on an unknown key can still return only that member.

Run the original commands above and `go test -count=1 -run '^TestPythonSelection' ./scan/internal/langpy`. On the parent, all six caller checks in the three positive examples failed. The unchanged comparator then identified exactly four stale B3 observations. Only those rows left the discrepancy list. Source expectations and the comparator stayed fixed.

### Saved and scheduled work

Compare CLI analysis JSON on the same unmodified inputs. The other 62 reports are byte-identical. Each of the four affected operations retains its entry and invocation IDs, function, sink, context, selected dependency and transfers, query gap, raw assessment and Poor practice result. The [snapshot key](../../scan/internal/parse/entry_context.go) includes dependencies and the check. Each corrected candidate and its finding therefore have a new ID. Matching by invocation, kind and sink gives a one-to-one mapping. After that substitution the grouped operation links and shared code are unchanged.

Each other input now has a separate Needs review validation record with its original source location. Its uncertainty used to appear in the operation's field list and gaps. Each affected program goes from two to four uses and findings. No control or protection was added. This explains the increase in JSON from 128,287 bytes per program to 135,380 and 135,381 bytes, respectively (5.53%).

An offline recording transport measured two SQL requests per affected program with all families enabled and with SQL alone. Each pair used 8,922 bytes. The validation records generated no additional sends. The request bodies matched the parent byte for byte by caller. The recorder returned HTTP 400. Successful decisions and reuse remain unmeasured. The handler text still shows both arguments and the selector. Improved saved attribution alone shows no improvement in model decisions.
