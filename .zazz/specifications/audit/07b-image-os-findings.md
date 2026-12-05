# Dependency Audit 07B image OS lifecycle and package findings

Draft, 2026-12-05. Third review unit in the agreed
[audit improvement plan](08-remediation-facts.md#platform-follow-on-and-pr-sequence).

## 0. Capability

Report the operating-system distribution, release and OS package findings from a supplied
Trivy image report bound to an image digest and platform. Preserve distribution-specific fixes,
lifecycle, evidence age and coverage gaps.

## 1. Required reading

- [07A image inventory](07a-service-driver-and-image-declarations.md#4-decisions),
  [08A totals and replay](08a-run-record-and-totals.md#4-decisions) and
  [02 sources and cache](02-enrichment.md#4-decisions).
- [Trivy image JSON format](https://trivy.dev/docs/latest/configuration/reporting/#json),
  [Trivy OS package advisory sources](https://trivy.dev/docs/latest/scanner/vulnerability/#os-packages)
  and [OCI image index](https://github.com/opencontainers/image-spec/blob/main/image-index.md).
- [Debian releases](https://www.debian.org/releases/),
  [Debian security FAQ](https://www.debian.org/security/faq) and
  [Alpine release branches](https://www.alpinelinux.org/releases/).

## 2. Invariants

1. Associate package evidence with a concrete image manifest digest and target platform. Keep
   declared tag hints apart from observed OS data.
2. Report lifecycle and advisory coverage separately. A supported OS can still have package
   vulnerabilities. Missing inventory, unsupported distribution, or absent advisory data
   yields a coverage reason.
3. Preserve the scanner's distribution-specific package matches and fixed revisions.
   Keep platform counts independent of application dependency counts and current failure gates.
4. Replay from recorded evidence. Keep the default audit free of image pulls, builds,
   container execution and registry authentication. Use deterministic code.
5. Base OS assessment depends on the image subject and package inventory. Apply the same
   assessment to JavaScript, TypeScript, Python, PHP, Symfony and repositories with no language
   manifest. Keep OS packages separate from application package-manager findings.

## 3. Scope and review shape

Build on the 07A image model under `audit/internal/platform/`. Add bounded input and evidence
validation in `audit/cli/`, the platform result and presentation in `audit/internal/{model,report}/`,
and fictional digest and package fixtures under `audit/testdata/platform/`. Update
`docs/audit/` and `.zazz/architecture/sca-design.md`. The first adapter covers Debian and Alpine
through caller-supplied Trivy image JSON SchemaVersion 2 exports. Collecting reports, importing
standalone SBOMs and deployed-host scans have distinct input contracts.

## 4. Decisions

- **Bound evidence.** Accept a report through a repeatable `--image-report <binding.json>` on
  `audit run`. The binding identifies an inventoried declaration, the normalized image
  repository, concrete image manifest SHA-256 digest and OCI platform. It names the Trivy
  report file relative to the binding and carries its SHA-256 hash, scanner version, scan time,
  and whether the producer completed an unfiltered OS package vulnerability scan. Record the
  vulnerability database timestamp when the producer provides it.
- **Lifecycle.** Dated vendor tables evaluate an OS release explicitly identified by the input.
  A tag that names a distribution and release can contribute declared lifecycle evidence. A
  generic or floating tag leaves the actual OS release unknown. Preserve support distinctions
  such as Alpine main vs. community or Debian LTS when the evidence supports them.
- **Advisories.** Accept `ArtifactType: container_image` and OS results with
  `Class: os-pkgs` and supported distro type. Require the OS result to agree with the report's
  distribution and release evidence. Join imported vulnerabilities to inventoried packages within
  the same result and retain the exact installed revision, advisory ID, available fixed revision
  and source. Preserve the distro scanner's match without re-evaluating package names against
  language or generic upstream vulnerability feeds. Keep build-stage image evidence and
  shipped-image evidence tied to their respective subjects.
- **Report.** Show declared and observed versions, inventory coverage, OS lifecycle, and
  package advisories in the platform section. Keep all declaration associations but count the
  assessment once per manifest digest and platform. Any later CI gate for platform findings
  needs its own contract.

### Subject verification and coverage

Validate the report hash and the declaration's repository, digest and platform where declared.
Compare applicable Trivy repository digests and image configuration platform fields against
the bound subject. A repository digest can identify a multi-platform index, and Trivy's
`ImageID` can identify its configuration. Never substitute either for a concrete manifest
digest. A binding that associates an index with a manifest must supply the index bytes so
Audit can check the index hash and the named child descriptor's digest and platform. Reject
conflicts, including a declared digest that names a different manifest or lacks the required
index-to-child match. A tag-only declaration can use a binding to a concrete subject. Label the
association as caller-supplied and report how it was checked. A tag without a binding has
unknown observed coverage.

Read only bounded regular files local to the binding, reject traversal and symlinks, and
persist the verified hashes and normalized OS evidence. Exclude raw Trivy image configuration,
environment values, image history and unrelated scanner results from persisted inputs and
diagnostics. Replay restores the assessment without the original report files or a scanner.

Use distinct statuses for no report, invalid association, unsupported distribution, incomplete
scan and assessed. Record a zero-finding result only for a matching supported OS result with
valid package inventory and a completed unfiltered scan. A filtered or incomplete report may
retain validated positive findings with incomplete coverage. When the database age is unavailable,
record it as unknown.

## 5. Implementation rules

Apply [08A §5](08a-run-record-and-totals.md#5-implementation-rules). When branches overlap,
verify the parent-to-child diff and treat the [07A declaration interface](07a-service-driver-and-image-declarations.md#4-decisions)
as the seam. If it needs a change, land that change on its owning branch before rebasing this
slice. Test missing and mismatched evidence before reading real inputs.

## 6. Acceptance criteria

| ID | Passing behavior | Verification |
| --- | --- | --- |
| AC-1 | A Trivy export tied to a matching child digest and platform supplies observed OS evidence. A verified index-to-child mapping works. Reject the wrong report hash, wrong child, wrong platform, and a config digest in place of a manifest digest. A mutable tag alone has no observed coverage. | `TestImageInventoryAssociation` |
| AC-2 | Separate Debian and Alpine fixtures each import a vulnerable package at its distro revision and a fixed control at the same upstream version with a vendor backport. Preserve Debian epoch/revision and Alpine `-rN` information. Identical package names from another distro release do not inherit a finding. | `TestDistributionPackageFindings` |
| AC-3 | Unsupported distro, absent report, invalid binding, filtered report and a completed unfiltered zero-finding result are distinguishable in JSON and rendered reports. Two platforms under one tag retain distinct results. | `TestPlatformCoverage` |
| AC-4 | Offline replay uses normalized saved evidence after the original report disappears. Trivy environment values and image history stay out of persisted evidence and diagnostics. Platform findings leave existing dependency totals and gates intact. | `TestImageFindingsReplay` |
| AC-5 | Image audit produces equal OS results from the same digest-bound inventory in Node.js JavaScript and TypeScript, Python, PHP, Symfony and container-only fixtures. A mixed repository with one database image used by multiple projects preserves associations and deduplicates its OS assessment by digest and platform. | `TestImageFindingsAcrossStacks` |

## 7. Test strategy

Use frozen Trivy image exports from one documented scanner release and database snapshot.
Include Debian and Alpine vulnerable and backported package revisions, plus an unsupported
distribution. Use fixtures with the same tag and two different digest and platform pairs.
Exercise report hash, platform and index binding checks, and include an input with extraneous
image config. No test needs network access or invokes Trivy.

## 8. TDD and execution sequence

Start with `TestImageInventoryAssociation`. Add an `ImageSubject` keyed by concrete digest and
platform, bind a verified report to the 07A declaration, then add the Trivy projection and distro
controls. Finish with optional data ingestion, replay and rendering tests.

## 9. Definition of done

Named acceptance checks and [08A verification](08a-run-record-and-totals.md#9-definition-of-done)
pass. The review shows one fully assessed image and a second image with a precise coverage gap.

Rerun the [six published Dependency Audit examples](../../../docs/samples/dependency-audit/README.md)
after the entire audit stack is implemented. Use their documented inputs and tool versions, compare
normalized records with the existing reports and record any source changes or coverage gaps.
Publish the verified HTML, findings JSON and referenced remediation companion changes through the
final PR. Keep raw evidence and private caches out of the published samples.

## 10. Open questions

The distro controls use [Trivy 0.77.0](https://github.com/aquasecurity/trivy/releases/tag/v0.77.0)
with vulnerability database update time `2026-12-05T19:07:50.970129189Z`. Public Docker Official
Image captures use the `linux/amd64` children of Debian `12.5-slim` and `12.7-slim` and Alpine
`3.19.1` and `3.19.6`. Full scanner exports and exact index and manifest bytes are local evidence.
The Debian export stores package `Epoch`, `Version` and `Release` separately. Its advisory
`InstalledVersion` uses the full distribution revision. The binding establishes the manifest
type with matching manifest bytes or a verified index child descriptor.

## 11. Run log protocol

Use the `07B` section of the shared [run log](08a-run-record-and-totals.md#11-run-log-protocol).

## 12. Agent implementation prompt

> After the 07B contract is agreed and implementation is authorized, extend the 07A declaration
> inventory in `audit-improvments`. Start with digest and platform association, prove distribution
> version semantics, then verify the report and replay. Review the 07B diff against its agreed base.

## 13. Implementation and review change log

- 2026-12-05. Independent spec review fixed the initial Trivy import contract and required
  separate Debian, Alpine and language-independent coverage controls.
- 2026-12-05. Implemented and independently verified in [draft PR #73](https://github.com/zazzcode/zazzles/pull/73).
  The named acceptance tests cover exact subject and platform checks, OS revisions, explicit
  coverage gaps, cross-stack associations and deterministic offline replay. The four complete
  Trivy controls reproduced the captured finding counts and named backport changes. Audit tests,
  vet, Go 1.27.2 pure-Go build, Markdown lint and the code-only GitHub CI run passed.
