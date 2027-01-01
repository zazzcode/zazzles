# Code Scan remediation 01: the plan

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** nothing for 01a. 01b needs [00a](00-plans-folder.md)

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

`remediate scan-plan make` reads a saved scan and writes `remediation-plan.json`: the items, what stands on what, and a suggestion for the phases. It asks no model and uses no network.

## Decisions

### D-1: The scan saves the folder of the part (01a)

Each entry point and each shared function gets the folder of its nearest package file. The scan knows it while it runs (`RegistrationFacts.Unit`) and does not save it. Its `applications[]` has a folder only for applications that the settings name.
**Why there:** the plan is made from the saved scan alone, without the source. A scan from before this field has one part, and the plan says "parts not recorded".

### D-2: Items

The first rule of the [proposal](../../../proposals/code-scan-remediation-plan.md#1-what-one-item-is) that fits decides. In the words of the saved scan:

| # | Kind of item | From |
|---:|---|---|
| 1 | `setting` or `shared` | A finding whose `setting_scope` reaches beyond one entry point, or a card of shared code with a finding to repair. The card decides what shared means: two or more entry points or functions. Also a function without a known route that a registration names, such as middleware |
| 2 | `entry`, of another route | Only Poor practice in the code of a route, and another route repairs something confirmed in that file. It goes to the first such route, in the order of file and line |
| 3 | `entry` | An entry point with a finding to repair in its own code |
| 4 | `code` | A function without a known route that no registration names |
| 5 | `review` | An entry point or function with only Review items |

- The items depend on the scan alone, never on the phases.
- Middleware without a known route gets an open question: "Which routes run through it?"
- **Why not one item for each finding:** a route with three problems would be specified, tested and reviewed three times.

### D-3: The id of an item says what it is

It is made from the kind, the folder of the part, and the method and path, or the file and the function. It has no line, no order number and no id of the scan.
**Why:** the saved ids change when the file is edited, and the plan must be connected with a later scan. Two items that would get the same id get the file added, and then a number in the order of the file. This happens: in juice-shop 18 names stand for 46 entry points, such as `POST /api/Users` five times.
Each finding keeps its problem key and its kind of weakness beside the saved id.

### D-4: What stands on what

`stands_on` names an item when a route runs through its shared code, or when both change the same function. Two functions in one file are independent.
A browser item does not stand on a server item. Whether a repair changes what goes between them is said in the specification.

### D-5: The suggestion is data

Each item has `suggested_phase` from 1 to 4, by the [table of the proposal](../../../proposals/code-scan-remediation-plan.md#the-suggestion). Each has `rework`: `none_expected`, `likely` or `not_known`, from the kind of repair. Nothing is decided from either.

### D-6: The file

- Schema `zazzles.scan.remediation-plan/v1`, with `algorithm`, which goes up when the same scan gives other bytes.
- It names the scan by the SHA-256 of `findings.json`, and the commit when the scan has one. It has no time and no random id, so the same scan gives the same bytes.
- The findings stay in the scan. The plan has for each its id, problem key, kind, status, file and line. So the page can be drawn, and another worktree can read the plan, without the scan, which Git does not have.
- It is written into the [plans folder](00-plans-folder.md). `make` never writes over a plan. `--replace` does, and refuses while the work file has an item that is begun and not finished.

## Scope

**In:** 01a changes the saved scan under `scan/`, its [saved-results page](../../../architecture/saved-results.md) and the published samples as far as the field needs it. 01b adds `internal/scanplan/`, `remediate scan-plan make` and the schema.
**Out:** phases and progress (02, 03), the offer of one shared protection (05), any text of the Agent.

## Acceptance

All tests are new.

| # | What holds | Test |
|---:|---|---|
| 1 | Two services with a package file each, and a package that both use, give three parts. A folder without a package file belongs to the nearest one above | `TestPartFolderIsSaved` |
| 2 | In each of the 11 published scans each finding to repair is in exactly one item, and no Review item is lost | `TestEachFindingHasOneItem` |
| 3 | The numbers of the proposal hold: 20, 167, 9 and 340 items in the four groups, at the scans of `cffd40a5f`. A difference is explained in the pull request, and the proposal corrected | `TestItemCountsOfTheSamples` |
| 4 | One case for each row of D-2, also rule 2 with a file that has two routes with something confirmed | `TestKindOfItem` |
| 5 | The same scan gives the same bytes. The same code with ten empty lines above it gives the same item ids | `TestPlanIsTheSame`, `TestItemIDKeepsThroughAnEdit` |
| 6 | The cases of D-4, also two routes with handlers of their own in one file | `TestWhatStandsOnWhat` |
| 7 | `make` leaves an existing plan. With `--replace` it refuses while an item is begun | `TestMakeKeepsThePlan` |

## Stop and ask

- A published scan has a finding that none of the rules of D-2 takes.
- Item 3 moves by more than a few items, because the owner decided with those numbers.
