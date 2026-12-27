# Checking saved bindings

**Proposal for Code Scan and the Remediation Agent · 26 December 2026 · Superseded**

**Superseded on 2026-12-26 by an owner decision:** saved readers check structure and do not match excerpts against
declarations ([what the readers check](../architecture/saved-results.md#what-the-readers-check)). The trial below is not planned. The page stays
as the record of the problem.

## Keep one Code Scan report across languages

**Keep the report people already use.** Keep one [`findings.json` and its views](../architecture/saved-results.md#canonical-report)
for JavaScript, TypeScript, Python, PHP and Java, including mixed repositories. Preserve the HTML
layout, SARIF export, result labels, links, grouping and counts for valid reports. Keep the existing
version checks. The proposed change concerns how Code Scan and the Remediation Agent check the
evidence behind a finding when they read it back.

### What Java exposed

Imagine a report showing that `send(url)` passes an HTTP input to `client.headForHeaders(data)`.
The call and every copy of its receiver can agree on `remote` after an edit. The field declaration
still says `client`. Both readers accepted that contradiction in a Java regression fixture. A person
following the link would see a field that could not explain the call. Moving a parameter reference
into a comment with the same words exposed a second way to produce a convincing but incorrect link.

The Java reader has the syntax tree when it first connects the field, its import, the method,
the helper parameter and the value from this caller. A reader opening the saved report may have
only short excerpts from several different places. Checking that the excerpts agree with their copies
misses a disagreement **between the call and the declaration**. That is the gap this proposal addresses.

Other languages already answer the same question in different ways. For example, which value
chooses an outbound destination? These examples use the [existing client rules](../../docs/scan/analysis/ssrf.md#verified-clients)
and the [proposed Java operation](../specifications/scan/java-outbound.md).

| Language | What the source reader has to establish |
| --- | --- |
| JavaScript and TypeScript | In `fetch(target, options)`, establish that `fetch` is the global function. A local function with that name can mean something else. The first argument supplies the destination. |
| Python | In `requests.post(data=body, url=target)`, establish the client and match the keyword `url`. Reordering the keywords should keep the same value in that role. |
| PHP | For a supported shell call to `curl`, distinguish a URL from an option's value. A proxy can have its own destination role. |
| Java | In `this.client.headForHeaders(data)`, match the field, declared client type and method. If a helper supplies `data`, find the caller's argument for that parameter. |

The examples explain why syntax and library rules stay with their language and operation. They
do not establish a defect in existing JavaScript, TypeScript, Python or PHP reports. Share only a
comparison that has the same meaning in two readers or languages. When the saved records already
supply the evidence, use it. A new mandatory field would require a separate compatibility decision.

### Track entry paths, middleware and shared code separately

Keep three questions distinct in every language, even when the answers point to the same function.
Use the [common entry records](../architecture/common-entry-dispatch.md#the-records) and the existing
[shared code and middleware view](../../docs/scan/interpreting-results.md#shared-code-and-middleware).

| Question | What to record and check |
| --- | --- |
| How did execution enter the application? | Keep an entry, its registration, the dispatch target and the invocation for this caller. Preserve the input role, origin, controls and gaps for that path. |
| Which middleware did the framework receive and which stages did the scan follow? | Keep [registration evidence](../../docs/scan/interpreting-results.md#registered-functions) separately identifiable. A handoff can be known while its affected entries remain unknown. Preserve the order and conditions of established stages. Never infer protection from registration alone. |
| Which callers reach the same operation? | Keep one [shared function card](../architecture/saved-results.md#shared-code) when two or more entries reach the function under the current rule. Retain each caller's input, evidence and result. A link from another view must not count the same finding twice. |

A middleware function can itself contain a shared operation. Keep its registration and its
proven callers independently traceable. One fact cannot stand in for the other. Preserve the
existing home for a finding when the scan cannot establish the routes that reach the middleware.

### One service, several ways in

Consider a proposed test service with an operation in `recordOrder`. Each row describes a
separate way to reach that function. The example sets design requirements for the readers.
The [entry inventory](../architecture/common-entry-dispatch.md#kinds-of-entries-and-what-is-read)
and the Java [GraphQL](../specifications/scan/java-graphql.md) and [gRPC](../specifications/scan/java-grpc.md)
contracts define their actual coverage.

| Entry in the example | Evidence that belongs to that path |
| --- | --- |
| HTTP `POST /orders` | The mapping, handler and bound request value. An HTTP filter belongs only to the paths where its participation is established. |
| GraphQL `Mutation.placeOrder` | The resolver for that precise parent type and field, and the named argument. Sharing an HTTP endpoint with another field cannot merge their inputs. |
| Unary gRPC `shop.Orders/PlaceOrder` | The service and method, the registered callback and the selected request message field. Metadata has a separate origin. |
| Future message consumer for Kafka topic `orders.created` | The consumer registration, subscription and callback, the message value or selected field, and any established processing stages. Track the key and headers separately. |

If the first three entries reach `recordOrder`, expect one shared function card and three distinct
caller paths. A filter established only for HTTP cannot protect the GraphQL or gRPC path. Switching
two callers' argument references must fail even if the totals stay at one and three. An unrelated
browser action remains its own entry. Selecting one entry should show only its evidence and recompute
sharing for that selection.

**Future queues and microservices.** There is no queue adapter in this proposal. Treat a consumer as
a separate entry when a future language reader can establish its registration. A producer publishing
to the same topic supplies a candidate connection across services. A topic string alone proves neither
delivery nor who controls the message. Keep the producer and consumer distinct, record an unresolved
connection when ownership or routing is uncertain, and never carry an HTTP guard across the broker
without evidence. A later contract should test two consumer groups, two services with the same topic
name, a missing callback and an unknown message origin before connecting their paths.

### First decision

**Recommendation.** Approve a small offline comparison. Start with Java calls to a fixed destination and
calls whose destination comes from a request. Read each complete call and declaration once per check.
Derive the connections from their contents and compare every saved copy against those connections.
Try the same question on a Python keyword argument before sharing code across languages.
Keep the report format, public behavior and installation unchanged during the comparison.

A successful trial would let a contributor add an operation by identifying the evidence it needs and testing
its meaning. The contributor would no longer have to decide independently how each reader recognizes a field,
a helper or a parameter. If the simpler local solution does as well, keep it.

## Why reviews keep finding another case

The Java work has exposed three different sources of repeated fixes.

| What a test establishes | What can still be wrong | Better check |
| --- | --- | --- |
| A range falls inside a call or signature. | A comment repeats the text of the real argument or parameter. | Derive the exact boundaries from the enclosing syntax. |
| Every copy of the range and text agrees. | All copies came from a different valid call. | Join the called name to its declaration and pair each argument with its parameter in this invocation. |
| A name occurs in an earlier statement. | The name labels an annotation or names a type. | Check the position where the earlier call reads the value. Keep uncertainty when the saved excerpt ends too early. |

A test that changes one copy catches a broken reference. It leaves open whether **all** copies can be
wrong together. Repeating that test for every analyzer makes reviews longer without closing the gap.
There was also a separate cost problem when each call scanned the same declaration again. A stricter
test for names cannot fix repeated work. Measure the two problems separately.

The [design principles](../standards/design-principles.md#4-nothing-fragile) explain when to change
the approach. A known contradiction in a current binding still needs its own correction and regression
test. This proposal would compare ways of maintaining those corrections.

## What the tools can establish today

| Where | Evidence available | Limit |
| --- | --- | --- |
| [Scan reading source](../architecture/README.md#pipeline) | The file, Tree-sitter nodes, declarations, scopes and the particular invocation reached by the walk. | A bounded static walk can miss a path. It cannot observe the actual receiver at runtime. |
| [Selection](../../scan/internal/analysispacks/select.go) and request preparation | The operation, the invocation and the evidence carried by the candidate. | Rendering for a model can hide comments. Source positions refer to the original bytes. A fixed observation has no decision request. |
| [Scan and Agent reading saved evidence](../architecture/saved-results.md#the-two-readers) | Each tool decodes its own records. Both can compare source locations, excerpts, references and recorded facts. A paired run adds a manifest and digest checks. | A standalone finding has no manifest. Neither mode provides the original file merely by naming its digest. |

The [shared evidence package](../../internal/scanreceipt/java_http.go) identifies a site by file,
digest, role and byte range. The trial also needs the original excerpt and line numbers. Pass these
from the native evidence in [Scan](../../scan/internal/analysis/entry_validation.go) and
[Agent](../../agent/internal/codescan/wire_evidence.go) when available. Measure both conversions,
including any retained text. This is an in-memory change. The shared package imports neither tool.
[Java source extraction](../../scan/internal/langjava/source.go) keeps source and model text separate.
The [Agent installer](../../agent/install/bundle.go) builds with `CGO_ENABLED=0`. The scanner's
[grammars require cgo](../architecture/README.md#pipeline). Importing the scanner's parser into
the installed reader would also cross the [product boundary](../architecture/README.md#products-and-their-boundaries).

**The limit is internal consistency.** A caller can edit every excerpt and recompute the digest of a report.
An offline reader cannot authenticate a coherent rewrite, recover omitted bytes, discover an unrecorded
overload or prove which implementation ran. Even the original source cannot establish that a network request
reached a particular host. A check that succeeds says exactly which recorded relationships agree.
It makes no decision about safety or intent.

## Work through one binding

The following fragments illustrate the [fixed destination](../specifications/scan/java-outbound.md) and
[request destination](../specifications/scan/java-ssrf.md) contracts. They omit route setup.
The table describes expected checks for the trial. It makes no claim about which changes have shipped.

```java
private final RestOperations client, backup;

private void send(/*String data*/ String data) {
    this.client.headForHeaders(data);
}
```

Count bytes from the first `p` of `private void send`, starting at zero and excluding the end.
The text `String data` appears twice. The range `[20, 31)` lies inside the comment. The real
parameter occupies `[34, 45)`. A test can reproduce the error by changing only the two offsets
in every copy of the parameter. Both ranges are within the signature, have the right length
and quote identical bytes. Only the second range is a parameter slot.

Suppose a handler calls `send("fixed")`. In a second fixture it calls `send(url)` with an HTTP input.
In each case the argument belongs to the caller. The parameter and the destination expression belong
to the helper. A reviewer should be able to account for the following steps from a single record.

- Read the complete field declaration. Its declarators are `client` and `backup`. Establish the declared
  type from its full spelling or the cited import. Check the operation's required modifiers.
- Read the entire destination call. Identify the receiver `this.client`, the called method and the
  ordered arguments. Match the receiver's field name against the declarators. Keep the original
  boundaries of the receiver through the method name for the saved binding.
- Read the helper call and signature. Both name `send`. Each has one slot. The first parameter
  begins **after** the comment. The destination expression uses that parameter's name.
- Match the actual argument to its recorded origin for this invocation. The fixed case cites the
  literal. The request case retains its input evidence and transfers. Changing the caller changes
  the origin even when the helper's source bytes are identical.

| Change to the saved record | Expected result and reason |
| --- | --- |
| Replace `client` by `remote` in the call and every receiver copy. Leave the field alone. | Reject. Neither declarator is `remote`. A token named `remote` in an initializer would also fail. |
| Use the second real declarator throughout a newly scanned fixture. | Accept the relationship. A field need not be the first declarator. Substituting an equally consistent record cannot be distinguished from a new source by these checks alone. |
| Replace both copies of a helper call with a sibling call. The helpers each supply their own literal. | Reject when the name or arity disagrees with the signature. A helper that supplies its own literal has no destination transfer. It still has a caller and can have several arguments. |
| Move every copy of the parameter to the identical words inside the comment. | Reject. The real parameter occupies a different byte range. |
| Exchange complete arguments of the same spelling at two positions while keeping the selected parameter. | Reject where the contract identifies a position. Compare the whole slot, its index and its parent call. Use a multi-argument fixture for this check. |

A field declaration containing both names proves only membership. It cannot distinguish a fully consistent
switch between two declared clients. The scanner still owns shadowing and resolution. An unqualified use
hidden by a parameter and an explicit `this.client` have different meanings in the
[Java field reader](../../scan/internal/langjava/fields.go).

### An earlier use needs a separate check

Start with `check(url)` before an operation that uses `url`. The
[Java invocation walk](../../scan/internal/langjava/invocation.go) records the earlier use in one of
two forms, illustrated by the [prior-call tests](../../scan/internal/langjava/code_test.go).

- A complete `prior_call` includes the call text. An independent input range is available only
  if the particular operation records one. Derive the value position from the complete call.
- A call over the excerpt limit leaves `prior_input`, an optional `prior_method` and a
  `work_limit` gap covering the call. There is no saved call prefix in this form. Check ownership,
  range, ordering and disjointness of the available references. They cannot establish the omitted syntax.

Check the order in the same invocation. A call in the handler can precede the call into a helper.
A call in the helper can precede the operation there. File offsets across two methods cannot
establish that order. An earlier use can leave an effect unresolved. Its presence alone cannot
establish that a check succeeded or that the value changed.

For a **synthetic challenge** give the trial a complete parent and a separate reference to the input.
The generic Java walk can stop at this array argument. This example tests the proposed comparison
independently of whether the current producer can emit those records.

```java
check(new @Mark(url=true) String[]{"fixed", url});
client.headForHeaders(url);
```

The annotation element `url` and the last initializer have the same spelling. Only the initializer
reads the input. Moving every input reference into the annotation should fail. If a real report lacks
the parent or the reference, record that limit. Preserve the unresolved effect and its restriction
on protection. Stop extending the excerpt reader when a stronger rule requires missing source bytes.

### A second language tests the boundary

The [Python client reader](../../scan/internal/langpy/http_clients.go) can select a destination by position
or by keyword. It can also record an operation inferred from a name and leave its meaning open.
The [Python outbound tests](../../scan/internal/langpy/outbound_ssrf_test.go) exercise a request-derived
destination and a fixed destination with request data in the body.

Use the following pair as proposed fixtures for a client resolved by that reader. First confirm which
evidence the producer actually saves for each call.

```python
client.post(url=target, data=target)
client.post(data=target, url=target)
```

The destination is the value of `url` in both calls. Its position changes. If the record contains a
complete call and the selected expression, move all copies of the destination to the value of `data`.
Equal text cannot justify the swap. If the saved evidence lacks the full call or keyword, report exactly
which relation cannot be checked. Keep the original result and include the gap in the comparison.

The shared question is whether the cited value occupies the selected role in this call. Java can supply
a positional answer. Python may need a keyword. Neither a Java field nor a verified client type is a
prerequisite for a Python record. A name-based inference retains its existing uncertainty.

## Proposed implementation for the trial

### Keep source reading and saved checks separate

| Owner | Proposed responsibility |
| --- | --- |
| [Language packages](../architecture/README.md#changing-a-language-reader-or-analyzer) | Read a file once. Derive the source facts from nodes already visited. Keep declarations reusable and caller values local to the visit. Expose the expected positions to tests before the tree closes. |
| [Shared Go checks](../../internal/scanreceipt/) | Read only the bounded excerpts needed for a relation. Keep syntax rules in files owned by the matching language. Compare sites, roles, ownership and positions without importing Scan or Agent. |
| [Analysis packs](../../scan/internal/analysispacks/) | Specify what the operation requires, including the operand role, source of the destination and permitted helper form. Reuse the check before a candidate is eligible for its existing path. |
| [Scan saved reader](../../scan/internal/analysis/saved.go) and [Agent intake](../../agent/internal/codescan/wire_report.go) | Keep native decoding, version checks, required fields and errors. Pass a projection of the same evidence to the shared check. Keep raw data out of diagnostics. |
| [Judgment and reporting](../architecture/decisions.md) | Preserve existing decisions, status rules, uncertainty and presentation. No new model question or new status. |

The [Language Adapters proposal](language-adapters.md) covers syntax supplied to shared functions during
a scan. This comparison starts after the source facts are available. It needs no second project index,
language registry or replacement for the [symbol lookup](shared-symbol-index.md). The
[hybrid architecture experiment](language-module-hybrid-architecture/README.md) owns broader migration
and comparisons across applications. This trial gives no authority to start that work.

### Derive positions before comparing them

A binding connects a use of a value to the declaration or argument that supplies it.
These are possible private values inside `internal/scanreceipt`. They illustrate what a test observes.
Here `Site` stands for the trial input including any available lines and excerpt.
These types add no JSON fields. Start with functions returning the few values a caller needs.

```go
type slot struct {
    value Site
    index int
    keyword string
}

type call struct {
    whole, name Site
    args []slot
}

type declaration struct {
    name Site
    params []slot
}
```

A slot's index is zero-based in its parent. Its keyword is empty for a positional argument.
The parameter's value site covers the complete declared parameter. The language reader can separately
return its name. A field check needs only its declarators, type and applicable modifiers. It has no
argument list. Keep it separate unless actual reuse justifies another type.

1. Decode and validate each required role and its cardinality before indexing a list or slicing text.
   Apply existing size and work limits first. Check the file, digest and half-open byte range for each
   claimed containment. Cross-file relations carry their own source identities.
2. Compare duplicate and overlapping evidence against original bytes and line offsets. Distinguish
   complete text from a definition whose span covers a body and whose excerpt ends at its header.
   Reject impossible ranges. Never slice an unread suffix or use model text to locate a token.
3. Read each complete parent once. The reader gets the parent and its grammatical role. It receives
   no proposed child offset to steer the search. Keep byte offsets through comments, quoted strings,
   Unicode and line breaks. Require the entire supported form to be consumed.
4. Derive ordered slots, names and value positions. Match each asserted edge to the derived endpoints,
   including the invocation, parent, role and position. Apply the language's rules for keyword mapping.
   For a forwarded value compare the caller's actual, the helper's formal and the use in the helper.
5. Return the first failed relationship in a stable order. Distinguish a contradiction from missing
   evidence and an unsupported form in trial logs. Compare this result against the original validators.
   Keep the trial out of production decisions.

A contradiction in a required relationship is grounds for rejection. A missing mandatory field remains
a decoding error. For an unsupported source form, retain the operation's existing gap or review path.
If a valid report lacks the detail needed for a proposed check, the check is ineligible for rollout.
There is no fallback that silently passes an unverified required relationship.

### How to keep the reader small

Start from the existing bounded syntax routines. Extract a shared comparison only when two consumers
use the same meaning. An operation should identify the required relation once. It should never add
its own way to skip comments, count commas or find a declaration. Treat the earlier-use example as
a test of where to stop. If the solution needs to parse arbitrary expressions, try recording fewer,
more precise facts at the source before expanding the reader.

Apply the same ownership rule to every language. A contributor adding Go should be able to find
the call syntax in the Go reader, the operation requirements alongside the analyzer and the shared
relationship checks in one place. Keep related checks together. Aim for files under 500 lines and
split at a change in responsibility. A separate file for each function makes one binding harder to trace.

Keep reusable declaration facts separate from invocation-dependent assignments. If measurements show
a need to cache, scope reuse to one validation and key it by source identity, exact text, bounds and
syntax role. Check conflicting copies before reuse. Keep caches bounded and avoid pairwise scans across
all findings. Comparing a small fixed set of excerpts within one binding is a different cost.

## Alternatives worth comparing

| Approach | Benefit | Cost and decision |
| --- | --- | --- |
| Correct the existing local checks and share only tests. | Smallest production change. Keeps language differences explicit. | This is the baseline. Choose it on a tie. It leaves repeated relationship checks where consumers differ. |
| Derive bounded positions and share the comparisons. | Works on existing evidence. Both readers can apply the same rule offline. | Recommended trial. Reject the design if the bounded reader grows into a second grammar or loses existing forms. |
| Use the existing parser to read snippets again. | Strong syntax recognition on complete files. Useful as an independent test reference. | A fragment can require invented surroundings and error recovery. Repeating parses adds cost. The installed Agent cannot link the current grammars. Use the original source tree in scanner tests. |
| Save machine-derived roles, names and offsets. | The producer knows the exact argument, parameter and earlier value while the tree is open. Smaller readers may be possible. | First compare these facts in memory. Stored labels alone can be changed with the spans. Consider a versioned format only for a measured gap. |
| Require original source or a trusted signature. | Matching source permits reanalysis. An independently trusted signature could attest who produced particular bytes. | Changes deployment and trust requirements. A signature cannot correct a mistaken binding. Keep standalone offline intake available. |

For a concrete test of machine-derived facts, have the producer identify the initializer value in the
annotated array by its parent site, child byte range and role. Compare the range with the exact source
bytes. Move the range **and** role to the annotation in a second copy. If the reader can detect that
change only by reconstructing the entire expression, the new fields have moved the work, with an added
compatibility cost. Document the remaining trust assumption before proposing any format change.

## Trial, decision and rollback

**Establish the baseline.** Pin the source revision, toolchain, corrected local validators and inert
fixtures. Inventory which excerpts are complete, clipped or absent for each operation. Keep the original
expected records and negative controls. Reuse compatible saved captures. No sample execution, downloads,
network calls or model judgments are needed.

**Compare independently.** For Java fixed and request destinations, compare facts derived from source
nodes with those reconstructed from the saved excerpts. Retain a second implementation only in tests
during the comparison. Include the Python counterexample before designing a cross-language interface.
Use one mutation table for both native readers, following the
[operation-function corpus](../../scan/cli/testdata/operation-function/mutations.json). Give each mutation
an expected reason so an unrelated parse failure cannot count as a success.

**Exercise every applicable path.** Check selection, offline request previews where questions exist,
Scan and Agent intake of standalone findings, and paired runs with refreshed digests. Include direct and
forwarded inputs, repeated literals, helpers shared by callers, renamed declarations, Unicode, multiline
signatures, byte limits, clipped evidence and unsupported forms. Keep registration fields and earlier
effects. Compare single-worker and mixed-worker results. Use the existing
[shared Java method tests](../specifications/scan/java-shared-methods.md#acceptance-and-tests)
to check one card with two callers, a selected subset and an independent browser entry. Where an
entry form lacks an adapter, keep its proposed case separate from measured coverage. A queue
adapter and cross-service tracing require later contracts.

**Decide from the following evidence.** These are proposed acceptance criteria. No trial results are claimed.

| Measure | What would justify adoption |
| --- | --- |
| Correctness | Every supported original passes. Every observable contradiction fails for its intended reason in both readers. All differences from the validated baseline are explained. No valid candidate disappears or gains protection. |
| Output | Identical IDs, order, grouping, evidence, gaps, decisions, report bytes and unaffected request bytes for deterministic fixtures. Account for volatile metadata separately. Zero extra model questions. |
| Work | Measure 1, 32 and 128 calls, then vary declaration size independently. Count source visits, bytes examined, allocations, median elapsed time, peak retained memory and report and preview bytes. Separate production, selection and each reader. Repeat both versions under the same settings. |
| Growth | A longer declaration is read once per source declaration during production. Reader work grows with the total bounded evidence read. No unbounded cache or scan of every call for each declaration. Investigate a repeatable time or memory regression before rollout. |
| Maintenance | Compare total code, duplicated rules, branches and files touched to add the second consumer, including both native projections and language-specific syntax. Require fewer repeated rules and lower total complexity. Keep local checks on a tie. |
| Independence | Verify the installed Agent builds with cgo disabled. An independent reviewer traces one supported binding and one unresolved case and tries a new coordinated substitution. |

**Stop or narrow the change** if readers disagree, evidence is insufficient, an original is lost, a new
syntax exception is needed for each review or the proposed sharing costs more than it removes. Keep the
corpus and documented failures. A Java-only improvement can stand on its own when Python lacks equivalent
evidence. A broader change needs its own decision.

### Compatibility and release

The [version reader](../../internal/reportversion/reportversion.go) checks schema, presentation and,
when present, the shared-code rule before interpreting fields. Test historical captures with matching
marks separately from incompatible captures. Preserve the existing rescan message for incompatible
versions. Never relabel an old capture to make it pass.

For an accepted in-memory change, replace one relationship at a time in a separately specified change.
Ship both projections together. Remove the redundant implementation after parity. Keep the old
regressions. Roll back by reverting the changed comparison and projections together, retaining the
corrected baseline and mutation tests. Unrelated cleanup stays separate.

If a required fact is missing from valid saved runs, bring back a separate format decision. Name the
affected captures, the exact new evidence and its byte cost. Explain whether omission remains valid.
A mandatory incompatible change needs coordinated version handling, writer, schema, readers, documentation,
rescan guidance and a plan for reports created during rollout. Reverting a writer alone would leave
those reports behind. The [saved results contract](../architecture/saved-results.md#the-two-readers)
owns that migration.

## Decisions for the owner

- Approve the offline comparison with the corrected local checks as the baseline.
- Decide after measurement whether to share just the corpus, the Java relationship checks or a small
  comparison used by two languages.
- Defer any report change until a specific missing fact, its independent check and the cost of
  supporting past reports are clear.
