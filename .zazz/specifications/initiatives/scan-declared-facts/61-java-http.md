# 61 — Java HTTP entries and their parameters

[Declared facts](index.md) · [Plan](implementation-plan.md#adding-roles-across-languages) · [History](../../index.md#declared-facts) · [Roles](../../../architecture/declared-facts.md) · 2026-12-31

[Intent](#intent) · [Design](#design) · [Checks](#checks) · [Delivery](#delivery) · [Open questions](#open-questions) · [Change log](#implementation-and-review-change-log)

## Intent

Preserve the Java reader's answer to which declarations expose a
handler and which of its parameters receive request data. The two
readers for routes and analysis already use the same declarations.
Move only the existing vocabulary, retaining the original checks.
Michael owns this T1-10 work. Use `scan-declared-facts-61-java-http`
on [#1040](https://github.com/zazzcode/zazzles/pull/1040) at `f58186c09`. No issue or milestone. Follow
[orientation](../../../docs/zazzles-agent-orientation.md#working-protocol),
[Scan guidance](../../../../scan/AGENTS.md), [design principles](../../../standards/design-principles.md),
[shared design](implementation-plan.md#shared-design) and the applicable [standards](../../../standards/index.yaml).

## Design

Michael chose `entry` for how a framework registers or exposes a
handler. Use that shared category for three questions and the existing
`input` category for the request parameter question. Add the rows
to [Java declarations](../../../../scan/internal/analysispacks/declared_facts_java.go).
On the verified parent register the approved `entry` category once
if absent and check accepted and rejected tags. Record its existing
meaning in the plan. Keep lookup by exact simple name. A package, a class or an instance
is context that the Java reader must still resolve.

| Role | Key | Result used at the call site |
| --- | --- | --- |
| JavaHandlerAnnotation | Get, GetMapping | GET |
| JavaHandlerAnnotation | Post, PostMapping | POST |
| JavaHandlerAnnotation | Put, PutMapping, Patch, PatchMapping, Delete, DeleteMapping, RequestMapping | Known annotation with no supported verb. Reject this method. |
| JavaClassAnnotation | Controller | Mark a controller. An argument can supply a prefix. |
| JavaClassAnnotation | RestController | Mark a controller. Skip its arguments. |
| JavaClassAnnotation | RequestMapping | Read a class prefix. |
| JavaClassAnnotation | WebServlet | Read a servlet mapping. |
| JavaServletHandler | doGet, doPost | GET and POST respectively |
| JavaInputAnnotation | RequestParam, QueryValue | http.query |
| JavaInputAnnotation | RequestHeader, Header | http.header |

Use direct lookups. Prefer one typed value for the four exclusive class
roles. Keep a single spelling for `RequestMapping` and register it
separately for class and method context. Use the same class table for
[readController](../../../../scan/internal/langjava/http.go) and
[readServlet](../../../../scan/internal/langjava/servlet.go).
Do not merge annotation walks. Preserve their different stopping rules.
Declare the exact servlet request simple name beside the response
type in the Java declarations. No additional request role. Retain
`redirectMethod.SimpleReceiver` for the response test. A miss in the
method annotation table skips an unknown annotation. A hit with no
verb rejects the method on either side of a supported annotation.
A missing package and an unknown spelling are different cases.

Keep every namespace, modifier, argument, resolution, binding,
receiver, inheritance, ordering and duplicate check in the reader.
Keep all paths, projection keys, evidence and saved explanatory text
exactly. No additional frameworks, suffix handling or new recognition.

## Checks

1. Revalidate reader and parser inventories on the actual parent.
   The design count is 21 rows in four tables over 20 distinct names.
   Expect 25 whole declaration and word pairs for these names. The
   saved message in servletEntries has two pairs, doGet and doPost.
   Preserve these words as scoped reasons in the existing fixture and
   inspect every occurrence in that declaration. Separately account
   for the HttpServletRequest comparison in servletHandler. Recount
   partial and qualified forms, all earlier keys and exceptions.
   Expect 23 of 25 pairs removed plus the separate request comparison.
   Require individual occurrence counts and exact registration values.
   Count both checks each for Controller and RestController in the
   controller walk. The 23 removed pairs cover 25 key literals.
   Stop and reconcile any difference in scope before the move.
2. Before production changes run the matrix in
   `TestJavaEntryAnnotations`, `TestJavaEntryParameters`, `TestJavaEntryClassWalks`, `TestJavaEntryHidden` and
   `TestJavaEntryServlet` on the original reader. Check annotations
   on both classes and methods. A syntactically accepted name may be
   unresolved or in a different package. Require original and submitted
   answers with the same source. Check both route discovery and the
   analysis report. Assert the full verb and path, number and order,
   registration span, instance and input names, roles and projections,
   dispatch and invocation, relevant flags and exact gaps. Use a
   valid sibling to distinguish a skipped member from a skipped class.
3. Use independent exact keys and expected row values for all four
   roles, including case changes and misses. Check every example
   against registration and every original row by language, category,
   role and key. Require zero lookup allocations, correct shared tag
   acceptance and rejection, five scoped checks and the architecture
   baseline. Keep all earlier controls, selectors and thresholds.
4. Separately exchange two method answers without changing counts,
   treat an unsupported annotation like a miss, merge the two mapping
   roles, forget a controller in the servlet check, change a verb and
   change one header answer. Predict and verify the failed case and a
   passing neighbor for each isolated overlay. Recheck exact emitted
   text and catch a third occurrence in the exempted declaration.
5. Rebuild the original and submitted pairs. Run the same named tests
   twice each in fresh processes, including all 80 approved servlet
   checks. Verify binary identity, application and test identities.
   Follow the [in-tree agreement](https://github.com/zazzcode/zazzles/pull/961#issuecomment-8200144182).
   Compare the 25 PHP, 16 JavaScript and 11 Python projects in equal
   mode and byte for byte. These projects do not exercise Java. Compare
   the Java fixtures independently. Time the same class walk and calls
   with known, missing, competing and unsupported names, plus complete
   route and handler collection. Record paired elapsed, CPU, allocation
   changes and percentages with warmups and at least 24 balanced groups
   in both orders, including same-build controls. Investigate increases.
6. Require formatting, both builds, vet, doc checks, both sizes, test
   selection, the full offline suite, affected and scoped race runs,
   the separate non-race checks and live GitHub gates. No changes to
   CI, shared standards, skills or goldens.

### Annotation matrix

| Source variation | Expected distinction |
| --- | --- |
| An unknown annotation beside Get in either order | Get still supplies the mapping |
| Each present unsupported name beside Get in either order | No handler for that method |
| Two supported mappings including same-verb pairs | No selection |
| An unresolved known mapping or unresolved controller | Preserve rejection even when other names resolve |
| Controller argument in the same and a different package | Supply a prefix only in the mapping package |
| RestController argument and a separate class RequestMapping | Use only the separate prefix |
| Class RequestMapping alone and as a method annotation | Never a controller on its own or a supported verb |
| Query annotation with no key, header with no key, explicit name | Use the query parameter name, preserve the unread header, or use the explicit key |
| Mixed or repeated field annotations, another package, slash in key or unsupported parameter | Preserve unread parameters, hidden names and the associated gaps |
| A servlet plus either kind of controller, resolved and unresolved | The controller name blocks servlet handling in both orders |
| Same and different servlet namespace, URL pattern, two mappings or root path | Preserve the exact namespace and path decisions |
| Inherited annotated method with a response, servlet subclass with valid parameters | Reject the annotated case and keep the eligible servlet |
| Correct and reversed parameters, private or static method, duplicate verb | First eligible servlet wins. An invalid first method cannot reserve a verb. |
| No eligible method, unreadable mapping, controller veto or valid sibling | Distinguish the two exact messages from the two reasons for no gap. |

In TestJavaEntryParameters put RequestMapping on a class and on one
of two otherwise eligible methods. Give the other a same-width miss
such as RequestMarking. Exchange just the two method annotations.
Keep the GET and URL fixed. Check the selected method, registration
span and query versus header projection. Include both annotation
orders and equal duplicate prefixes. Check skipped arguments and
cross-package rejection separately.

In TestJavaEntryHidden inspect hidden names and the response on
the handler itself. Capture route and report gaps independently.
In TestJavaEntryClassWalks run both class walks on the same parsed class.
A prefix without a mark differs from an empty result. Ensure that
repeated servlet mappings still reach the controller veto. In TestJavaEntryServlet swap the
request names of two eligible handlers to check which one won.

Compare the original selectors and the new lookup with nonconstant,
independently allocated inputs. Consume presence and payload on both
sides. Include same-length misses and hits without a verb. Keep parsing,
setup and checks outside the timed loop. Compare the existing servlet
map separately. Record time, bytes and allocations for each key.

## Delivery

Estimate 14 counted files and one scoped fixture. Allow two Java
reader files, four Java test files, four pack files, four specification
and plan files. Recount on the reviewed
parent. Request Standard human review of class and method precedence.
Keep handler selection and its input examples together because
the two paths register the same method with its parameter facts.
Revert as one unit. No migration. Use the [execution records](../../../standards/agent-execution.md#execution-records).
Require independent contract review and a draft with the existing-test
warning, fresh [review passes](../../../standards/pr-process.md#review-passes-run-in-series)
and separate published outcomes. The lead verifies the live comparison,
checks and Ready state. Michael retains approval and merge.

## Open questions

Java logging and other reader groups are separate. Item 27 remains a
separate plan. Leave #921 and Track 2 alone.

## Implementation and review change log

The initial inventory distinguished the two uses of RequestMapping and
the two words retained in the saved servlet message. The presence of a
row without a supported verb must remain observable.

Independent review distinguished the two class walks and proposed a
constant URL with different selected methods and inputs. Confirm these
predictions on the original parent before making the change.

On the reviewed Java parent the existing name-resolution category
and all 63 tables with 579 keys remain. The four new tables bring
the count to 67 and 600. The new layer builds on the same Java
registry and tests. It can be reverted without disturbing the
inherited method change. The class and method decisions use
separate roles even for the same spelling.

The [#1041](https://github.com/zazzcode/zazzles/pull/1041) change
counts as fourteen files plus one scoped fixture. The original
and submitted readers gave the same 158 named results twice,
including the 69 new cases. Seven isolated changes broke the
same examples on each side, including the exact message check.

The [first review](https://github.com/zazzcode/zazzles/pull/1041#issuecomment-8246251525)
found that two eligible verbs could be reordered without failing
the matrix. TestJavaEntryOrder adds both source orders on servlets
and controllers. Check declaration order in the routes and ID order
in each report list. Connect the matching entry, registration,
dispatch, callable and input by identity. They can occupy different
positions. The expanded matrix passed on both readers with 163 named
results. Swapping just the servlet routes failed both servlet orders.
