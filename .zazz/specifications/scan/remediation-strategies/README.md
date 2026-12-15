# Remediation strategies selected by the model's answer

Series index. It connects three things that exist separately today: the typed answer the decision model gives about a
finding, the strategy an agent needs to repair that kind of weakness, and the project's own rules.

**Owner direction, 2026-12-15.** Solve findings in a general way that applies across languages and takes advantage of
the decision model. Organize remediation strategies so that a finding matches one by its pattern. Improve strategy
selection before remediating more applications.

## Where things stand

| Part | Today | Gap |
| --- | --- | --- |
| Dependency work | `SKILL.md` routes by situation to focused cards: upgrade, substitution, runtimes, ecosystems, migration | None for this series |
| Code Scan repairs | Every weakness goes to one card, `references/sources.md`, with a short bullet for logging, validation, query parameters and text output | No card for paths, destinations, commands, dynamic code, uploads, record access and others |
| Standards | Five starters, indexed by prose activities | The agent guesses which one fits |
| Model answers | Each judged use saves closed answers per question | Only MongoDB and SQL text findings use them to choose advice |
| Record access | An `authorization_candidate` needs a store, framework or association the scanner knows | Most operations that read or change a chosen record have no such record |

## Evidence

Four applications were scanned with one build (`38642830`, judge `gpt-6-luna`) on 2026-12-15.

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
- **Removing the injection is not enough.** Independent verification left 8 of 65 NoSQL repairs incomplete. An ordinary
  value still reached another caller's record.
- **Confirmed does not mean certain.** 14 safe controls of the lab are confirmed or poor practice. Engineers left 10
  unchanged after checking them and changed 4 harmlessly. The model was unsure on almost all of them, and nothing told
  the engineer.
- **Language-specific fact extractors were expensive.** Four slices of new JavaScript analysis used three review rounds
  each and were not accepted. Reviewers kept finding code shapes that made a stated fact false.

## Specifications

| Order | Specification | Delivers | Depends on |
| --- | --- | --- | --- |
| 1 | [01 Strategy index](01-strategy-index.md) | A catalog that maps saved answers to strategy IDs, the IDs on each finding and in the packet | None |
| 2 | [02 Strategy cards](02-strategy-cards.md) | One installed card per strategy, the router and the checks that keep cards and catalog together | 01 |
| 3 | [03 Record reach question](03-record-reach-question.md) | One model question about which records an ordinary request can reach, tested before it ships | 01 for the strategy ID; its experiment has no dependency |

01 and 02 can ship without 03. The card for record access exists in 02 and is reached through existing
`authorization_candidate` findings and the reach question in the installed guidance until 03 ships.

## Rules for every specification here

1. **Key on the answer.** A selector names a finding kind, a question and its closed answers. It never names a
   language, framework, driver, package, file, route or field.
2. **The model answers, Go routes.** Go maps a saved answer to a strategy. It adds no verdict and changes no status.
3. **One pattern, several languages.** A card states the rule once. Language notes hold examples and library
   differences only.
4. **The project's rules win.** A card says how a pattern is repaired. A project standard says how this project does
   it. Where they differ, the agent follows the standard unless it leaves the weakness open, and records the conflict.
5. **No sample names** in runtime logic, cards, prompts or fixtures. Measurements may name samples.
6. **Unmeasured stays unmeasured.** Each result names its application, language, model and denominator.

## Effect on earlier work

| Work | Decision (lead default, 2026-12-15, open to the owner's revision) |
| --- | --- |
| Operand observations in the MongoDB request, six known false statements | Finish first. The fix branch `scan-operand-observation-truth` needs one wording change and a review. False text in a request is not left in place |
| `scan-document-filter-scope` and document scopes 2 and 3 | Stop. 03 asks the model the question they tried to derive from syntax, for every language. Revisit only if the 03 experiment fails |
| `scan-operand-positions` and its presentation slice | Park. One tested fix is known. It helps comparison of repaired operations, not strategy selection |
| `scan-protection-forms` | Absorb. 02 cards name the recognized forms from the accepted catalog. A per-finding list is not needed to choose a strategy |
| Repairs of sample applications | Paused until 01 and 02 are installed and checked as 02 requires |

## Change log

2026-12-15 · Series drafted at the owner's request after the second Next.js pilot run and three cross-language scans.
