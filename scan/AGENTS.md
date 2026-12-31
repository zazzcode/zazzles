# Working on Code Scan

Start with the [repository instructions](../AGENTS.md#start-here).
For a library, framework or builtin name in a language reader, apply
[the rule for matching names](../.zazz/standards/general-detection.md#frameworks-and-libraries-the-general-rule-first).
See [Declared Facts](../.zazz/architecture/analysis-packs.md#declared-facts)
for the layout, [table definitions](../.zazz/architecture/declared-facts.md)
for examples by language and [the user guide](../docs/scan/how-it-works/static-analysis.md#the-general-rule-first)
for what a recognized name tells the reader.

## Adding or reviewing a name

Start with the question each caller asks and the key it already has.
Find the declaration and follow references through the reader, startup
indexes and patterns. Classify identical text used for a different
purpose separately. Follow the [navigation rules](../.zazz/standards/agent-execution.md#scope-and-concurrent-work).

- Put the spelling in the language's rows file. Reuse its family or an
  existing shared category when the meaning fits. For a new shared
  category, write one sentence describing the decision and surface it
  to the owner. Use the [category and row conventions](../.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md#the-tags-one-table-for-each-category).
- For the same question and key, share the lookup. For different questions,
  keep separate roles. Keep imports, shadowing, receiver and syntax checks
  in the reader. A tag cannot answer a question about a call.
- Before moving a name, exercise every consumer on the original reader.
  Check a miss and a similar call with a different result. Keep the
  expectations independent of the rows. For a second consumer, arrange
  for it to run even if the first lookup fails. Compare original and
  changed behavior and explain any timing increase.

For example, the [Python statement check](internal/langpy/guard_lang.go)
can recognize an exit. In the [import check](internal/langpy/path_guards.go),
an independent return lets the test observe the same guard with and without
an import. The [reader tests](internal/langpy/declared_exit_calls_test.go)
check both results. For another qualified name, update
[the Python declaration](internal/analysispacks/declared_facts_python.go),
the [independent lookup expectations](internal/analysispacks/declared_facts_python_test.go),
the examples for both consumers and the expectation in
[`TestDeclaredFactsCount`](internal/analysispacks/declared_facts_test.go).
[Coverage](internal/langpy/declared_exit_coverage_test.go) compares both example sets to the registered keys.
For a new question under the same category, give its answer a separate
row type. Keep a different key form in its own table. When one of the four
[examples](../.zazz/architecture/declared-facts.md#examples-by-language)
changes, update it against the declaration and its tests.

Run the focused checks from the repository root, then the reader tests
and the [checks required for the change](../docs/contributing.md#verification).

```sh
export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly
go test -v -count=1 -run '^Test(Declared.*|Python.*Lookup.*)$' ./scan/internal/analysispacks
go test -v -count=1 -run '^TestPythonExit' ./scan/internal/langpy
go test -v -count=1 -run '^(TestReaderNames.*|TestReaderAsksOnlyItsOwnTables|TestRowsFileIsCompiled|TestArchitectureBaseline)$' ./scan/cli
```

Check the selected names in verbose output. The scoped names tests do
not catch every alias, pattern, prefix, split name or concatenation. Review these by hand.
Keep each exception tied to the separate meaning it describes.
