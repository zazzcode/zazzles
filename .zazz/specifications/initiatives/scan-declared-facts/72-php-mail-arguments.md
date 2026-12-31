# 72 — PHP mail arguments

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts)

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Files](#files) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#change-log)

## Intent

When a method adds arguments to a message, where does each argument
go? Two disjoint sets currently select recipients or content. The
reader appends every supplied value to one list in order. Keep the
same list, original spelling and evidence for each value.

Michael owns this T1-9 change on
`scan-declared-facts-72-php-mail-arguments` from
`scan-declared-facts-71-php-doctrine-receivers`,
[#1055](https://github.com/zazzcode/zazzles/pull/1055) at
`f234ef032`. The [previous change](71-php-doctrine-receivers.md)
shares the PHP declarations and inventory. Check the actual parent
and trial merges in both orders. No issue or milestone.
Follow [orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and [standards](../../../standards/index.yaml).

## Design

Give the existing PHP account family one role in the
[PHP rows](../../../../scan/internal/analysispacks/declared_facts_php.go).
The key is the same lowercased method spelling for both sets.
A `PHPMailMethod` value selects a list directly. Zero selects neither.

| Destination | Exact keys after folding |
| --- | --- |
| Recipient | to, addto, cc, addcc, bcc, addbcc |
| Content | html, text, subject, context |

In [mailerCall](../../../../scan/internal/langphp/mailer.go) keep the
existing lowercasing, binding and object checks. Only a bound message
with state and arguments needs the answer. Read it once for all
arguments. Keep the original method spelling on each operand, including
mixed case. Use the evidence of the argument at that position and
the whole call when there is no corresponding node. Choose the node
before building evidence. Do that work even for a miss because it
can initialize source comments. Keep any earlier
operands, aliases, value fields and ordering. A missing message,
unknown method or empty argument list on this binding still consumes
the call and returns the receiver. A miss cannot fall through to
another handler.

Keep [method dispatch](../../../../scan/internal/langphp/call_methods.go)
and its evaluation order, message creation, class resolution,
transport, sending, URL generation and the PHP mail function intact.
The positional labels to and subject of the PHP function are internal
operand labels. The emitted record carries selected evidence. The
labels do not select a builder method. Keep the logger's
context, attribute subject, redirects, grammar names, Twig options
and other meanings in their original declarations.

The PHP reader owns the syntax and state. [langphp.Run](../../../../scan/internal/langphp/modules.go)
returns a `*analysis.AnalysisReport` whose
[Uses](../../../../scan/internal/analysis/analysis.go) field is
`[]analysis.CandidateUse`. The [pipeline](../../../../scan/internal/pipeline/pipeline.go)
calls [langphp.RunWithRegistrations](../../../../scan/internal/langphp/registrations.go)
and passes the report to [parse.Assemble](../../../../scan/internal/parse/assemble.go).
It handles `parse.Registrations` separately.

## Checks

1. Pin both sets, their callers and all uses of the ten words.
   Recount exact, folded, partial, qualified, composed and suffix
   uses. Of 63 whole places in PHP and shared parsing, move the ten
   method keys alone. Explain the remaining 45 PHP and eight shared
   places individually. The sorted fixture grows from 551 to 604.
   Check all declarations and literal occurrences, including repeated
   words in a declaration. Verify the reverse change and try a new
   unapproved place. PHP goes from 1,707 words at 7,425 places to
   1,702 at 7,415. Five words disappear from the count. The other
   words survive elsewhere or are grammar words. The inventory goes
   from 86 tables and 779 keys to 87 and 789.
2. Before moving the names run `TestMailArguments`,
   `TestMailArgumentOrder`, `TestMailArgumentDispatch`,
   `TestPHPMailer`, `TestMailContentNotRenderingSink`,
   `TestRecoveryDelivery` and `TestRecoveryDeliveryTransfer`
   twice against the original implementation. Repeat the same
   independent expectations twice after the change. Compare every
   name, occurrence and result. Cover all keys and case variants,
   misses, near matches, missing state, a different binding with a
   real object, zero, one and multiple arguments and unequal value
   and argument counts. Check the return, exact destination and
   complete operand lists including prior state, aliases, order and
   evidence positions. Check real dispatch and sending separately,
   including the positional PHP labels. Check a send-shaped miss
   and a second live message. Test a send before and after further
   appends through an alias. The earlier send stays intact. Verify
   the first content with a secret and first recipient with input
   dependencies, otherwise the first recipient, by their full
   recorded evidence in `TestMailArgumentSend`. Run this check twice
   on both versions too. Include zero nodes with positive values.
   The number of values decides whether to look up a method.
3. Check each exact answer, misses, inventory and zero allocations
   independently with `TestPHPMailMethods`, `TestDeclaredFactsCount`
   and `TestMailArgumentCoverage`. Match independent example sets to
   registration in both directions. Exchange two answers while
   keeping all keys. Change identity, spelling, span, ordering and
   miss consumption separately. Predict failures and unaffected controls before
   execution. Compare the same mistakes on the original reader
   where applicable.
4. Count actual calls, eligible arguments and ordered reads including
   misses on untimed builds. For N eligible arguments the original
   makes N recipient reads, then a content read after each recipient
   miss. Expect one typed read for positive N. Expect no reads without
   state, binding or values. Check logical decisions independently.
   Verify an extra discarded read on each build changes the trace
   even with identical results. Measure direct lookup,
   enclosing calls and allocations with `BenchmarkMailArgumentLookup`
   and `BenchmarkMailArgumentCall`. Cover both choices, misses and
   repeated values. Reset capacity and state alike. Warm the source
   evidence. Compare the simpler direct read with alternatives
   if the whole call regresses. Run the 52 authorized in-tree projects
   with equal mode and byte comparison. Record real visits, use a
   relevant focused project where possible and distinguish direct
   evidence when no project exercises the change. Compare warm paired
   elapsed and CPU time in balanced order with same-build controls.
   Investigate increases before accepting comparable performance.
5. Run [verification](../../../../docs/contributing.md#verification),
   both size checks and test selection on the pinned comparison.
   Include formatting, builds, vet, documentation, the full offline
   suite, PHP and analysispacks race tests, and scoped CLI race
   checks for `TestArchitectureBaseline`, `TestReaderNames`,
   `TestReaderNamesCollector`, `TestReaderNamesOfOneWord`,
   `TestReaderAsksOnlyItsOwnTables` and `TestRowsFileIsCompiled`.
   Run `TestNodeModuleCallShapes`, `TestOutputLibraryCallShapes` and
   `TestManyFunctions` separately without race. Confirm hosted checks.

## Files

| Repository path | Change | Purpose |
| --- | --- | --- |
| `.zazz/specifications/index.md` | Modify | Add the history entry |
| `.zazz/specifications/initiatives/scan-declared-facts/index.md` | Modify | List this contract |
| `.zazz/specifications/initiatives/scan-declared-facts/implementation-plan.md` | Modify | Record the boundary, parent and estimate |
| `.zazz/specifications/initiatives/scan-declared-facts/72-php-mail-arguments.md` | Add | Define the role and checks |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modify | Explain the 53 scoped uses |
| `scan/internal/analysispacks/declared_facts_php.go` | Modify | Declare the ten answers |
| `scan/internal/analysispacks/declared_facts_php_test.go` | Modify | Verify each answer and allocation counts |
| `scan/internal/analysispacks/declared_facts_test.go` | Modify | Pin the table size |
| `scan/internal/langphp/mailer.go` | Modify | Select the argument list |
| `scan/internal/langphp/declared_mail_arguments_test.go` | Add | Exercise the original and changed reader |
| `scan/internal/langphp/declared_mail_coverage_test.go` | Add | Check registration against independent examples |
| `scan/internal/langphp/declared_mail_bench_test.go` | Add | Measure lookup and enclosing calls |

## Delivery

Eleven counted files and one fixture. Standard review of the PHP
reader, scoped reasons and unchanged output. The existing PHP file
keeps all typed declarations together. Review its length and
ownership as part of this change. No new category, method, class,
analysis rule, output, dependency or change to another reader.
Revert together. Stop for an unexpected comparison, changed behavior,
scope conflict or unexplained cost, resolve and repeat the affected
checks. Michael decides any scope or acceptance change.

## Open questions

No pending design decision. Keep item 27 separate. No change to
#921, Track 2, CI, skills, standards, goldens or the HTML report.

## Change log

- 2026-12-31 · Planned one destination for the ten PHP methods.
- 2026-12-31 · Independent design review distinguished internal
  operand labels from emitted evidence. Pin the selected arguments,
  miss consumption and both physical read sequences.
- 2026-12-31 · Rechecked both maps and their caller plus the inventory at
  `f234ef032`. The ten keys account for ten literals. Across all
  relevant declarations, 82 whole occurrences in 80 distinct string
  literals become 72 in 70. Count a literal once by package, file and
  source offset. Counting each distinct word per literal gives 81 pairs
  before and 71 after. One string in [the shared parser](../../../../scan/internal/parse/xss_claims.go#L58)
  contains both context and to. Another in [function roots](../../../../scan/internal/langphp/function_roots.go#L137)
  contains to twice. Five places with different case, nine partial
  matches and five suffix matches remain.
  The quoted occurrences of text and subject already have grammar
  names. Only addto, cc, addcc, bcc and addbcc leave the word count.
- 2026-12-31 · A one-field row slowed the focused project even with
  the original reader. The direct typed value avoided that increase
  in the comparison. Selecting the node first also avoided building
  evidence only to discard it. Check both comment masking and fallback
  positions against the original reader.
- 2026-12-31 · [First review](https://github.com/zazzcode/zazzles/pull/1057#issuecomment-8263983310)
  corrected the distinction between literals, distinct words in
  each literal and occurrences. The [names check](../../../../scan/cli/reader_names_test.go#L268)
  groups a word by package, file and declaration. Repetitions there and
  joined names need manual inspection.
