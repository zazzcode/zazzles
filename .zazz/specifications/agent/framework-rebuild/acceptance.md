# Acceptance and regression coverage

Each case needs a positive control, a failing control and an assertion about prohibited
side effects. Preserve the fixture ID, command, expected decision, actual outcome,
receipt and reviewed revision. All cases below are requirements awaiting verification.

## Documentation gate for every milestone

Changes to architecture, commands, algorithms, authority or evidence must update the
[contributor guide](../../../../docs/agent/workflow-preview.md), the affected design
contract and the installed agent instructions in the same milestone. Verify command examples
against the shipped interface, run installation and rollback checks, and distinguish implemented
automation from external handoffs. Include both dependency and Code Scan scenarios when
a shared boundary changes. Review documentation with the implementation before cutover.

## Field regressions

Use all 19 [field cases with expected observations](../framework-improvements/06-regression-plan.md).
Use synthetic equivalents so that offline runs require no application access.

| Cases | Owning units |
|---|---|
| Required refactor, existing proof, empty green suite, semantic mismatch, human decision | 01, 05 |
| Review repair, review stop, stalled run | 01, 02 |
| Wrong target, watcher choice, scope drift | 04, 06, 10 |
| Incomplete scope, partial enrichment, unsupported origin, artifact identity | 03, 11 |
| Size limit | 10 |
| Packaging drift, interrupted publication | 07 |
| Concurrent work | 02, 06 |

Preserve the distinction between NodeGoat's delivered result and the 134-copy trial.
The latter is a recovery fixture, never a delivered count. Cover Next.js scope reporting,
DVWA ecosystem boundaries, Node demo behavior and GraphQL direct-source limitations
using the [field notes](../framework-improvements/01-lessons.md).

## Existing draft requirements

The following acceptance rows are preserved from the
[stack snapshot](https://github.com/zazzcode/zazzles/tree/415aeeb9634ec26734be1f43763b5dae6cef8dfd/.zazz/specifications/agent/remediation-improvements).
Ownership transfers the test obligation. It does not certify implementation.

| ID | Original acceptance condition | Units |
|---|---|---|
| A2.1 | A synthetic Composer saved run reports nonzero records when the graph is unavailable and complete copy counts when the locked placements are proven. Check Markdown digest, query summary and mixed Node/Composer totals. | 10, 11 |
| A2.2 | Table-driven Composer matcher vectors agree with a checked-in oracle answer key. A before/after comparison closes a compound OR range and keeps an unsupported negative inconclusive through the gate. | 11 |
| A2.3 | Clean, abandoned-only, affected-and-abandoned and malformed saved detector pairs exercise findings, residuals, coverage and gate status. | 10, 11 |
| A2.4 | Two refresh fixtures prove a redundant override disappears only with a safe replay. Preserve a necessary override and report why. | 04 |
| A2.5 | A large bounded objective names the native cap and preserves batch behavior. A pinned wrapper executes via an absolute runtime under the restricted PATH. Release/dev, modified and missing VCS build details round-trip without invalidating legacy replay. | 03, 10 |
| A3.1 | Generate twice from the same fixture and compare bytes. Feed the output to the existing proposal command and observe the expected eligible or held disposition. Cases for unobserved digest, unknown row, wrong parent and mismatched architecture produce no request. | 04 |
| A3.2 | A retained success and a missing-trial hold traverse the real command boundary. A Composer plugin-sensitive resolution divergence yields the named hold and compact evidence. | 04, 11 |
| A3.3 | Existing input schemas, retry and reviewed apply tests retain their results. | 04, 06 |
| A4.1 | Install the skill with fixture assets and confirm intake routes a Composer project to the guide. A mixed target can choose both the relevant Node and Composer routes. | 08 |
| A4.2 | An offline synthetic baseline inventory exercises production/dev, platform and framework-line validation. A fixture pair shows plugin-off drift stays held while a bounded, authorized plugin-aware witness holds the target line. | 03, 11 |
| A4.3 | A locked npm fixture rewrites only a manifest newline and follows the protected-byte policy. Another fixture changes a constraint and requires review. | 04 |
| A4.4 | A single committed check with an unavailable image tag and host architecture mismatch produces distinct baseline, environment and verdict evidence. | 03 |
| A5.1 | Synthetic three-commit resolver sequence has a transient advisory in the middle. Intermediate publication is denied, a grouped complete head can pass, and an inconclusive final head remains held. | 06, 07 |
| A5.2 | Drive the installed residual phase rehearsal from fresh shells. The first unsupported attempt leaves a named stop and the corrected plan reaches the local verification checkpoint. | 08 |
| A5.3 | Table-driven plan lint covers valid multiple-parent set dispositions, missing member evidence, invalid PR body sections and unresolved body placeholders at the wrong stage. | 07 |
| A5.4 | A scripted publication fixture proves review precedes push, combined authority is separately verified, a changed SHA restarts review, and closeout verifies the actual remote head. Cover no-grant and body-only update paths. | 07 |
| A5.5 | Documented evaluation cases cover retired probes, engines-only versus runtime migration, retired hosted harness and common-base route comparison. | 04, 05 |
| A6.1 | Interrupted committed Verify resumes from the original SHA, with no extra application commit. A wrong SHA or digest refuses reuse. An interrupted dry run repeats only the unverified action. | 02, 06 |
| A6.2 | Vary framework, Audit, feed, objective and environment pins in one successor matrix. Check predecessor immutability, exact carried artifacts and regenerated evidence. | 02 |
| A6.3 | An interrupted fixture leaves workers and a stale service. Cleanup stops only owned resources and works twice. A changed owner or reused PID is preserved and reported. | 06 |
| A6.4 | Inject each failure boundary in a synthetic baseline harness. Catch masked exit zero and zero tests. Reproduce one deterministic deciding form, record the original flake rate, and report a changed image digest as different evidence. | 05 |
| A7.1 | Synthetic workflow definitions and mocked GitHub responses exercise all four primary classes and unknown. Cover fork zero registrations without disabled proof, wrong-head runs, base/path mismatch and denied API reads. | 07 |
| A7.2 | A closeout fixture records feed drift at base and records local tool version differences without turning either into hosted clearance. | 07, 10 |
| A7.3 | An empty target installs via `--detected` without a TTY, verifies and uninstalls through existing commands. Repeated installation, dry-run, existing detection, manifest reuse and collision handling remain consistent. | 09 |

## Release decision

Require all applicable cases, the [eight Lead tests](../framework-improvements/02-lead-orchestration.md#acceptance-criteria-and-test-strategy)
and unit-specific checks at the exact candidate. Record any excluded capability as
unavailable with rationale and a negative test. Optional #118 acceleration has its own
[benchmark gate](pull-requests.md). Offline tests cannot satisfy a live benchmark.
Reject a release with a false clear, bypassed grant, missing unit, duplicate effect,
unowned deletion or failed rollback.
