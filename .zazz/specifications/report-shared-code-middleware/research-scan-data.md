# What survives the trip from source to a repair packet?

At `93ccd381` an engineer can follow a recorded operation back to a route. The packet loses the
scope of a setting, the access evidence on the entry and the relationship between two operations
inside one function. It also repeats a great deal of information about other callers.

I checked the Go paths below, counted records in three design examples and ran the existing
`remediate scan-packet` command in inspection mode against published reports and a test capture.
These are observations about saved data. No application was rescanned or judged. Paths beginning
with `langjs/`, `langpy/`, `langphp/`, `parse/`, `report/`, `judge/` or `analysis/` are under
`scan/internal/`. Agent Go paths are under `agent/internal/codescan/`.

## 1. Where does each fact go?

The common path is `report/bundle.go`, `writeBundle`. It calls `Enrich` in `report/findings.go`,
writes the indented report, then renders views. `describe` makes one finding for each use.
`groupSinks` in `report/grouping.go` marks later members with `grouped_into` and lists their
use IDs on the first. Kind, file, byte range, status and configured logging matter. Outbound
observations also need equal proof. `analysis/shared_code.go`, `SharedCode`, runs last.

On the other side, `packet.go`, `RunPacket`, calls `packet_prose.go`, `loadCaptureForPacket`.
`intake.go`, `loadCaptureBytes`, validates any manifest digest, decodes the report, indexes
records and calls `project`. Finding prose is decoded separately from those same bytes.
`packetIndex.packet` builds selected items. `packet_shared.go`, `addSharedPlaces`, adds
the places they touch, including unselected members. `encodePacket` writes the response.

### A shared function

In the [saved Juice Shop run](../../../scan/testdata/saved-reports/juice-shop/findings.json),
`lib/webhook.ts` has 70 uses at line 18 and 42 at line 40. Each span has 42 distinct entry IDs.
Selecting `GET /.well-known/security.txt` returns four items at 18 and one at 40.

| Boundary | Evidence and loss |
| --- | --- |
| Adapter | `langjs/helper_flow.go`, `enterHelper`, records `helper_definition` in context. `langjs/flow.go`, `evalCall`, emits outbound observations. `langjs/log_sinks.go`, `recordLogSink`, can pass a log to `configuredLogEmission` in `configured_logging.go` and `parse/configured_logging.go`, `ConfiguredLogging.Uses`. |
| Saved use | `analysis/analysis.go`, `CandidateUse`, carries `id`, `entry_id`, `invocation_context_id`, `kind`, `sink`, `dependencies`, `context` and assessment. The helper starts with `async (challenge: …`. Its binding name lies outside the saved expression. The 70 outbound uses here have empty dependencies. |
| Place | `sharedHelpers`, `sharedSmallestHolder` and `sharedPlace` in `analysis/shared_code.go` can pick a title and join entry and use IDs per operation. The holder itself disappears. No relation joins the two spans. This published run predates `shared_code`. The newer fixture in section 5 exercises that path. |
| Packet | `wire_scan.go`, `decodeReport`, reads the use. `packetIndex.packet` follows invocation → dispatch → callable for `caller`, which may be an outer handler. `packet_locations.go`, `useEvidence`, carries roles, kinds, dependency indexes and locations, capped at 128. `operationSite` compares exact spans. Neither yields the name `notify` or groups its two lines. |

The capture establishes the emitted fields. It does not identify which internal traversal visited
each invocation or whether unrecorded callers exist.

### A setting

In the [saved Symfony run](../../../scan/testdata/saved-reports/vuln-symfony/findings.json),
`langphp/configuration_symfony.go`, `emitFramework`, supplies `csrf_disabled`, `false`,
`project` and the setting at line 4. `langphp/configuration.go`, `emitConfig`, stores
`configuration`, a setting sink and completeness evidence for the setting and its scope.
`configEntry` picks the first available invocation under the project root, with a first-record
fallback. Without an entry or invocation the code has a `configuration_entry_missing` gap path.
The four settings here ride `ANY /admin`.

`wire_descriptor.go`, `savedConfiguration`, reads check, setting, joins and mitigations. It
omits value and scope. `deriveDescriptorOperation` uses the check as the operation name.
All four packet items retained the line and a `completeness:scope` location. None had a
structured scope value. In the DVWA example `langphp/configuration_deploy.go`, `emitIni`,
uses `deployment` for `allow_url_include` and takes the same path. I could verify that producer
and the illustrated setting at `php.ini:5`, but had no matching DVWA bundle for a packet replay.

Two details matter for the design.

