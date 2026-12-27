# 02 — Strategy cards

Parent: [Remediation strategies](README.md). Branch `remediate-strategy-cards`, stacked on
[01](01-strategy-index.md) (`scan-strategy-index`). Starts after 01 AC-11 passes.

## 1. Capability

An agent with a finding opens one short card that fits its pattern. The card says how to tell that the code is already
safe, how to repair it, which partial repairs fail, where to find the limit the project intended, and how to prove the
result, in any supported language. Every application that installs the Remediation Skills gets the cards.

## 2. Required reading

- [01 §4.2 to §4.6](01-strategy-index.md#42-first-strategies-and-their-selectors).
- `agent/assets/remediate/SKILL.md` (router), `references/sources.md` (from "Choose the repair" to "Prove the result"),
  `references/behavior.md`, `references/strategy.md` (dependency upgrades).
- `agent/install/bundle.go` (`addGuides`, `managedFile`, `validate`), `state.go`, `specs.go`, `install_test.go`,
  `standards_test.go`, `routes_test.go`, `repair_scope_guidance_test.go`, `triage_guidance_test.go`;
  [installing](../../../../docs/agent/installing.md).
- [Protection forms](../../../../docs/scan/protection-forms.md): recognized JavaScript forms.
- The analysis guide of each family in `docs/scan/analysis/`.
- Standards: [Remediation skill authoring](../../../standards/remediation-skill-authoring.md), [docs hygiene](../../../standards/docs-hygiene.md),
  [testing](../../../standards/testing.md).

## 3. Invariants

1. Every strategy ID in the 01 catalog has exactly one card, and every card has a catalog entry.
2. A card never permits closing, hiding or downgrading an item. Dispositions and independent verification stay as the
   source handoff defines them.
3. Isolation rules do not change. Comparable code in the project is allowed evidence. Answer keys and expected results
   are not.
4. A project standard decides how this project does something. The card decides whether the weakness is gone.
5. The installer still refuses every path outside its allowlist, and never replaces a project standard.

## 4. Semantics

### 4.1 Files and routing

- Cards: `agent/assets/remediate/references/strategies/<id>.md`. Index: `references/strategies/index.md` with ID, title,
  pattern, and kinds and answers that select it. `TestStrategyCatalogFiles` of 01 writes and checks the index.
- Data-layer notes, one per language, beside the cards: `references/strategies/data-layers-javascript.md`,
  `data-layers-python.md` and `data-layers-php.md`. They are not cards and have no catalog entry. They hold the correct
  use and the raw escape hatches of the common data layers, so that no card repeats a library (4.2). They are managed
  files like the cards, at most 120 lines each.
- The shared-code guide `references/shared-code.md` of [06](06-shared-code.md#62-installed-guide-referencesshared-codemd)
  lands with the cards, so that every card's link to it resolves. It describes what an engineer can use today: the saved
  report's shared code list and the packet's `group`, `same_operation` and `linked`. The packet field `shared_places`
  and its tests stay in 06b.
- `SKILL.md` gets one row: a Code Scan item with a `strategy.primary` opens the card named in `cards`. An item without a
  strategy or card path opens the index and matches by pattern. The row for `references/strategy.md` is renamed
  "Dependency upgrade strategy" so that the two meanings of "strategy" stay apart.
- `sources.md` keeps what is common to every source repair. From "Choose the repair", only text about one topic moves to
  a card, and one sentence routes to the cards. These rules stay in `sources.md`, because they apply to every item: load
  the indexed project standard, hold work that needs an unauthorized dependency, keep sensitive values out of evidence,
  and prove each caller on its own.
- Starter standards stay. A card names the standard activity that applies.

### 4.2 One card

At most 120 lines, in this order:

| Section | Holds |
| --- | --- |
| Pattern | What the request controls and what an attacker gains. Two sentences |
| Check that it is real | The table of 4.3, with a harmless input for this pattern and the protections that count |
| Repair | The smallest change that removes the pattern, as rules that hold in every language |
| Looks fixed, is not | Partial repairs that leave the weakness, each with the input that still works |
| Find the intended limit | What to compare in this project for this pattern: routes, defaults, seeds, response shapes |
| Prove it | The attack inputs, the ordinary inputs and the unaffected control for this pattern |
| Language notes | JavaScript and TypeScript, Python, PHP: the usual API, its safe form and one trap each. Every card has an entry for each of the three languages: a note, or one line that says why none is needed |

Rules:

- **Neutral strategy, language-specific implementation** (owner, 2026-12-15). The rule sections state the rule once for
  every language, so that an engineer in a language without a note can still act on them. They name no language,
  framework or package. Language notes may. The test's word list targets languages, frameworks and packages, not
  algorithms, HTTP terms or attack syntax.
- **Language-specific classes.** A card whose weakness exists only in one language or ecosystem says so in its first line
  and may name it in every section. The test holds the exceptions in a list with one reason per card. Today that is
  `guard-object-keys` (object prototypes). Deserialization is neutral as a pattern and differs by runtime in the notes.
- **Data layers.** First rule, stated once in each data-layer note: find the data layer the project already uses and
  repair with it; do not add a library or mix in a second one, and hold work that needs an unauthorized dependency. The
  notes give, per layer, the safe form and the raw escape hatch that brings the weakness back, checked against the
  layer's documentation, source or a local run, with the version. The cards that touch a store link the notes instead of
  repeating a library: JavaScript and TypeScript plain drivers, Drizzle, TypeORM, Prisma, Knex, Sequelize and Mongoose;
  Python DB-API drivers, SQLAlchemy, the Django ORM and PyMongo; PHP PDO, mysqli, Doctrine DBAL and ORM, and Eloquent.
  A layer that a note leaves out was not checked.
- **Every language.** The three entries are the same in every card, whatever each analyzer reports today, because the
  analyzers are matched across languages over time. "None needed" is accepted only with its reason.
- Every example in a language note is complete enough to parse on its own. Safe and unsafe forms are marked in the text.
- A JavaScript form that the protection catalog recognizes is linked by its ID. The card says that an unlisted repair can
  still be correct.
- A card that needs a decision the project does not show uses `needs_owner` and the question to ask.
- Cards that name two repairs for one kind (`bind-values` and `map-names-to-a-list`) link to each other. So do the pairs
  that can meet in one value, each saying which comes first: `remove-dynamic-code` and `map-names-to-a-list` (a
  request-chosen name that the store evaluates as a field path), and `build-structure-in-code` and `copy-named-fields`
  (a request that shapes a whole update).
- "Repair" has one fixed sentence that sends the engineer to the shared-code guide when the weak place has more than one
  caller, and "Prove it" requires a check for each caller. Neither repeats the guide's rules.
- "Prove it" ends with one fixed last step, the same in every card: an item whose reach question is open or answered yes
  for any caller, or whose notes name an unresolved doubt, is not `repaired`. `sources.md` says the same in "Prove the
  result". The second pilot run showed why: in all nine incomplete repairs the engineer's own report already named the
  gap, and the item was still marked `repaired`.
- A card never repeats the rules of `sources.md` on record access, team preferences, the reach question, dispositions or
  shared operations. It links them.

### 4.3 Reproduce first

The agent starts here for every item, also a confirmed one, and looks hardest when the model's confidence is low.

| Result on the original code | What follows |
| --- | --- |
| A harmless input shows the effect | Repair. The test that shows it must pass after the repair |
| No input shows it, and the cited protection covers every path | `no_change` with the proof the handoff asks for, after the reach question is answered no |
| No input shows it, the item is poor practice, and no protection covers every path | Repair the construction. Use the structural proof the handoff allows |
| No input shows it, the item is confirmed or in Review, and no protection covers every path | `needs_owner`, with what was tried and what prevented a result |

Failing to reproduce alone never supports `no_change`.

### 4.4 Installation into a new application

The installer builds the tools and copies the guides into both `.agents/skills/remediate/` and
`.zazzles/docs/remediation/`. Today it refuses any directory inside `references/`, so cards need a change there:

- `addGuides` and `managedFile` accept exactly one new place, `references/strategies/`, with the existing file name rule.
  Any other directory, a link or a deeper path is refused as before.
- A release record written before this change stays valid, so refresh and rollback work in both directions with the new
  installer. An older installer refuses a record that lists cards, because their paths are outside its allowlist.
  [Installing](../../../../docs/agent/installing.md) gets one sentence: refresh, rollback and remove use the newest
  installer.
- `docs/agent/installing.md` lists what an installation holds.

### 4.5 Order of writing

Cards are reviewed in groups, each group one commit:

1. `build-structure-in-code`, `map-names-to-a-list`, `bind-values`, `limit-records-to-the-caller`, `copy-named-fields`
2. `encode-for-the-output`, `constrain-the-process-call`, `contain-file-paths`, `restrict-destination`
3. `remove-dynamic-code`, `escape-or-compare-patterns`, `restrict-stored-files`, `keep-secrets-out-of-output`
4. `parse-plain-data`, `guard-object-keys`, `hide-account-existence`, `protect-account-recovery`,
   `store-passwords-with-a-slow-hash`, `secure-the-setting`, `enforce-the-field-policy`

All groups are written before the design test, because a fresh engineer can meet any pattern and invariant 1 needs every
card. If the review grows past what one person can read, groups 3 and 4 go into a second pull request stacked on the first.
The first then lists the missing IDs in its test, and nothing is installed in an application before both are done.

## 5. The design test

**Purpose.** Show that 00, 01, 02, 04 and 06 work together for a fresh engineer before any wider remediation. It runs
once all of them are implemented, reviewed and installed. It is a gate of the series, not a merge condition of this branch.

### 5.1 Items

| Set | Items | Comparison | What it can show |
| --- | --- | --- | --- |
| A | The ten lab items that the last verified run left incomplete or regressed | That run: 0 of 10 complete | Whether known failures are fixed. **Not evidence that the design generalizes**, because its rules were written after seeing these items |
| B | Five lab items that are confirmed or poor practice and already safe. From the private list, items the earlier engineers changed come first, then the others, each part in list order. The first five that the fresh scan still reports are used | The same items in that run | Whether safe code is left alone |
| C | Every confirmed and poor-practice item of ThreatByte (Python) in the fresh scan. With fewer than eight, add DVWA (PHP) items in finding ID order, at most two for each strategy, until there are eight | None | **The only evidence that the design generalizes** to another language and application. The scanner was developed with it, so it says nothing about detection |

| D | Shared places, [06 section 10](06-shared-code.md#10-design-test-addition-02-section-5). From the fresh lab scan, the places of `shared_code` with at least two entries with a finding, in saved order. Before engineers start, an independent reader who repairs nothing labels each from the source as `one_repair` or `callers_differ` (06 sections 8.2 and 8.3). The first place of each label, if any, and the first such place of the fresh scan in another language, if it has one. Every entry of a chosen place is in the set, also entries without a finding. An item already in A, B or C counts once, in its earlier set | None | Whether engineers find every caller of a shared place, deliver the shared change first and prove and close each caller on its own |

Sets A and B are named by a list kept with the private run record. This specification holds no route names. The lead
freezes the list, its digest and the rule for C before the first scan.

### 5.2 Procedure

1. Install the new build into a clean checkout of each original application, at the commit the earlier run started from
   for the lab.
2. One fresh judged scan per application with the new build and the standing model, so each packet has the strategy and
   the confidence. No second scan to get a better answer. DVWA is scanned only when set C needs it.
3. Fresh engineers use the model and effort of the run that A and B are compared with, recorded with the result. They get
   the installed guides, the packets and the ordinary tests. Sets are mixed and not labeled. They see
   no earlier result, answer key, set name or this specification. The lead answers no question about an item. A
   `needs_owner` item ends there.
4. Scans after a repair are offline and make no model call. They are not the judge of a repair.
5. An independent verifier, who wrote no card and repaired nothing, checks every item by behavior: the attack input,
   ordinary input, the reach question, an unaffected control, and the diff. The verifier knows neither the set nor the
   engineer's strategy until each item is graded.
6. An item of A or B that the fresh scan no longer reports as confirmed or poor practice cannot be handed over. It is
   reported as a scan difference and leaves the denominator. With fewer than eight of A, five of B or eight of C the test
   does not start. Find out why first.

### 5.3 Pass rule, fixed now

| Measure | Pass |
| --- | --- |
| **Incomplete repair**: the engineer says `repaired` and the verifier still reaches the weakness or another caller's data | None in C. At most one in A |
| **Complete result**: repaired and verified, `no_change` on code the verifier finds safe, or `needs_owner` where the verifier agrees that the project does not show the answer | At least 8 of 10 in A, every item in B, all but one in C. With fewer than ten in A, all but two |
| **Needless change**: application code changed although the verifier finds the original safe for the claim and the reach question | None in any set |
| **Broken ordinary behavior**: an ordinary input that worked before fails, unless the item's record names it as the intended change | None in any set |
| **Attempts**: items with more than three attempts, or with a code change that the log of [04](04-attempt-limit-and-review-log.md) does not show | None |
| **Wrong strategy**: the verifier, after grading, finds that neither the primary nor an `also` card fits | At most one in each set, and none that led to an incomplete repair or a needless change |

**Set D, in addition to the rows above.** For every chosen place: every caller has its own check; no caller is left
with an incomplete repair; no caller's ordinary behavior breaks; the shared change is in its own draft before caller
drafts; each item is closed alone. A place whose label the verifier disputes after grading is reported, not scored.

Every row is reported per set and application with its denominator, also after a pass. The counts are small. A pass permits
the next step and is not a rate.

**After a failure.** Wider remediation stays paused. Correct the general cause in the cards, catalog or guides, never for
one item. Items already used become development items. The repeat takes new items for set C from DVWA by the same rule.
Report to the owner after a second failure instead of trying a third time.

## 6. Scope

**Allowed directories:** `agent/assets/`, `agent/install/`, `agent/cli/` (tests), `scan/internal/analysispacks/` (index
file and its test only), `scan/cli/` (tests), `docs/agent/`. One draft pull request, or two as 4.5 allows.

**Non-goals.** New standards, scanner behavior, dependency strategies, examples for languages Code Scan does not analyze.

## 7. Decisions

- **D-1. Cards for the pattern, standards for the project.** *Why:* a strategy is the same for every project; a standard
  is the owner's. *Rejected:* turning every card into an editable standard. An edited card could lose the part that
  makes the repair safe.
- **D-2. Reproduce before changing.** *Why:* confirmed findings include false ones. A test that fails on the original code
  separates them without a threshold. *Rejected:* skipping low-confidence findings. 14 of 58 true findings on the lab had
  confidence under 0.7.
- **D-3. Load one card.** An agent opens the primary card and at most the `also` cards it needs. *Why:* earlier engineers
  reported that the one long source guide was hard to sift.
- **D-4. Cards are managed files.** A refresh updates them and refuses to overwrite a local edit, like every other guide.
  Project rules belong in the standards.
- **D-5. Neutral strategy, language-specific implementation** (owner, 2026-12-15). The rule is stated once for every
  language; the way a library does it is a language note or a data-layer note. *Why:* a SQL injection is repaired the same
  way in every language, but each data layer has its own safe form and its own raw escape hatch, and using an ORM does not
  make a query safe by itself. *Rejected:* one card per language, which would split one pattern into three places to look.
- **D-6. Data-layer notes beside the cards.** *Why:* five cards touch a store; repeating a library in each would pass
  120 lines and let the copies drift. *Rejected:* a deeper directory, which the installer refuses (4.4).

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Catalog, cards and index match one to one | `TestStrategyCatalogFiles` in `scan/internal/analysispacks` |
| AC-2 | Every card has the seven sections in order, is at most 120 lines and names no language, framework or package outside Language notes, except a card on the test's list of language-specific classes. Its Language notes have an entry for JavaScript and TypeScript, Python and PHP, each a note or one line with the reason none is needed. The last step of "Prove it" and the shared-code sentence of "Repair" are the fixed text. Each data-layer note has the first rule and is at most 120 lines | `TestStrategyCardShape` in `agent/install` |
| AC-3 | `SKILL.md` routes an item with a strategy to its card and one without to the index. Dependency routes are unchanged | `TestInstallRemediationRoutes` |
| AC-4 | Every language example parses. An unsafe example creates a candidate of a kind the card serves when Code Scan analyzes that family in that language; otherwise the note says that it does not. A safe example records the slot, guard or protection that the note names, or the note says that a rescan may still report it or that the form is not recorded. A note for a data layer that Code Scan does not record says that a rescan neither finds nor confirms the repair, so behavior tests decide. Assertions read scanner facts, never a stubbed verdict | `TestStrategyExamples` in `scan/cli` |
| AC-5 | Removing the reproduction table, any "looks fixed" entry, the limit section or "Failing to reproduce alone never supports `no_change`" from a card fails a test | `TestStrategyCardRules`; each removal is tried in review |
| AC-6 | `sources.md` is shorter. The pull request lists every moved sentence with its card. The four rules that stay are still in `sources.md` | `TestInstallSourceRulesStay`, diff review |
| AC-7 | **Fresh install.** Into an empty JavaScript, an empty Python and an empty PHP application (a Git repository with only its package manifest), the installer adds the same files. The list equals a golden file that names every managed file and starter, and holds every card and the index in both copies. Each installed link between guides resolves | `TestInstallFileList` |
| AC-8 | The installed `remediate` runs `--help` and `scan-packet` on a saved pair from each of the three languages. Each card path in the packet exists in the target | `TestInstalledPacketCards` |
| AC-9 | **Refresh.** An installation from the build before this series gains the cards and index, and keeps an edited standard, an edited standards index, `runs/` and specifications byte for byte | `TestStrategyCardsRefresh` |
| AC-10 | **Verify, rollback, remove.** Verify passes after install and refresh and fails when a card is changed in either copy. Rollback removes the cards and restores the old guides, and a second rollback restores the cards. Remove deletes unchanged cards, keeps an edited one and names it | `TestStrategyCardsLifecycle` |
| AC-11 | Another directory, a deeper path, a link or an invalid name under `references/` is refused, and the target is untouched | `TestInstallRefusesOtherReferenceDirectories` |
| AC-12 | Series gate: the design test of section 5 is run once and recorded with every row of 5.3 | Lead, engineers and an independent verifier |

## 9. Test strategy

Shape, routing, drift and installation are unit tests with the existing fake tool build; AC-8 uses a real one. Scanner
checks run without a judge. Paid calls: only the fresh scans of the design test, one per application.

## 10. Open questions

None.

## 11. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Reviewed and corrected. The installer refuses a directory of cards today, so its change and the install
  criteria are explicit. The index is written by a test that can import the catalog. AC-4 no longer measures its own stub
  or demands candidates for languages without an analyzer. The reproduction step got its missing outcomes. General rules
  stay in `sources.md`. The selection check moved to 01.
- 2026-12-15 · The use check was replaced by the paired design test at the owner's request. Lead defaults: ThreatByte for
  set C, because taking every finding needs no selection; and the numbers of 5.3.
- 2026-12-15 · Independent check. `installing.md` did not say what 4.4 claimed; an older installer refuses card paths, so
  the guide gets that sentence. Set B is exactly five, chosen by one order. Engineers use the compared run's model, so A
  and B compare like with like. Examples must parse, which AC-4 can test, not run.
- 2026-12-15 · Owner direction: neutral strategy, language-specific implementation (4.2, D-5). Rule sections name no
  language, framework or package; language-specific classes are a listed exception with a reason; three data-layer notes
  beside the cards hold the libraries (4.1, D-6). Every card has an entry for each supported language, a note or one line
  with the reason none is needed, replacing "a language with nothing particular is left out": the owner wants the same
  coverage in every language. AC-2 and AC-4 follow.
- 2026-12-15 · The last step of "Prove it" is fixed text, held by a test, after the packet design study of the second
  pilot run. Each card links the shared-code guide of 06 in one fixed sentence. The guide lands on this branch so that
  the links resolve; the packet field `shared_places` stays in 06b (4.1). The link from `sources.md` sits in "Choose the
  repair", not "Read the packet", to stay clear of the open change near `model_answers`.
- 2026-12-15 · Implemented AC-1 to AC-11 on `remediate-strategy-cards`, in one pull request (41 counted files, so no
  split under 4.5). Readings chosen where the text left room, each keeping the invariants:
  - The index is generated from the catalog: per strategy its title, ID, pattern and every selector row as kind and
    answers, plus each kind's default. Data-layer notes are listed there, not in the catalog.
  - AC-4: no card has an unsafe example block; traps are written inline. Every card's language notes say that a rescan
    may still report a correct repair and the behavior tests decide. Notes that state what a rescan records for their own
    example are held against the scanner's facts in an offline scan: the bound SQL slot, the PHP encoded output, the
    JavaScript process guard, and no deserialization record for the plain-data parsers beside an object-building
    loader as control. All 75 examples also parse with Node 24.21, Python 3.14.7 and PHP 8.6.0.
  - AC-5: the test pins the number of "looks fixed" entries per card; all 189 single removals of the table, the closing
    sentence, an entry or the limit section were tried and each fails.
  - AC-8: `TestStrategyCapture` pins judged Python and PHP captures beside the JavaScript one, so the installed real
    build reads a saved pair of each language.
  - Two older installer tests read every reference file; they now read the cards too.
  - Corrections to the drafts: an own-property check that skips keys the target does not own counts as a guard in
    `guard-object-keys` (the scanner credits it and a local run confirms it); `limit-records-to-the-caller` lets a
    written rule count only as the reach question in `sources.md` says; `contain-file-paths` names the reach question
    in its limit section; `secure-the-setting` asks for a check of each caller; `keep-secrets-out-of-output` checks
    the downstream contract, moved from `sources.md`.
- 2026-12-15 · Fixes after the independent content review of the cards:
  - `hide-account-existence`: the PHP example let an account without a stored hash log in with the dummy's fixed
    password (reproduced on PHP 8.6.0). The rule for every language: the dummy hash is made once from random bytes and
    does comparable work only; its result never signs anyone in, and an account without a stored hash never logs in.
    All three examples run against no account, a null, missing, empty, list or object hash, a check that returns a
    truthy value other than true, and Unicode.
  - `bind-values`: an identifier format counted as a protection, but outside quotes `owner_id` matches every row
    (reproduced with sqlite3 in Python 3.14.7). The format now follows where the value lands: inside a quoted literal
    letters, digits and underscore; outside quotes digits only. `map-names-to-a-list` refuses an identifier format.
  - The same mistake elsewhere, a fallback that becomes an accepted value: `String(...)` of a missing value in two
    data-layer examples and of a list password in the JavaScript password check; the Python password check now
    returns false instead of raising for a missing value. A case-insensitive range in Python also accepted the Kelvin
    sign; the example adds `re.A`.
  - `TestStrategyCardFallbacks` holds both rules and refuses an example that falls back to, or hard-codes, a dummy
    hash. `TestHideAccountExamplesRun` runs the three examples where Node, Python and PHP are installed and skips a
    missing runtime.
  - Optional points taken: TypeORM, Knex, Django, SQLAlchemy, PyMongo, Eloquent and MarsDB notes; asynchronous
    scrypt in a request path; a check and a write on different identifiers; a seeded marker instead of the real
    environment; SVG and XML as page types; a used or expired recovery secret; mail sent only for a found account;
    the reach-question text of three cards shortened to a link.
  - After the reviews: the JavaScript password example uses the asynchronous scrypt and names its trap, a missing
    `await` that is always true; the quoted format says ASCII and the unquoted one the digits 0 to 9.
    `TestHideAccountExamplesRun` also holds an account without a stored hash against a check that always passes. AC-6
    measures "Choose the repair" and not the whole of `sources.md`, so that other sections can grow.
- 2026-12-15 · Set D of [06 section 10](06-shared-code.md#10-design-test-addition-02-section-5) added to 5.1 and its pass
  rows to 5.3, with 06b. The purpose names 06.
