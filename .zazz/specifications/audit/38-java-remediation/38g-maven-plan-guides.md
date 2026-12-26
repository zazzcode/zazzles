# Audit 38g — The guides for a Maven plan

[Plan](README.md) · **Branch:** `audit-38g-maven-plan-guides`, on `audit-38e-maven-plan`.
**Size:** about 14 counted files. **Evaluator change:** none. No code changes.

## 0. Capability

The guides of Audit say how a plan for a Maven project is made, how to read its rows, what is saved, and what
Audit did not check. A reader who knows the guides for Node finds Maven in the same places.

**Why we need this.** [38e](38e-maven-plan.md) makes plans that the guides do not describe. The guides were part
of 38e and made it too large to review in one pass: 13 pages beside the search. They are one review concern of
their own, words about behavior that exists.

## 1. Required reading

- [Plan](README.md): D-11 to D-39, and [how to build from here](README.md#how-to-build-from-here).
- [38d](38d-manifest-change-rows.md), section 4, the texts of a row. [38e](38e-maven-plan.md), section 4.
- The documentation standards that [`index.yaml`](../../../standards/index.yaml) matches for `docs/audit/`.
- The Maven sections that phase 1 wrote, on the branch of 37d:
  [Maven rules](../../../../docs/audit/reference/rules/ecosystems.md).

## 2. Invariants

- A guide says what the product does. It promises nothing that no test shows.
- Every sentence about what Maven does is one of [the cases](README.md#the-cases-real-maven-decides).
- No sentence for npm, pnpm, Yarn, Python or PHP changes its meaning.
- The words of a row in a guide are the words that 38d prints.

## 3. Scope

| Guide, under `docs/audit/` | What it gets |
|---|---|
| `README.md`, `how-it-works.md` | Maven among the ecosystems with a plan, and in one paragraph how the plan is made: by trying, in two parts. What leaves the machine for a plan: D-35, for Maven Central and for OSV |
| `guides/recommendations.md` | How to read a Maven row: the change, its companions, what else moves, the order. What a forced route is, and why it is not counted. The two parts: the first in its order, stop after any step; the second as a whole, on the project as it is; what "in the second part" says on a row; what to do on a project that has the first part already. What the claim at the head of a plan says and does not say |
| `guides/results.md` | The Maven plan in `digest.md`, `report.html` and `summary.md` |
| `guides/saved-audits.md` | What a saved run holds of a search, and that it holds no `pom.xml` |
| `reference/rules/planning.md` | Steps, companions, the order of routes, the two parts and why the second does not stand on the first, the bounds |
| `reference/rules/candidates.md` | Which releases are tried; the release age for Maven; one way to ask OSV |
| `reference/rules/ecosystems.md` | The section "Maven fix targets" ends with a pointer to the plan; a new section "Maven plans": fit, with its three kinds of misfit, the claim, and its limits with their cases |
| `reference/rules/reasons.md` | The reasons of 38e |
| `reference/candidate-data.md`, `reference/records.md` | `manifest_changes`, `also_moves`, `misfits`, `crosses_major_line`, `in_second_part`, `chain`, `claim`, `counts`, `inside_line`, `across_line`, `trials` |
| `advisory-sources.md` | What goes to Maven Central and to OSV for a plan, and what never does |
| `query.md` | The Maven answers of `deps`, `dep`, `residual` and `release` |
| `docs/contributing.md` | How the fixtures of the plan were made |

**Out of scope:** the Agent's guides and texts, a published sample under `docs/samples/`, and any code.

## 4. Decisions

- **One slice, after the behavior.** Why not with 38e: the review of a search and the review of thirteen pages
  are two readings. Why not before: a guide for behavior that is not there would be a promise.
- **The section "Maven plans" states the rule for fit in the product's words,** with one example of each kind
  from the cases, and says in one paragraph what the rule does not know: it reads what POMs state.
- **The switch of D-15 is described only if the owner keeps it.** With the default alone, a guide says that a
  release that clears and does not fit is shown apart, and names no flag.

## 5. Acceptance criteria

1. Each guide of section 3 has what its row names. The documentation tests pass: `go test ./tools/docguard`
   and `go run ./tools/mdlint`.
2. Every reason, field and limit that 38d and 38e add is in `reference/rules/reasons.md`,
   `reference/candidate-data.md` or `reference/records.md`. `TestEveryMavenReasonIsDocumented` in `audit/cli`
   lists the reasons from the code and looks each up in the guide.
3. The row texts in `guides/recommendations.md` are those of the golden `digest.md` of the probe plan, copied.
4. No file outside `docs/` and the one test is in the diff.

## 6. Test strategy

- Criterion 2 keeps the guides and the code together: a reason that is added later fails it.
- The prose is reviewed by reading, against the cases.

## 7. Execution sequence

**First failing test:** `TestEveryMavenReasonIsDocumented`.

1. The reference pages. 2. The rules. 3. The guides. 4. The two overviews.

## 8. Halt conditions

- A guide would have to say something that no criterion of 38a to 38e shows.
- A sentence about another ecosystem would have to change.

## 9. Definition of done

- [ ] Criteria 1 to 4 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 2, 2026-12-26.** New page. Finding 21: 38e was estimated at 44 files with 13 guides, against a
warning at 50. The guides are their own slice from the start.

**Built and measured, 2026-12-26.** The guides also cover the rule that a step may not make a misfit larger (D-38).

**Review pass 3, 2026-12-26.** The guides describe a plan in two parts and the claim at its head. Finding 12:
the sentence about what Maven Central gets from a plan has its source now, D-35 of the plan.
