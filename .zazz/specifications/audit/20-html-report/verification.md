# Audit 20 verification

[Contract and owner walkthrough](README.md#5-fixture-and-owner-walkthrough) · 20 December 2026

## Inputs and release boundary

The reference is the [Juice Shop findings](../../../../docs/samples/dependency-audit/juice-shop/findings.json)
and [companion](../../../../docs/samples/dependency-audit/juice-shop/remediation.json) from
11 December at 11:32 UTC, revision `bbcf269`. The public pair omits the raw bundle and dependency
stream. The fixture tests validate the companion digest, use the recorded candidates and construct
the digest without trials. No live requests, updated metadata or HTML inputs were used.
Verified bundle replay was tested separately. The gallery is a separate change.

## Automated checks

The initial fixture test found zero matching records for all five lists in the original renderer.
The same assertions now reconcile the following quantities.

| Unit | Result |
| --- | --- |
| Affected instances | 40 production + 17 development = 57. Critical 9, High 28, Moderate 19, Low 1. |
| Root and Frontend | 49 and 8 affected. Projected clears 43 and 7. Remaining 6 and 1. |
| Proposed plan | 55 saved rows, 11 changes, 50 projected clears. Phases cover 21, 7 and 22. Six upgrades and two grouped changes flag a likely refactor. |
| Decisions | Four replacements, two further parent upgrades and one unverified resolution. |
| Other counts | 53 package records, 145 advisory IDs, 154 ID sets and 185 occurrences. Four IDs have mixed coverage. Four installed releases have deprecation notices. Publication activity was unassessed. |

Run from the repository root.

```sh
go test -count=1 ./audit/... ./internal/projectsettings ./internal/reportview
go test -count=1 ./agent/internal/intake ./agent/internal/comparison ./agent/cli ./tools/docguard
go vet ./...
```

The CLI tests cover fresh reports with fake tools, captured imports, detached replay, explicit
projects, invalid settings before replacement, golden HTML, lifecycle replay, evidence disclosure
and the existing first-screen negative control. The replay comparison hashes the findings,
companion, manifest, digest, dependency stream, summary and evidence before and after rendering.
The Agent reads the machine artifacts. Refactor targets are a transient presentation field under
the excluded candidate view. No Agent schema or saved JSON changes are required.

| Measurement in bytes | Before | After | Limit |
| --- | ---: | ---: | ---: |
| Juice Shop, same saved pair without source credit, cards | 604,549 | 792,090 | — |
| Juice Shop through the saved residual table | 55,111 | 52,295 | 99,200 |
| Two-controller first screen | 15,805 | 12,835 | 20,800 |
| Graph first screen | 38,441 | 35,486 | 51,600 |
| Size fixture with 363 occurrences and 13,794 references | 1,054,456 | 1,173,112 | 1,200,000 |

Juice Shop opens in cards, rows or split at 792,090, 792,089 and 792,090 bytes.
The corresponding two-controller files are 96,498, 96,497 and 96,498 bytes.

All seven samples now open on Expandable rows. The selector order and the embedded
default were checked in offline Chromium. Explicit cards and split settings remain valid.
The reference measurement uses the cards variant for comparison.

## Browser walkthrough

[Overview](verification/summary.png) · [Cards](verification/cards.png) ·
[Rows](verification/rows.png) · [Split](verification/split.png)

The screenshots show generated HTML in offline Chromium. Start with the
[application sample](../../../../docs/samples/dependency-audit/juice-shop/report.html)
after the gallery update. With a full run folder, reproduce each opening layout using
[the saved report command](../../../../docs/audit/guides/saved-audits.md#replay-or-render-without-a-network).

1. Open each default. Switch all six ways and press the active button again. Check the five
   list counts, disclosure states, keyboard focus, page two, return links and reload. The
   group name is accessible and the three button labels appear on screen.
2. Open **Check runtime** with Enter and close with Space. Both project sources are available.
   Support ending applies to the declaration. Deployment needs verification. Check the phase
   filters for 2, 7 and 2 changes and the independent refactor filter for 8.
3. Follow Root steps 2 and 18 and Frontend steps 2 and 9 from the plan and saved detail.
   Expect 17, 15, 3 and 4 packages respectively. Root step 2 links 18 instances with
   severity counts 2/13/3/0. Frontend step 2 has 1/0/2/0. Follow an advisory and return twice.
   Check Root step 12, both remaining links and the separate parent alternative.
4. Inspect crypto-js in split. Both advisories open. Collapse manually, step forward and back,
   then search for one and zero matches. Exercise the hbs decision, instance and package.
   Check the narrow keyboard return at 320 px. Desktop and intermediate widths also passed.
5. Print the filtered change set and check each matching change appears once. The Chromium
   A4 exports for the full instance list and a single handlebars 4.7.9 result had 42 and 16
   pages. Text extraction found Critical, Critical and Moderate in both. With scripting off,
   open the native disclosures and check the same three labels. The comparison from the
   saved npm base and fix-one fixtures is 18,782 bytes and contains no script.

## Package workflow checks

Three red tests exposed missing first-class workflow panels. The revised Symfony report
includes 22 saved actions (one PHP prerequisite, 18 Composer refreshes and three upgrades)
and three decisions with recorded blockers. ThreatByte has one independent package recommendation
and three unresolved assessments. Capital has two recommendations and one decision. All three
use package units without projecting installation clears.

`TestPinnedRecommendationBundleViews` starts from a controlled Python requirements project.
The CLI runs with `--remediation-facts`, a fixture tool response and a local registry stub.
Regenerating the full bundle offline reproduces the HTML exactly and preserves all machine files.
The public samples do not contain these raw inputs. A normal report command on copies of the
five public pairs withheld the digest and recommendation details as expected.

Comparison with the previous rendered ledger identified 36 missing installed versions for
Juice Shop and three for Next.js. Matching project, manifest, package and location to the
recorded controller action restored those fields. Two Juice Shop target runtime constraints
are absent from the public data and stay unknown. A complete replay needs the original bundle.

## Catalog and investigation follow-up

Capital and ThreatByte show **Needs investigation** for an inconclusive search. The
Capital decision links to the package and coverage notes. In Chromium without scripts
the original instance tab showed zero even when counts were unavailable. The corrected
label says **unavailable** for package-only examples. The fixture test checks the label,
runtime recommendation, image and reason. Original findings and companions remain unchanged.

The seven-app index has 50 distinct local file links. Offline Chromium resolved every
one with scripting disabled and no horizontal overflow at widths of 320, 560, 561, 768,
921 and 1280 pixels. The seven report pairs and the seven inventories were verified
separately. All seven application names link to project home repositories. Pinned
revision links are separate. Chromium confirmed the package URLs and versions of all
2,611 inventory rows against the SBOMs, with no overflow at 320 and 1280 pixels.
The December 12 DVWA baseline covers the API Composer lock, with one recorded package
and two advisory IDs. The GraphQL projection covers 46 PyPI pins, with 13 package
records and 56 IDs. One VCS dependency and frontend assets remain outside that capture.
The archived pairs match the saved checksums. The API lock digest and all projected names
and versions match the pinned upstream inventories. The standard report command withheld
the digest for both archived runs. Only the curated gallery uses the verified pairs.
Each of the 14 indented views parsed back to the original data in script-free Chromium.
Machine downloads remain byte-identical.
See the [pinned inputs and regeneration instructions](../../../../docs/samples/dependency-audit/README.md#provenance).

## Open review and integration

- The independent review log is on the [drafts](https://github.com/zazzcode/zazzles/stack/367). Owner visual acceptance remains pending. Browser evidence covers Chromium.
  Check other supported browser and printer combinations during acceptance.
- Reconcile shared settings, controls and styles with the parallel Scan work before integration.
  Confirm Coverage & limitations and Evidence → Run settings side by side, then check installer
  output and the Agent logging reader before recommending a project settings change.
- Collection defaults and any freshness backfill remain outside this work. Keep the original
  sample JSON and the independent native advisory snapshots intact.

## Review regression cases

- A project with only unresolved assessments still contributes decisions. In a mixed
  installation and package report, both sets of actions appear once, with installation
  credit restricted to the saved installation plan.
- Root step 12 has one incremental clear and 11 distinct advisory IDs across its five
  affected installations. Two affected installations remain.
- In split view, changing the name sort on package page two keeps the matching selected
  package. An offline browser check with informational and unknown sample labels put
  critical first, informational before unknown and isolated the informational record.