- `judge/bundle.go`, `wireBundle`, passes `wireConfiguration` the configuration. In
  `judge/configuration.go` it returns the whole object. Changing its scope or adding a serialized
  member there changes request bytes. `scopeMapped` also checks for empty scope and unresolved mapping.
- The fourth Symfony item at `Dockerfile:50` is `scheduled_privileged_writable`.
  `langphp/configuration_schedule.go`, `emitSchedules`, records the job, command chain and ownership.
  Calling it “the container runs as root” overstates what this record says.

### Middleware and access

I used an entry with saved access sources and actual items in the published Juice Shop run.
`langjs/route_analysis.go`, `analyzeHTTPHandler`, calls `expressAccess` and sets entry access
for a non-`none` result. `langjs/express_access.go`, `expressAccessForNodes` and `chainItems`,
record source evidence. The checkout POST entry has `authentication: required`,
`access_registration` and `access_middleware` at line 384 (`security.isAuthorized()`)
and `access_library_call` at 52. `langjs/middleware_context.go`, `middlewareContext`, can
independently place registration and handler evidence or gaps on individual paths.

`analysis/authorization.go`, `EntryAccess`, also allows roles, gaps and `rejects_all`.
`wire_scan.go`, `entryAccess`, retains authentication and sources only. `wire_report.go`,
`index`, passes access to `wire_protection.go`, `validSavedResult`. It already has a consumer.
`wire_descriptor.go`, `deriveDescriptorEntry`, and `packet.go`, `packetEntry`, omit access.
All four selected items lacked that field and their evidence lists contained no access kinds.
A name could still occur in incidental prose. No saved ordered definition chain follows from it.

The separate `GET /orders` example needs a source naming `requireLogin`. The illustrated
`requireApiToken` argument is a different observation. The original bundle was unavailable.
No identity between these two labels or runtime behavior follows from the example.

### How well does Code Scan recognize shared code today?

**The existing grouping works on the small recorded examples. Caller coverage is still
unmeasured beyond those cases.** A correct grouping cannot recover a route missing
from the input. A second limitation is visible in `notify()` above. Even with both sets
of 42 callers, the saved uses have no durable link to their common definition.

| Question | Answer at `93ccd381` |
| --- | --- |
| What does Tree-sitter provide? | [OpenParser and Span](../../../scan/internal/parse/syntax.go) select a grammar and convert syntax node positions to lines and byte ranges. The `evidence` methods in `langjs/analysis.go`, `langpy/modules.go` and `langphp/modules.go` pair those spans with file digests. A syntax node has no list of routes that run it. |
| Where do callers come from? | `parse/entry_context.go`, `RegisterInvocation`, records dispatch context. The adapters supply uses with an `entry_id`. [SharedCode](../../../scan/internal/analysis/shared_code.go) joins uses with known entries and findings. For operations it needs source-backed evidence. It never traverses the source to search for additional callers. |
| What gets fingerprinted? | Within a report, `SharedCode` indexes a candidate by role, file, start byte and end byte. `SharedPlaceID` hashes those fields plus the file digest, in that order, with NUL separators and a `place:v1:` prefix on the result. The candidate key itself omits the digest. Names, line numbers, caller count and verdict do not enter the hash. |
| When is it listed? | `SharedCode` requires two distinct entry IDs. `sharedPlace` retains an operation or value step only if at least one use counts as a finding or Review. Quiet callers of a listed operation remain. Wrappers can qualify by registrations alone. `sharedSmallestHolder` helps choose a title, but the holder is not a saved relationship. |

I compared six uncompressed [test captures](../../../scan/cli/testdata/shared-code-capture)
from [TestSharedCodeCapture](../../../scan/cli/shared_code_test.go). For each exact sink
(file, file digest and both byte offsets) with two or more distinct entries, I compared
every entry ID and use ID to the operation rows in `shared_code.places`. All such groups
in this set met the current status condition. The pairs matched exactly.

| Capture | Shared operations | Entry and use pairs | What it exercises |
| --- | ---: | ---: | --- |
| `js` | 2 | 5 | Three callers at one site, two at another |
| `js-kind` | 2 | 5 | Same JavaScript input filtered by entry kind |
| `js-route` | 0 | 0 | One selected route cannot demonstrate sharing |
| `py` | 2 | 5 | Two operations with different caller sets |
| `php` | 1 | 3 | A separate value step is distinct from the operation |
| `next` | 0 | 0 | Two shared wrappers, no shared operation |

