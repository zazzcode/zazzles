# Code Scan remediation 01: the plan

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** nothing for 01a. 01b needs the setting `plans.scan_folder` of [00a](00-plans-folder.md), and adds it when it is not there yet

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

`remediate scan-plan make` reads a saved scan and writes `remediation-plan.json`: the items, what stands on what, and a suggestion for the phases. It asks no model and uses no network.

## Decisions

### D-1: The part of the repository is saved (01a)

The result of a scan gets one new list, `package_folders`: each folder of the scanned tree that has a package file. The folder at the top is `.`.

- **One closed list of package files for every language:** `package.json`, `pyproject.toml`, `setup.py`, `requirements.txt`, `Pipfile`, `composer.json`, `pom.xml`, `build.gradle`, `build.gradle.kts`, `go.mod`. One place reads it, `scan/internal/walk`, which already knows the folders that a scan leaves out. No language is asked.
- **The folder of an entry point or function** is the nearest one of that list above its file. The plan works it out, so nothing is saved at each entry.
- **Inside one folder browser and server are two parts.** An entry point of kind `browser` belongs to the browser part, each other one to the server part. Shared code belongs to the folder of its own file, and to the browser part only when every entry point that runs through it is in a browser. A setting, or a function without a route, goes to the browser part only when its folder has no server entry point.
- **The id of a part** is its folder, and for a browser part `@browser` behind it: `.` and `.@browser`. So it does not depend on which other parts there are
- **A package that several services use is a part of its own.** An entry point counts in its own part, also when the repair lies in that package.
- **A scan from before this field** has one server and one browser part, and the plan says "parts not recorded". The published scans stay as they are until their next scan.

*Not used:* `RegistrationFacts.Unit`. Only the JavaScript reader fills it, and it knows only `package.json`.
*Rejected:* a folder at each entry point. It says the same thing hundreds of times.

### D-2: Items are the homes that exist already

`agent/internal/codescan` gives each record of a saved scan one home, for `scan-packet`, `scan-index` and `repair_order` (`newHomeIndex`). The plan uses that index and adds no rule for it. So the plan code stands beside it, in `agent/internal/scanplan/`, and the index gets one function that others can call.

| Home in the index | Kind of item |
|---|---|
| `setting` | `setting` |
| `card` | `function`, with `shared` |
| `route`, for an entry point. An included page has the home of the page that owns it | `entry` |
| `route`, for a function without a known route | `function` |

- **The kind says only what the place is,** and never what was found. An item with only Review items has the same kind as one with a repair.
- **One exception:** an `entry` whose findings to repair are all Poor practice gives each of them to the first `entry`, in the order of file and line, that has a confirmed finding in the same file. Its Review items stay with it. When no such entry exists, nothing moves. The item that takes them names the other entry point in `also_for`.
- **One finding of the plan is one place in the code at that home:** one operation and one kind of weakness, as the index already counts them (`homeProblem`). It names its entry points, each with the status there, and has the worst of them. So one line that 43 routes reach has one id, one answer and one row. When one of its records is to repair, it is a finding to repair.
- The items depend on the scan alone, never on the phases.
- A scan without cards gives no plan. The answer says that a new scan is needed.

*Rejected:* one item for each finding. A route with three problems would be specified, tested and reviewed three times.

### D-3: The id of an item says what it is

| Kind | Id | Example |
|---|---|---|
| `entry` | part, name of the entry point | `entry:.:POST /login` |
| `function` | part, file, name of the function, empty when it has none | `function:.:server.ts:configureApp` |
| `setting` | part, and what makes the group in the index: the application, or the group of routes | `setting:.:application` |
| `protection` | part, kind of weakness | `protection:.:missing-authorization` |

