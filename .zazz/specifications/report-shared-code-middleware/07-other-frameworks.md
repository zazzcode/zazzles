# 07 · Request hooks and listeners in Flask, Django and Symfony

## Why we need this

A reader can open a Python view or PHP controller and still miss code registered elsewhere.
A Flask hook can belong to one blueprint. A Django project can register the same middleware
for every view. A Symfony listener can be registered for the moment a controller is selected.
Showing all three as ordinary calls from the handler would hide when and where they apply.

## Work included

The three contracts belong to this work bundle. Each is independently reviewable after
[06](06-middleware.md). This page is their shared reference. It requires no separate branch.

| Contract | Why the adapter needs its own rules | First supported observation |
| --- | --- | --- |
| [07a · Flask](07a-flask.md) | The object that registers a request hook determines its reach. | A named hook on a bound application or an unambiguously mounted blueprint. |
| [07b · Django](07b-django.md) | A middleware list belongs to a settings profile. URL patterns alone cannot identify it. | A literal list linked to the selected project's root URL configuration. |
| [07c · Symfony](07c-symfony.md) | Service registration, event and priority are independent of a controller's access settings. | Explicit service listener tags and directly registered subscribers with literal events. |

For instance, a hook on a catalog blueprint is listed for the catalog routes. A hook
registered through the same blueprint for the whole application also appears on checkout.
A different application mounted in the same directory must not inherit either hook.

## What we could verify

We inspected source and counted `entries[].http.framework` in the published reports.
These are historical entry counts, including separate methods. They measure the potential
audience for the feature. A count of matching declarations below is a source inventory
within the specified subset. It says nothing about runtime middleware coverage.

| Input and pinned revision | Observation | Use in acceptance |
| --- | --- | --- |
| [ThreatByte](../../../docs/samples/ThreatByte/metadata.json) · `ede28f27e7e5` | 18 Flask entries and five separate RESTX entries. One direct Flask constructor. No direct `before_request` or `before_app_request` registration found in tracked Python files. | Confirm unrelated entries and RESTX stay unchanged. |
| [VulnPy](../../../docs/samples/vulnpy/metadata.json) · `b81885e58283` | 478 Flask and 632 Django entries. The two Flask launchers contain four constructors and four blueprint mount calls, including reuse. No direct before-request hooks found. Two Django launchers call `settings.configure` with a root URL configuration. Neither supplies a literal middleware list there. | Test ambiguous mounts and missing profile evidence. Another framework's similarly named list cannot supply Django facts. |
| [vuln-symfony](../../../docs/samples/vuln-symfony/metadata.json) · `086f81f94150` | 31 Symfony entries. A service configuration file is present. No explicit kernel listener or subscriber tags, listener attributes or subscriber method declarations found in tracked application PHP and YAML. | Check the distinction between configuration availability and registration evidence. |

None of these observations proves a positive end-to-end registration. Each implementation
must exercise neutral positive fixtures and record a separate pinned real example with an
independently reconciled registration. The owner plans to supply a Django project. The
current mixed-framework sample cannot substitute for that check. Positive Flask and Symfony
projects still need to be selected and pinned. For each adapter a missing real sample blocks
its sample audit and final acceptance only. Record pending evidence, proceed with independent
fixtures and keep other adapters moving. Do not report a pass for a pending audit.

## Common contract for every adapter

