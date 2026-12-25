# SQL helper calls after preserving invocation identity

An independent reader identified all 45 reachable caller and operation pairs from the supplied questions, up from
33 in the [measurement](invocation-evidence.md). All three forbidden pairs stayed out. The decision model still
answered one assigned numeric case incorrectly in each language. These results cover synthetic examples only.

## Reproduce the comparison

The [contract](../specifications/scan/invocation-repair.md) builds on [#638](https://github.com/zazzcode/zazzles/pull/638)
at `8395f9e73`. Run the following commands on each revision. Every request test uses an in-process recorder, with
no application execution or model call. The baseline strict check fails by design. The repair has no invocation allowances.

```sh
ZAZZLES_INVOCATION_STRICT=1 go test -count=1 -v -run '^TestInvocation' ./scan/internal/judge
go test -count=1 -run '^Test(LanguageModule.*|WrittenWays.*)$' ./scan/cli ./scan/internal/pipeline ./scan/internal/judge
go test -count=1 -run '^Test(SQLInvocation.*|SQLHelperCondition|SQLSourceDependencies)$' ./scan/internal/...
```

Decode the recorded requests. Match the caller and operation from the source text and byte ranges, once per pair.
Compare assignments and conversions against the selected invocation even when the entire handler is present.
Check coverage separately from target credit. The 18 main programs include 12 originals, three assignment variants
and three reversals. The table counts each program once. A question includes both closed decisions.

| Language | Distinct pairs before → after | Questions before → after | Excerpt bytes before → after | Request bytes before → after |
|---|---:|---:|---:|---:|
| Python | 9 → 15 | 12 → 15 | 3,371 → 5,215 | 52,829 → 71,684 |
| JavaScript | 12 → 15 | 16 → 15 | 5,085 → 6,289 | 74,967 → 76,185 |
| TypeScript | 12 → 15 | 16 → 15 | 5,123 → 6,818 | 74,973 → 76,472 |

In Python A1b the former single question showed both calls with only `request.args`. Now the first points to
`read(request.args.get('name'))` and the second to `read(int(request.args.get('shelf')))`. Both select the
same `db.execute` on store.py line 5. In JS and TS two shelf questions became a name question and a shelf question
for `db.query` on store line 4. Only shelf passes through `Number`. Reversal preserves the conversion. The assignment
variant supplies the preceding definition of rack or title. The three old Python validation skips disappear.

B2a asks three questions and B2b asks four in each language. Only the latter has a section caller reaching stock.
The line 6 question includes its condition. The line 4 excerpt ends after the complete earlier statement, which can
leave an open function brace in JS and TS. The JS and TS return-guard variants also retain their guard on line 6.
All 44 original questions lacked caller context. The independent check found no missing required source in the 45
replacement questions. The main panel has no extra, duplicate, ambiguous or misattributed questions after the change.

| Padded A1a helpers | Unused functions per question before, low / high | After, both sizes | Final request bytes, raw / converted |
|---|---:|---:|---:|
| Python | 464 / 30 | 0 | 4,811 / 4,826 |
| JS | 398 / 58 | 0 | 5,047 / 5,069 |
| TS | 398 / 59 | 0 | 5,090 / 5,112 |

The six padded files retained every required fact. An independent generator used longer unused names and stopped
at the same thresholds. All 12 questions matched the corresponding unpadded controls. Across 64 originals, 17
variants, three reversals and those six independently padded inputs, 208 scheduled requests became 207. Three
Python calls returned and four unreachable JS or TS pairs disappeared. The original 64 cost 934,011 bytes before
and 975,030 after. The saving across all 90 comes from padding. All 48 PHP requests stayed byte-identical.

## What changed and what remains

A request-only alternative made the JS and TS bytes distinct while leaving the first input wrong. It could not
recover the second Python use. The Python reader now compares only active helper frames. The JS/TS reader keeps
distinct records by call path. It reuses the literal condition reader to exclude a branch only on a resolved,
unchanged parameter. The common selector follows declarations through the language packages. Imported checks,
receiver member assignments and nested helpers caught 15 omissions in 40 additional offline probes. All 40
passed after the reader and selection changes.

The former module ledger rejected the improved results. Fourteen obsolete rows were removed after independent
verification. The remaining 51 differences include 27 in PHP and eight each in Python, JS and TS. In A4b a
dynamic third caller remains unidentified. A generic function-origin question cannot establish its absence. In
B3 the selector and mapping are present but input attribution remains broad. The complete caller can still show a
later unrelated assignment. A separate narrower prototype removed it in nine earlier questions without losing
required source on those examples. Its effect on the model was not measured.

## Matched manual evaluation

A predeclared comparison on Gemini `gemini-decision-1` used the unchanged `sql-text-operation-v1` choices.
The baseline build was `2002d7560`. The experimental candidate was `6662613c9` with patch SHA-256
`0f339abdb07ad7f5fe0b69476f919003b91677e016fc42390fc79e4621dcc7a8`. The initial stacked implementation
reproduced its 90 decoded recordings exactly. The model saw only reviewed synthetic A1a, A1b, reversal and
assignment cases. Expected answers were `runs_sql` for each operation, `statement_text` for name or title and
`data_only` for shelf or rack. Count both answers correct only once per distinguishable target.

| Language | Before, correct / answered / intended | After, correct / answered / intended |
|---|---:|---:|
| Python | 2 / 2 / 8 | 7 / 8 / 8 |
| JavaScript | 4 / 5 / 8 | 7 / 8 / 8 |
| TypeScript | 4 / 5 / 8 | 7 / 8 / 8 |

The baseline had three ambiguous answers, six reused duplicate results and three skipped validations. Twelve targets
lacked an attributable answer. On the same 12 distinguishable targets the count correct went from 10 to 12. Nine of
12 newly answerable targets were correct. All three mistakes called numeric rack statement text despite its visible
conversion. The live run used 39 attempts, no retries or failures. The examples overlap closely. They cannot establish
general finding accuracy or the maintenance cost of additional languages.

## Compatibility checks

Two protected comparisons detect intentional evidence changes. The architecture fixture for Python SQL text
has one changed use at `extra/app.py:29` on an inner helper. Its ID, request digest and signature digest
changed, along with the fixture report and SARIF digests. Shared-code captures for JS, JS by kind, JS by route
and hostile text retain 7, 7, 3 and 6 uses respectively. Comparing decoded records found 3, 3, 1 and 2
changed uses. Differences cover context, request digests, IDs and references to those IDs. No assessment
answer changed in these four captures.
Both checks remain enabled and the stored snapshots are unchanged. This draft needs a compatibility decision
before it can pass all gates.