- **It has no line, no id of the scan and no result,** because a repair changes all three. The name comes from `entries[].function.name` or from the function, and not from the name of the entry, which has the line in it. One without a name has an empty name here. The files of a setting are not in its id either, because they are only the ones with a finding. The name in the box shows them.
- **Names repeat.** In juice-shop 18 names stand for 46 entry points, such as `POST /api/Users` five times. The second one gets ` #2` after its id, in the order of file and line. **The number only tells two boxes of this plan apart.** A later scan is connected by its findings and not by this id ([05](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding)).
- **Findings get a short id** in the plan, `F-1`, `F-2` for those to repair and `R-1`, `R-2` for Review items, in the order of the items. The plan has the long ids of the scan beside it. People and the work file use the short one.

### D-4: What stands on what

`stands_on` of an entry point names each shared function in which it has a finding to repair. So the repair there changes what this route does. An item with only Review items can stand on shared code too. In the 11 scans 25 items have something here: 6 with a repair, and 19 with only Review items.

A protection is not in this list, because nobody took it yet when the plan is made. Whoever reads the plan adds it from `covers` once it is in a phase.

`same_function` names the items that also have a finding to repair in the same function, when neither stands on the other. They do not wait for each other in different phases. In one phase their fixes are built one after another, shared function first, then by file and line, so that two branches never change one function at once. In juice-shop four routes are written inside `configureApp`, which is an item too.

Two functions in one file are independent. A browser item does not stand on a server item. Whether a repair changes what goes between them is said in the specification.

### D-5: One protection for many routes is an item without findings

When three or more `entry` items of one part have a confirmed finding with the same kind of weakness and the repair `limit-records-to-the-caller`, the plan has an item of kind `protection`. It names these items in `covers`.

- **It has no finding,** so no finding is ever in two items. The covered items stand on it as soon as the owner takes it.
- **The owner takes it by putting it into a phase.** Without a phase it is an offer and counts nowhere as open work.
- It stands in the plan from the first version, so taking it later changes no file but the phases.
- **Counted in the 11 scans:** two offers, 4 routes of juice-shop and 5 of vuln-symfony.

### D-6: The suggestion is data

`suggested_phase`: 1 for a `setting` or a shared function with something confirmed, and for a function without a route that a registration names, such as middleware. 2 for each other item with something confirmed. 3 for only Poor practice. 4 for only Review items. A protection has none.

`rework` comes from the repair (`strategy.primary`) of each finding. The first row that fits counts for the whole item:

| `rework` | Strategies |
|---|---|
| `likely` | `store-passwords-with-a-slow-hash`, `protect-account-recovery`, `parse-plain-data` |
| `not_known` | `limit-records-to-the-caller`, `remove-dynamic-code`, or a finding without a strategy |
| `none_expected` | The other 15 of `agent/internal/codescan/strategies.json` |

Nothing is decided from either. An item with only Review items has `not_known`.

### D-7: The file

Schema `zazzles.scan.remediation-plan/v1`. A shortened example with made-up values:

```json
{
  "schema": "zazzles.scan.remediation-plan/v1",
  "algorithm": 1,
  "application": "shop",
  "scan": {"findings_sha256": "23e3…", "commit": "f189…"},
  "parts": [{"id": ".", "folder": ".", "side": "server", "name": "Backend"}],
  "entry_points": [
    {"name": "POST /login", "kind": "http", "part": ".", "worst": "confirmed", "items": ["entry:.:POST /login", "function:.:lib/hash.ts:hash"]},
    {"name": "GET /health", "kind": "http", "part": ".", "worst": "none", "items": []}
  ],
  "items": [{
    "id": "entry:.:POST /login", "number": 4, "kind": "entry", "shared": false, "part": ".", "name": "POST /login",
    "findings": [{"id": "F-7", "scan_ids": ["finding:…"], "type": "nosql-injection", "status": "confirmed_vulnerability",
      "strategy": "build-structure-in-code", "file": "routes/login.ts", "line": 28, "function": "login", "code_sha256": "5e1a…",
      "entry_points": [{"name": "POST /login", "status": "confirmed_vulnerability"}]}],
    "also_for": [], "covers": [],
    "stands_on": ["function:.:lib/hash.ts:hash"], "same_function": [],
    "suggested_phase": 2, "rework": "likely"
  }],
  "files": [{"path": "routes/login.ts", "sha256": "7c54…"}]
}
```