The planned [rule 3](design.md#24-middleware-registrations) in 06 and the
[frozen packet schema](05-agent-packet.md#4-decisions) in 05 already reserve every field.
Use the same writer, scanner and Agent checks, response limits, stable anchors and membership
rules. No adapter changes the wire format, migration path or common grouping algorithm.

1. Attach observations only to existing HTTP entries. Preserve the preselection application
   boundary and intersect membership with retained entries afterwards. Reuse a proven
   `applications` row by normalized root. Where roots collide, omit the ambiguous application
   reference and comparisons. Do not broaden a setting's scope or cross service boundaries.
2. Record `applied_by` at the registration site, `phase`, `resolution`, nullable `order`,
   `middleware_id`, `import_name` and `gap`. Use original byte spans and digests. Reference
   the actual callable through `shared_code.middleware` once. Display labels are data.
   Preserve repeated registrations, including one definition registered at two phases.
   No extra source excerpts, handler uses, invented invocation or duplicated card.
3. Distinguish an unrecorded chain (absent) from a fully inspected supported subset with
   no registrations (empty array). When a known site has uncertain applicability, record
   `conditional` or `unresolved` as in the design. Missing project or irrecoverable site
   evidence means omit the chain. If order cannot be established, leave every order null.
   Incomplete chains cannot support a comparison. Do not convert existing access, wrapper,
   routing or gap evidence into middleware just because a label looks familiar.
4. Display the phase, registration, definition when known, recorded route count and limits
   in the existing route section. Give one shared summary for a definition variant on two
   distinct entries. Use “Registered” and “Order unknown” where appropriate. A registration
   can be skipped at runtime. The Agent gets the same occurrences, definition directory
   and bounded `middleware_context`. Preserve nulls and omission counts. No new verdict.
5. Build adapter indexes alongside existing reads. Traverse registrations once and join
   them by stable project and owner keys. Count actual edges, including repeated occurrences.
   Do not scan a module or directory anew per entry. Measure high fan-out explicitly.
   Keep all source checks in the adapter. Shared readers validate the recorded relationships.

## Acceptance shared by 07a, 07b and 07c

Each specification names the tests that run this matrix. Perform every row on its own data.

| Check | Evidence required |
| --- | --- |
| Source and saved records | Two routes with a shared definition, a third with different evidence, a second project, one route without work, unknown and empty cases. Assert actual tuples, ID recomputation and selection pruning. |
| Both readers | Feed the same complete capture through `analysis.ReadSaved`, `scan-inspect` and both packet versions. Reject an unknown phase, incompatible kind, missing definition, bad digest, duplicate ID or invalid order in unpaired mutations. Then validate an intact manifest pair. Keep old and future-version controls from 06. |
| Reader and Agent | Compare HTML and text links, labels and exact member sets with v2, including a selected no-work entry. Test print, narrow layout, keyboard, script off, and a long roster. Check 128 additional callers plus one, selected caller beyond cutoff, omitted totals and v1 notes. |
| Parity | Compare the parent on identical source. Remove only permitted registration and application additions before comparison. Pin entry, invocation, use and finding IDs, gaps, requests, access, evidence, card membership, SARIF projections and status. Compare work IDs only on identical saved bytes. |
| Sample audit | Pin revision, input files and options. Count registered forms, supported sites, ambiguous sites, distinct definitions, actual route edges, unknown chains, ordered chains and folder comparisons. Reconcile all in a small sample, or the first, last and one of each form and uncertainty in a large one. Explain missed and unexpected links. |
| Cost | Follow [00](00-performance.md#7-test-strategy) for parent and candidate, unchanged control, doubled entries and doubled chain length separately. Report file reads, elapsed time, peak RSS and artifact sizes, including the no-hook case. Record any safe improvement attempted and the result. |

**Why existing captures can change.** A Flask application with no hooks can acquire
an explicit empty list. Even that changes exact writer bytes. In 07a compare the Python
captures in `TestSharedCodeCapture` and `TestStrategyCapture` and the Python digest in
`TestOutboundComponentEvidenceParity`. For every adapter check `TestArchitectureBaseline`,
which pins the report and shared-code hashes separately. Keep earlier capture bytes for
reader replay in the adapter's fixture directory. Compare the parent and candidate
records before updating any affected pin. Isolate just the new application and
registration facts, including empty lists. Assert them separately and require parity
of everything else. Leave unchanged pins alone. A changed request, strategy, SARIF
result or other unexplained difference fails the check.

Use the [series gates](README.md#implementation-gates) and the three contracts' named tests.
Keep raw evidence private. Missing live or sample evidence must be recorded as outstanding.
The last sibling repeats the integrated cost check and all landed adapter journeys.
