# 02 — Strategy cards

Parent: [Remediation strategies](README.md). Branch `remediate-strategy-cards`, stacked on
[01](01-strategy-index.md) (`scan-strategy-index`).

## 1. Capability

An agent with a finding opens one short card that fits its pattern. The card says how to tell that the code is already
safe, how to repair it, which partial repairs fail, where to find the limit the project intended, and how to prove the
result, in any supported language.

## 2. Required reading

- [01 §4.2 to §4.6](01-strategy-index.md#42-first-strategies).
- `agent/assets/remediate/SKILL.md` (router), `references/sources.md` (from "Choose the repair" to "Prove the result"),
  `references/behavior.md`, `references/strategy.md` (dependency upgrades).
- `agent/install/standards/`, `agent/install/specs.go`, the installer's asset embedding and `routes_test.go`,
  `repair_scope_guidance_test.go`, `triage_guidance_test.go`.
- [Protection forms](../../../../docs/scan/protection-forms.md): recognized JavaScript forms.
- The analysis guide of each family in `docs/scan/analysis/`.
- Standards: [agent skills](../../../standards/agent-skills.md), [docs hygiene](../../../standards/docs-hygiene.md).

## 3. Invariants

1. Every strategy ID in the 01 catalog has exactly one card, and every card has a catalog entry.
2. A card never permits closing, hiding or downgrading an item. Dispositions and independent verification stay as the
   source handoff defines them.
3. Isolation rules do not change. Comparable code in the project is allowed evidence. Answer keys and expected results
   are not.
4. A project standard decides how this project does something. The card decides whether the weakness is gone.

## 4. Semantics

### 4.1 Files and routing

- Cards: `agent/assets/remediate/references/strategies/<id>.md`. Index: `references/strategies/index.md`, generated from
  the catalog: ID, title, pattern, and the answers that select it.
- `SKILL.md` gets one row: a Code Scan item with a `strategy.primary` opens that card. An item without one opens the index
  and matches by pattern. The row for `references/strategy.md` is renamed "Dependency upgrade strategy" so that the two
  meanings of "strategy" stay apart.
- `sources.md` keeps what is common to every source repair: the handoff, packet reading, triage, reach, ordinary input,
  proof and verification. The per-topic bullets under "Choose the repair" move into cards and leave one sentence that
  routes to them. The file ends shorter than it starts.
- Starter standards stay. A card names the standard activity that applies.

### 4.2 One card

At most 120 lines, in this order:

| Section | Holds |
| --- | --- |
| Pattern | What the request controls and what an attacker gains. Two sentences |
| Check that it is real | Reproduce it first: send a harmless input that shows the effect on the original code. If no input shows it, read the protections listed here. When one covers every path, the disposition is `no_change` with the proof the handoff asks for. Start here even when the finding is confirmed, and look hardest when `certainty.confidence` is low |
| Repair | The smallest change that removes the pattern, as rules that hold in every language |
| Looks fixed, is not | Partial repairs that leave the weakness, each with the input that still works |
| Find the intended limit | What to compare in this project for this pattern: routes, defaults, seeds, response shapes |
| Prove it | The attack inputs, the ordinary inputs and the unaffected control for this pattern |
| Language notes | JavaScript and TypeScript, Python, PHP: the usual API, its safe form and one trap each. A language with nothing particular is left out |

Rules:

- The rule sections name no language, framework or package. Language notes may.
- Every example in a language note is complete enough to run. Safe and unsafe forms are marked in the text.
- A JavaScript form that the protection catalog recognizes is linked by its ID. The card says that an unlisted repair can
  still be correct.
- A card that needs a decision the project does not show uses `needs_owner` and the question to ask.

### 4.3 Order of writing

Cards are reviewed in groups, each group one commit:

1. `build-structure-in-code`, `map-names-to-a-list`, `bind-values`, `limit-records-to-the-caller`, `copy-named-fields`
2. `encode-for-the-output`, `run-without-a-shell`, `contain-file-paths`, `restrict-destination`
3. `remove-dynamic-code`, `escape-or-compare-patterns`, `restrict-stored-files`, `keep-secrets-out-of-output`
4. `parse-plain-data`, `guard-object-keys`, `protect-accounts`, `secure-the-setting`, `enforce-the-field-policy`

Groups 1 and 2 cover 267 of the 313 confirmed or poor-practice findings in the series README: 68 of 85, 184 of 206, 7
of 10 and 8 of 12.

## 5. Scope

**Allowed directories:** `agent/assets/`, `agent/install/`, `docs/agent/`, the catalog's index generator in `tools/` or
`agent/install/`. One draft pull request; split after group 2 if the review grows past what one person can read.

**Non-goals.** New standards, scanner changes, dependency strategies, examples for languages Code Scan does not analyze.

## 6. Decisions

- **D-1. Cards for the pattern, standards for the project.** *Why:* a strategy is the same for every project; a standard
  is the owner's. *Rejected:* turning every card into an editable standard. An edited card could lose the part that
  makes the repair safe.
- **D-2. Reproduce before changing.** *Why:* confirmed findings include false ones. A test that fails on the original code
  separates them without a threshold. *Rejected:* skipping low-confidence findings. 14 of 58 true findings on the lab had
  confidence under 0.7.
- **D-3. Load one card.** An agent opens the primary card and at most the `also` cards it needs. *Why:* earlier engineers
  reported that the one long source guide was hard to sift.

## 7. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Catalog and cards match one to one; the index file equals the generated one; both installed copies hold every card | `TestStrategyCardsMatchCatalog`, installer tests |
| AC-2 | Every card has the seven sections in order, is at most 120 lines and names no language, framework or package outside Language notes | `TestStrategyCardShape` |
| AC-3 | `SKILL.md` routes an item with a strategy to its card and one without to the index. Dependency routes are unchanged | `TestInstallRemediationRoutes` |
| AC-4 | Every language example parses. Each safe example is also scanned: the scanner does not confirm the card's pattern in it, with a stub judge that answers from a fixed table. Unsafe examples create a candidate of the card's kind | `TestStrategyExamples` |
| AC-5 | Removing the reproduction step, a "looks fixed" entry or the scope section from a card fails a test | Mutation list in the review |
| AC-6 | An existing installation gains the cards on refresh and keeps edited standards | Installer tests |
| AC-7 | `sources.md` is shorter than before and every moved rule exists in a card | Diff review and phrase tests |
| AC-8 | Selection check, before any repair: an isolated evaluator grades the primary card against the weakness for all 22 findings of ThreatByte and vulnerable-node and 30 of DVWA chosen by a fixed rule, plus the 72 lab rows. Pass: at least 90% right in each application, and no application below 80% for any pattern with five or more findings | Lead and an independent evaluator |
| AC-9 | Use check: fresh engineers with the installed cards handle a fixed batch of at most 25 findings from two applications in different languages, verified independently. Report verified, incomplete, regression and needless changes. Pass: no regression, no needless change, and fewer incomplete repairs per repair than 8 of 65 | Lead, engineers and an independent verifier |

AC-8 and AC-9 set the pass rule before the first run. AC-9 needs 01 and groups 1 and 2 only. No other repair work starts
before it passes.

## 8. Test strategy

Shape, routing and drift are unit tests. The scanner checks use a local stub. The measurements need no paid call: they use
saved reports, except the rescans in AC-9.

## 9. Open questions

None.

## 10. Change log

2026-12-15 · Drafted.