- **`entry_points` has every one,** also those without a finding. So the page counts each part, and knows which routes a shared repair finishes. `worst` is `confirmed`, `poor_practice`, `review` or `none`, and counts each finding that names this entry point, with its status there, also in shared code. `items` has the items of those findings, and so also the one that took its Poor practice. A setting of the whole application and an offered protection stand in no entry point: they have boxes of their own.
- **`code_sha256`** is the digest of the weak operation as the scan saved it, with each run of white space as one space. [05](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding) finds the place again by it, also when its line moved.
- **`carried`** stands only at a finding that [`make --replace`](02-work-file-and-commands.md#d-3-the-commands) took over from the last plan, because the new scan misses it and it is not gone.
- **`files`** has each file with a finding, with the digest from the scan. `check --source` compares with it. The scan saves none for some settings files, such as `framework.yaml` and `Dockerfile` of vuln-symfony, with 5 findings. Their `sha256` is empty, and `check` says so.
- **The commit** comes from the run manifest beside `findings.json`. Without one it is empty, and the page says "not recorded". A scan saves no time today, so the page shows none. `application` is the name of the target folder, or `--name`.
- The same scan and the same name give the same bytes. `algorithm` goes up when the same scan gives other bytes.
- The plan can be read without the scan, which Git does not have. Words, explanations and source lines stay in the scan.
- `remediate scan-plan make --findings FILE` writes it into the [plans folder](00-plans-folder.md), and never over a plan that is there. Making the next plan is [02](02-work-file-and-commands.md#d-3-the-commands).

## Scope

**In:** 01a adds `package_folders` under `scan/`, with its [saved-results page](../../../architecture/saved-results.md). 01b adds `agent/internal/scanplan/`, one exported function of `agent/internal/codescan/`, `remediate scan-plan make` and the schema.
**Out:** phases and progress (02, 03), the texts about a protection (05), any text of the Agent.

## Acceptance

All tests are new.

| # | What holds | Test |
|---:|---|---|
| 1 | Two services, one with `requirements.txt` and one with `package.json`, and a package that both use give three folders. A folder without a package file belongs to the nearest one above. A folder that the scan leaves out is not in the list | `TestPackageFoldersAreSaved` |
| 2 | One folder with browser and server entry points gives two parts. Shared code that only the browser runs through is in the browser part | `TestPartsOfThePlan` |
| 3 | In each of the 11 published scans each record to repair and each Review item is in exactly one item, and its item is the home of the index, but for the exception of D-2 | `TestEachFindingHasOneItem` |
| 4 | 19, 167, 9 and 340 items in the four groups, rework 11, 32 and 152, 251 findings to repair (290 in the scan) and 860 Review items (1,037), `stands_on` in 25 items (6 and 19), `same_function` in 5, two offers, and for juice-shop `worst` 36, 1, 78, 68 in the backend and 5, 0, 5, 4 in the frontend, at the scans of `cffd40a5f`. A difference is explained in the pull request, and the proposal corrected | `TestItemCountsOfTheSamples` |
| 5 | The exception of D-2: with Review items, with two routes that could take it, and with none | `TestPoorPracticeMoves` |
| 6 | The same scan gives the same bytes. A file without a digest in the scan stands in `files` with an empty one. The same code with ten empty lines above it gives the same item ids. So does a route of which everything but a Review item was repaired, and a group of settings in two files of which one was repaired, and a function with a name and without a route | `TestPlanIsTheSame`, `TestItemIDKeeps` |
| 7 | The cases of D-4, also two routes with handlers of their own in one file | `TestWhatStandsOnWhat` |
| 8 | Each strategy of `strategies.json` has a word for the rework. A new one without a word fails | `TestReworkOfEachStrategy` |
| 9 | `make` leaves an existing plan, and refuses a scan without cards | `TestMakeKeepsThePlan` |

## Stop and ask

- A published scan has a finding whose home the index does not know.
- Item 4 moves by more than a few items, because the owner decided with those numbers.
