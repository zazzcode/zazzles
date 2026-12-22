# 465 · A packet site needs an operation

PR [465](https://github.com/zazzcode/zazzles/pull/465) · C (`agent/internal/codescan`) · 2026-12-22. The project owner
is the deliverable owner. One tracked contract, one draft from `agent-packet-site-operation` to `stage`, human merge
only. It sends no request to the decision model and changes no scan.

In this file `C/` stands for `agent/internal/codescan/`.

## 0. Capability

### Why we need this

`operationSite` keyed a packet site by the file and byte range of a sink and accepted any sink with a file. A setting
without a range is saved with `start_byte` and `end_byte` both 0, so every such setting in one file got the same key.
In the PHP capture without ranges, the settings at lines 6 and 10 of `config/packages/framework.yaml` became one v2
site and each other's v1 `same_operation`. The site's location came from the record with the lower work ID, so it
moved whenever the digest of the findings file changed.

### What changes

A site is the records at one operation, and the operation of a record is the one of the scanner's `OperationOf`: the
file and byte range of a sink with a source span, lines, a file digest and a label kind. The Agent already has this
rule as `sharedSourceBacked`, which builds the shared operation places; `operationSite` now uses it. A record whose
sink is no operation has `site: null` in v2 and an empty `same_operation` in v1.

No site was chosen over one site per line: `OperationOf` gives no operation, places, cards and homes use the same rule,
and a line is no operation identity.

### Review model

One independent pull request against `stage`. No paid request, no scan.

## 1. Required reading

This file through section 13. [05 · Agent packet](05-agent-packet.md) section 4 (the site rule), the bundle
[rule 8](README.md#rules-for-every-implementation) and [implementation gates](README.md#implementation-gates),
[scan design: saved records are contracts](../../standards/scan-design.md#saved-records-are-contracts) and
[testing evidence](../../standards/testing.md).

## 2. Invariants and cross-branch contract

- **One index.** v1 `same_operation` and v2 `sites` still come from one index, so v1's peers stay the site without the
  item.
- **No real operation moves.** Every sink with a byte range, lines, a file digest and a label kind keeps its site and
  its peers. Only records whose sink is no operation lose them.
- **Pins change only where the rule says.** `TestPacketNoLoss` changes the two v1 packets of
  `setting-scope/capture-php-rangeless` (all entries and all work), each without the two compact peers, and nothing
  else. This is the one allowed exception to [rule 8](README.md#rules-for-every-implementation).
- `scan-inspect`, `scan-index`, the schema IDs and the scanner are unchanged.

## 3. Scope

**Approved shape** · One pull request. M means modify and N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `C/packet_locations.go` | `operationSite` uses `sharedSourceBacked` |
| N | `C/packet_sites_test.go` | Rows 465.1 to 465.3 |
| M | `C/packet_test.go` | `siteUse` gives its sink a file digest, so the 64/65 cap stays on a real operation (465.5) |
| M | `agent/cli/testdata/no-loss/pins.json` | Regenerated with `-update-no-loss` (465.4) |
| M | `docs/agent/code-scan-evidence.md`, `agent/assets/remediate/references/sources.md`, `agent/install/source_navigation_test.go` | Both guides say that a sink without a byte range or file digest is no operation; the installed sentence is pinned |
| M | `docs/agent/schema/zazzles.agent.scan-packet.v2.schema.json` | `site` is also null when the sink is no operation |
| M | [05](05-agent-packet.md), `README.md` of this bundle | The site rule names `OperationOf`; delivery row |

**Not in scope** · Groups. The scanner's `groupSinks` and the Agent's `eligibleFold` still key a sink by file and
bytes and accept any sink with a file, so two rangeless settings of one kind and status in one file can fold into one
presented row. That is the same on `stage` and is its own pull request later, with groups using `OperationOf` too. No
scanner file, no schema ID and no request change.

## 4. Decisions

- **Operation.** `operationSite(u)` returns the sink's file and byte range only when `sharedSourceBacked(u.Sink)`;
  otherwise it returns none and the record joins no site.
- **Null, not per line.** A record without an operation has no site. *Why:* a site is the records at one exact
  operation; a line is no operation identity, and two settings on one line would still collide.
- **Guides.** The public and the installed guide say it in one sentence; the reading rule's list of omitted rows names
  the `sink.span` file and byte range. The v2 schema says when `site` is null.
- **Not chosen.** A key of file and line. A change to groups (see section 3).

## 5. Agent implementation rules

Work from the verified repository root on `agent-packet-site-operation`. Apply `spec-driven` and the
[series gates](README.md#implementation-gates). Failing tests first. No paid request and no scan. Regenerate pins only
with `-update-no-loss` and read the decoded diff. Stop for any other changed pin or contract drift. Use explicit model
labels and report the agent table.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| 465.1 | **No bytes, no site.** In the PHP capture without ranges, the two settings without bytes in one file have no v1 peer and no v2 site. | `TestPacketSitesNeedAnOperation/without_bytes` |
| 465.2 | **Not vacuous.** Given one byte span, the same two settings share a two-member site in v2 and name each other in v1. | `TestPacketSitesNeedAnOperation/one_byte_span` |
| 465.3 | **No digest, no site.** With that span and the sink's `sha256` empty (the key kept), they share none again. The test fails when `operationSite` checks only file and bytes. | `TestPacketSitesNeedAnOperation/one_byte_span_without_a_digest` |
| 465.4 | Only the two v1 packets of `setting-scope/capture-php-rangeless` change in `pins.json`, by the two peers. | `TestPacketNoLoss`; the decoded diff in the pull request |
| 465.5 | The `same_operation` cap of 64 with 65 peers is still tested on sinks that are operations. | `TestScanPacketLimits`, subtest `same operation` |
| 465.D | Both guides and the v2 schema say that a sink without a byte range or file digest is no operation; the installed sentence is pinned. | `TestInstallSourceNavigation`, docs diff |
| 465.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic**: the PHP setting capture without ranges, changed in memory by `changeReport`. No sample name
enters a fixture. Focused run: `go test ./agent/... ./scan/cli/ -count=1`.

## 8. TDD entry point and prescriptive execution sequence

1. Write `TestPacketSitesNeedAnOperation`: it fails with 2 peers and 2 sites.
2. Change `operationSite`; give `siteUse` a digest; regenerate and read the pins: green.
3. Guides, schema and the pinned sentence. Then the gates.

## 9. Definition of done

- [ ] Every section 6 row has passing evidence. Only the two named pins moved.
- [ ] Public and installed guidance ships with this change.
- [ ] A fresh verifier reports no unresolved defect. Human acceptance stays with the owner.

## 10. Open questions

None. Groups are a later pull request (section 3).

## 11. Run log protocol

Read the ignored [series log convention](README.md#implementation-gates) and the latest commits before resuming. Append
under 465 after each commit: commands, results, deviations and the verifier report.

## 12. Agent implementation prompt

```text
Implement only 465 in the assigned sibling checkout on agent-packet-site-operation. Read AGENTS.md,
.zazz/specifications/report-shared-code-middleware/465-packet-site-operation.md and the prerequisites of section 1.
Confirm path, branch, parent and scope before editing. Start with section 8. Send no paid request and run no scan.
Verify every criterion on the tip. Return scoped work, test evidence and draft PR text.
No push, PR creation, merge or following step without instruction.
```

## 13. Implementation and review change log

2026-12-22 · Implementation · `operationSite` uses `sharedSourceBacked`; `TestPacketSitesNeedAnOperation` and the
regenerated pins of the rangeless capture.

2026-12-22 · Review pass 1 · This contract is new (the change had none). 465.3 tests the digest half of the rule; the
installed guide and the v2 schema say what the public guide says; 05's site rule names `OperationOf`; groups are named
out of scope.
