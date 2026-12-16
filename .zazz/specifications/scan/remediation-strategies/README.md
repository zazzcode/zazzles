# Remediation strategies selected by the model's answer

Series index. It connects three things: the typed answer the decision model gives about a
finding, the strategy an agent needs to repair that kind of weakness, and the project's own rules.

**Owner direction, 2026-12-15.** Solve findings in a general way that applies across languages and takes advantage of
the decision model. Organize remediation strategies so that a finding matches one by its pattern. Improve strategy
selection before remediating more applications. First show how sure the model was. Stop agents from circling on one item,
with at most three attempts and a log for the owner. Everything must reach new applications through the installer. Test the
whole design before any wider remediation.

## Where things stand

Checked on `stage` at `632dd960`.

| Part | What exists | What is missing |
| --- | --- | --- |
| Dependency work | `SKILL.md` routes by situation to focused cards: upgrade, substitution, runtimes, ecosystems, migration | None for this series |
| Code Scan repairs | One installed card for each strategy in `references/strategies/`, with notes for the JavaScript, Python and PHP data layers ([PR #235](https://github.com/zazzcode/zazzles/pull/235)). `references/sources.md` leads from a finding to its card | The [design test](02-strategy-cards.md#5-the-design-test) has no recorded result |
| Standards | Five topic starters, a README and the team preferences that every repair reads first ([PR #233](https://github.com/zazzcode/zazzles/pull/233)) | The topic starters are still indexed by prose activities |
| Model answers | The saved answers choose the strategy of a finding, and the packet and the HTML report say what each answer claims ([PR #225](https://github.com/zazzcode/zazzles/pull/225)) | None for this series |
| Model confidence | Shown in the packet and on the finding in the HTML report ([PR #225](https://github.com/zazzcode/zazzles/pull/225)) | None for this series |
| Attempts | `remediate review` counts failed attempts, stops an item after three and writes one report for the owner ([PR #248](https://github.com/zazzcode/zazzles/pull/248)) | Use in a real repair run, which the design test covers |
| Shared code | The report lists the places that several entries reach ([PR #225](https://github.com/zazzcode/zazzles/pull/225)), and the packet carries them with a guide ([PR #242](https://github.com/zazzcode/zazzles/pull/242)) | Middleware definitions, [06c](06-shared-code.md#7-semantics-middleware-definitions-06c) |
| Installer | Copies the guides and the cards and builds the tools in each application | None for this series |
| Record access | An `authorization_candidate` needs a store, framework or association the scanner knows | Most operations that read or change a chosen record have no such record |

## Evidence

Four applications were scanned with one build (`38642830`, judge `gpt-6-luna`) on 2026-12-15. The reports, their digests and
the verified repair results are in the private run record. The counts below come from there. They are small, and all four
applications were used to develop the scanner.

| Application | Language | Confirmed or poor practice | `authorization_candidate` records |
| --- | --- | --- | --- |
| Next.js lab | JavaScript | 85 | not counted |
| DVWA | PHP | 206 | 1 |
| ThreatByte | Python | 10 | 0 |
| vulnerable-node | JavaScript | 12 | 0 |

- **The answers are already shared across languages.** `destination_control=full_url` and `containment_control=none`
  appear in the PHP, Python and JavaScript results. So does `encoding_adequacy=not_present`.
- **Advice chosen by the answer is better advice.** An isolated evaluator judged the recommendation correct for 29 of 72
  vulnerable routes of the lab before, and for 69 of 72 after MongoDB advice followed `request_control`. One
  application and one language.
- **Removing the injection is not enough.** Independent verification left 9 of 65 NoSQL repairs incomplete. An ordinary
  value still reached another caller's record.
- **Confirmed does not mean certain.** 14 safe controls of the lab are confirmed or poor practice. Engineers left 10
  unchanged after checking them and changed 4 harmlessly. On 13 false MongoDB findings of the lab the model's median
  confidence was 0.45, and nothing in the packet told the engineer.
- **Language-specific fact extractors were expensive.** Four slices of new JavaScript analysis used three review rounds
  each and were not accepted. Reviewers kept finding code shapes that made a stated fact false.

## Specifications

| Order | Specification | Delivers | Depends on |
| --- | --- | --- | --- |
| 1 | [00 Model confidence](00-model-confidence.md) | Each answer with its confidence in the packet and on the finding in the HTML report | None |
| 2 | [01 Strategy index](01-strategy-index.md) | A catalog that maps saved answers to strategy IDs, the IDs on each finding and in the packet, and an offline selection check | 00 for the branch |
| 3 | [02 Strategy cards](02-strategy-cards.md) | One installed card per strategy, the router and the installer support | 01, with its selection check passed |
| 4 | [04 Attempt limit and review log](04-attempt-limit-and-review-log.md) | At most three failed attempts for an item over all runs, and a report for the owner | 02 |
| 4a | [05 Answer meanings](05-answer-meanings.md) | What each model question asks and what each answer claims, in the packet and the HTML report, from one catalog beside the scanner's questions | 01 for the branch |
| 4b | [06 Shared code](06-shared-code.md) | Which places in the code several entries reach, saved by the scanner (06a), carried in the packet with a guide for deciding (06b), and middleware definitions (06c). Reviewed twice, accepted by the lead 2026-12-15 | 01 for 06a; 02 for 06b |
| 5 | [The design test](02-strategy-cards.md#5-the-design-test) | Proof that 00, 01, 02 and 04 work together, with the pass rule fixed now | 00, 01, 02, 04, 05, 06a and 06b installed |
| Beside | [03 Record reach question](03-record-reach-question.md) | One model question about which records an ordinary request can reach. **Its experiment failed on 2026-12-15; it does not ship** | None |

No other repair work on applications starts before the design test passes. 03 is not part of that test and does not ship. The
card for record access is reached through `authorization_candidate` findings and the reach question in the installed
guidance.

## Reaching a new application

A new application gets all of this from one `install` command and needs no Zazzles checkout afterward.

| Part | How it gets there | Criteria |
| --- | --- | --- |
| Confidence and strategy in the packet | Inside the installed `remediate` tool | [00 AC-7](00-model-confidence.md#7-acceptance-criteria), [02 AC-8](02-strategy-cards.md#8-acceptance-criteria) |
| Cards, index and guidance | Both installed copies of the guides | [02 AC-7 to AC-11](02-strategy-cards.md#8-acceptance-criteria) |
| Review command and its schema | Inside the installed `remediate` tool | [04 AC-9](04-attempt-limit-and-review-log.md#7-acceptance-criteria) |
| Review log | Created by the lead with `review init`. The installer never touches it | [04 AC-10](04-attempt-limit-and-review-log.md#7-acceptance-criteria) |
| Strategy in the saved report | The scanner that the operator runs. It is not installed in the application | [01 AC-6](01-strategy-index.md#7-acceptance-criteria) |

The criteria cover a fresh install into an empty JavaScript, Python and PHP application, the list of installed files,
refresh of an older installation with edited standards, verify, rollback and remove.

## Rules for every specification here

1. **Key on the answer.** A selector names a finding kind, a question and its closed answers, and where those cannot tell
   two repairs apart, one of the three closed codes of 01. It never names a language, framework, driver, package, file,
   route or field.
2. **The model answers, Go routes.** Go maps a saved answer to a strategy. It adds no verdict and changes no status.
3. **One pattern, several languages.** A card states the rule once. Language notes hold examples and library
   differences only.
4. **The project's rules win.** A card says how a pattern is repaired. A project standard says how this project does
   it. Where they differ, the agent follows the standard unless it leaves the weakness open, and records the conflict.
5. **No sample names** in runtime logic, cards, prompts or fixtures. Measurements may name samples.
6. **Unmeasured stays unmeasured.** Each result names its application, language, model and denominator.
7. **Confidence informs, it never decides.** It hides, skips, closes and downgrades nothing, and this series adds no
   threshold. The existing protected floor of the document and SQL text operation policies is unchanged.

## Effect on earlier work

| Work | Decision (lead default, 2026-12-15, open to the owner's revision) |
| --- | --- |
| Operand observations in the MongoDB request, six known false statements | Done, merged in [PR #226](https://github.com/zazzcode/zazzles/pull/226). False text in a request is not left in place |
| `scan-document-filter-scope` and document scopes 2 and 3 | Stop. 03 asked the model the same question for every language and failed its experiment. This stays stopped: its own reviews failed three times. A new attempt at either needs a new proposal |
| `scan-operand-positions` and its presentation slice | Park. One tested fix is known. It helps comparison of repaired operations, not strategy selection |
| `scan-protection-forms` | Absorb. 02 cards name the recognized forms from the accepted catalog. A per-finding list is not needed to choose a strategy |
| Repairs of sample applications | Paused until the design test passes |

## Change log

- 2026-12-15 · Series drafted at the owner's request after the second Next.js pilot run and three cross-language scans.
- 2026-12-15 · Independent review, with corrections recorded in each file. At the owner's request: confidence became its own
  first slice (00), the attempt limit (04) was listed, the order was fixed, installation into new applications became
  explicit, and the use check became the paired design test.
- 2026-12-15 · Second independent check of the rewritten series. Rule 7 now names the existing probability floor of two
  policies, which it had denied.
- 2026-12-15 · The 03 experiment failed and 03 does not ship. The build order and the design test do not depend on it. The
  table above said to revisit document scopes 2 and 3 if 03 failed. Changed to stay stopped (lead default, open to the
  owner's revision), because three reviews of that approach failed on their own grounds.
- 2026-12-15 · Added 05, at the owner's decision to say what each question and answer means before the design test.
- 2026-12-15 · Added 06, at the owner's request to state shared code in the scanner and decide repairs in the guide.
  Reviewed twice and accepted by the lead. The design test gains set D (06 section 10).