As a separate cross-check, the [fixture sources](../../../scan/cli/testdata/shared-code)
for JavaScript, Python and PHP each have three entries calling the lookup helper and
two calling the theme helper. `TestSharedCodePlaces` checks the corresponding three-entry
operation and two-entry value step. A seventh capture, `hostile`, was added later and is not in
this comparison. The six captures reuse inputs, include no dedicated
TypeScript case and do not measure completeness on applications in general. These are
checks of existing artifacts, not fresh test runs. [Step 02](02-functions.md#7-test-strategy)
compares a source inventory with saved uses before judging function grouping.

## 2. What can each language supply?

| Adapter | Function and name | Middleware definition and order | Setting scope |
| --- | --- | --- | --- |
| JavaScript | `enterHelper` above saves a definition on some paths. A declaration can include a name. | Express records some arguments and bodies. `router_mounts.go`, `findMounts`, handles mount paths. No entry chain. | `langjs/configuration.go`, `directoryListing`, records a literal path or `/`. `cookieSettings` records `session cookie`. `recordConfiguration` picks the first matching entry or uses `mountEntry`. |
| TypeScript | Same adapter. `langjs/next_handlers.go`, `unwrapTS` and `nextHandler`, also handle wrapped targets. Assigned arrows can lose the binding. | `analyzeNextHandler` uses `langjs/next_config.go`, `nextMiddlewareStages`. A matching stage already has order 5, project scope and body evidence. That order describes a lifecycle stage. It cannot order arbitrary registrations. | Same paths as JavaScript. The five published mount paths include `USE /ftp`. |
| Python | `langpy/calls.go`, `helperFrame`, records definition and call binding. | No comparable per-entry middleware definition list found. | No writer of `ConfigurationFacts` found in this adapter. |
| PHP | `langphp/calls.go`, `boundHelper`, records helper evidence. `langphp/symfony_routes.go`, `callableName`, qualifies actions. | `langphp/symfony_entry.go`, `analyzeSymfonyEntry`, attaches access from `symfony_access.go`, `accessFor`. Rules and firewall evidence give no general listener order. | Besides project and deployment, `effectiveSettings` in `configuration_symfony.go` preserves environment keys. `configuration_deploy.go`, `listingScope` and `emitListings`, can use a directory. |

`parse/entry_context.go`, `RegisterInvocation`, records a callable definition for a resolved
handler without requiring a name. It supplies no general lexical parent of an operation.
`langphp/entries.go`, `analyzeEntry`, uses a file and digest for `instance_id`.
`symfonyRoute.register` includes the action when available. I counted 32 instance IDs for 34
Symfony entries and 16 for 193 Juice Shop entries. These counts cannot establish application
ownership. I found no universal deployment identifier or complete coverage rate for named holders.

## 3. What does the Agent use?

`packetIndex.packet` preserves the item, group, links and answers. `sameOperation` independently
selects up to 64 peers per item. `addSharedPlaces` exports the shared list once per response
and a reference per selected item. A place without any selected use never gets into this list.

The installed [source instructions](../../../agent/assets/remediate/references/sources.md)
route engineers to [shared code](../../../agent/assets/remediate/references/shared-code.md).
They require checking other callers, including those outside selection, comparing caller needs
and closing each item independently. [Signed inputs](../../../agent/assets/remediate/references/records.md)
covers action and evidence records. I found no packet interpretation there. No guide or CLI
proves that a human followed these checks. Keep planning and closure distinct.

There is also a saved-packet reader. `packet_saved.go`, `ReadSavedPacket` checks the exact
v1 schema and `savedItem` copies an embedded entry. The review commands in
`agent/internal/review/{review,record,report}.go` depend on that projection. Merely accepting
a new schema tag would lose entry fields. [Review requests](../../../agent/assets/remediate/references/review-log.md#requests)
address selected work IDs, even when the packet mentions other callers.

## 4. Which identities survive an edit?

| Command | Code and consequence |
| --- | --- |
| `scan-inspect` | `intake.go`, `runIntake` and `project`, project one capture. `workID` hashes the findings digest and finding ID. Even an additive field in a new file changes that digest. The same original bytes keep the same work IDs. |
| `scan-locate` | `locate.go`, `registrationKey` and `locateEntry`, can relocate a unique supported registration by framework, method, path and file. Ambiguity and incomplete inventory limit the answer. |
| `scan-compare` | `compare.go`, `compareBound`, and `comparison_identity.go`, `invocationContext` and `caller`, use capture and source relationships. Card IDs have no role. |
| `scan-verify` | `verification_result.go`, `RunVerification`, and `history_work.go`, `verificationChain.step`, follow work history and comparisons. Group membership cannot close an item. |

`analysis/entry_ids.go`, `SnapshotRecordID`, and `analysis/shared_code.go`, `SharedPlaceID`,
use snapshot evidence. Inserting a line can move bytes and change the file digest. A card
can change too. No cross-edit identity or third-party alert continuity can be inferred.

## 5. What does it cost?

I counted exact file bytes and stdout bytes from `RunPacket` at this revision. Use the
[inspection request](../../../docs/agent/code-scan-evidence.md#hand-one-item-to-an-implementer)
with `entry_ids` sorted from the referenced file. Keep the output private. Both runs used
the current v1 packet writer. Neither contacted a model.

| Input and selection | Entries / uses | Findings bytes | Packet bytes | Selected items |
| --- | ---: | ---: | ---: | ---: |
| Published Juice Shop, security.txt GET above | 193 / 347 | 15,857,075 | 291,649 | 5 |
| JavaScript capture of rule 1 (`shared-code-capture/js`, deleted by issue 352), all entries | 3 / 7 | 191,441 | 94,770 | 7 |

The first has no saved places. Four peer arrays contain 64 members each with five omitted
per array. The fifth has 41. Compact JSON for those arrays alone totals 176,909 bytes,
and the five group objects total 58,729 bytes (sum of `jq` `tojson | utf8bytelength` per
value). The second has three places occupying 4,876 compact bytes. The separate development
measurements of about 431 KB for five items and 232 KB for four DVWA items used other captures.
Subtracting these runs would confound schema, selection and evidence changes.

A real after measurement requires a writer that does not exist. As a size check, a 5% increase
on the first pair is about 792,854 and 14,582 additional bytes respectively. A second full
caller list could exceed that signal by itself. It is no veto. Compare identical inputs and selections
at each implementation step. `packet.go` limits selected items to 256 and `wire.go` bounds the
response at 64 MiB. Those ceilings do not make a large packet useful.

## 6. What still requires reading source?

| Function | What the saved records save a reader from reconstructing | What the engineer still checks |
| --- | --- | --- |
| `UserPref::getFromCookie()` | Twelve entries at line 36, eleven Confirmed and one `needs_evidence` in the published run. | Which callers supply defaults, how older values are handled and what evidence is missing on the twelfth path. |
| `notify()` | The two operations, their different inputs and their common set of 42 entries. | The declaration binding, configuration variants, other callers and separate behavior expected at each operation. |
| `dvwaHtmlEcho()` | The design example groups 83 records across 25 entries at line 388. The same entry may supply several values. | Which fragments are intentional markup, where each value is prepared and which pages depend on the current output. |

`analysis/shared_code.go`, `SharedCode`, can only enumerate recorded uses for operations.
`report/finding_types.go`, `findingTypeIDs`, can distinguish stored and reflected output and
can append a second classification. `packet_locations.go`, `useEvidence`, supplies coordinates.
None establishes a complete caller list, the intended contract or that one edit suffices.

## 7. What does the scanner collect without framework names?

Added 2026-12-17 against `fef2aa39`. Since the function entries, each language reader records
the lines that hand a function of the project to code outside the project. That code names no
framework: `function_uses.go` in `langjs`, `langpy` and `langphp`, `langphp/function_handed.go`
and `analysis/function_mentions.go`.

| Evidence kind today | What the line is | Example |
| --- | --- | --- |
| `function_reference` | The function is an argument or a return value | `app.use(requireLogin)` |
| `function_mark` | A decorator or attribute on the function or its class | `@app.before_request` |
| `base_class` | The class extends a class of a package | `class Sub implements EventSubscriberInterface` |
| `package_import`, `function_import` | Where the package or the class comes from | `from django.dispatch import receiver` |
| `function_mention` | Another file names the function, its class or its file, found by a text search | a class name in a configuration file |

In a free scan of the Django sample a middleware function is already a function entry. It was
found through the line that returns it. No Go code knows what a Django middleware is.

Three limits matter for [06](06-middleware.md).

- The collection starts at a dangerous call. A registered function without one is not listed.
- At most eight lines are kept for one function. A further line is cut without a count today.
  [Issue 328](https://github.com/zazzcode/zazzles/issues/328) plans the count and the
  collection for methods handed through their class or instance.
- Python and PHP build the uses of all functions once for a scan. JavaScript resolves the uses
  of one function on demand. Asking for many functions has a cost that 06 measures.

Readers that name a framework exist and stay. They are not extended or removed by this bundle.

| Existing reader | What it knows by name |
| --- | --- |
| `langjs/{express_access,middleware_context,router_mounts}.go` | The order of an Express chain and which mount covers which route |
| `langjs/{next_config,next_stages}.go` | The Next.js project middleware file and its matcher |
| `langjs/{graphql_entries,grpc_entries}.go` | Resolvers and service methods of the libraries they read |

A free scan of the NestJS development application of 2026-12-17 gives 166 entries: 140 routes known
only by their form and 26 function entries. No reader names NestJS. None of the seven
settings in the sample's own catalog is recorded.
