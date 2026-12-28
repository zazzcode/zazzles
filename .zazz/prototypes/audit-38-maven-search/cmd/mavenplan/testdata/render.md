# Upgrade plan for `pom.xml`

**Result:** 10 vulnerable packages, 2 cleared inside the major line by 3 steps (3 changes), 1 more only with steps across a major line, in a second plan of 2 steps (5 changes) that clears 2 and leaves 1 that the first clears, 6 left; for 2 of those left a change would clear it and is no step; 1 more cleared by 1 forced change after the first part, outside the rule of fit.

**Not everything could be read:** Audit could not read 1 dependency.

**What this plan says, and what it does not:** A step fits when, after it, every library still gets each package at the version that its own POM asks for, or at a higher one inside the same major line. Where the project did not keep to that before the plan, a step does not make it worse. That is read from POMs and from nothing else: the plan does not say that the project compiles or runs. It does not see packages of different groups that are released together, and it does not see an API that moved to another name. A step that crosses a major line can need changes of the code.

**How to use it:**

- **First part, inside the major line.** No step of it leaves the major version of a value that it writes. Make the steps in their order. Each was tried on top of those before it, and all of them together. You can stop after any step: none needs a later one, and none needs the second part.
- **Second part, across a major line.** It is a plan of its own for the project as it is now, not for the project with the first part. It begins with the steps that cross a major line, and those can need changes of the code. Make it as a whole, in its order. The table of the first part says, for each of its steps, what the second part does with it. On a project that has the first part already: take back the steps that the second part does not need, then make the rows of the second part.

**Fit:** 2 places where a library does not get the version it asks for before the plan, 3 with the first part, 2 with the second. A step adds no such place.

**Not planned for:** 4 vulnerable packages that the advisories name and the plan was not asked about.

## First part: inside the major line

3 steps (3 changes). Applied to the project as it is, they clear 2 vulnerable packages. A step is made whole: its change, and the changes that complete it.

| # | File | Section | Change | Clears | What else moves | In the second part |
|---:|---|---|---|---|---|---|
| 1 | `pom.xml` | dependency | `g:in`: change `1.0` to `1.1`<br>**Across the major line:** `2.0` clears 3; no step: The change that would help brings in another vulnerable package | **1**<br>`g:in` `1.0` → `1.1` | Nothing | Not needed there: take it back before the second part<br>**The second part leaves open:** `g:in` |
| 2 | `pom.xml` | parent | `g:parent`: change `1.0` to `1.9` | **1**<br>`g:a/b` `1.0` → `1.5` | Nothing | Step 1 writes `2.0` there |
| 3 | `a/b/pom.xml` | property in profile `p` | Add `x.version` with `r9` (now `r8`)<br>**The size of this step cannot be told** | **0** | **The new entry also states, as the inherited one does:** the scope `test`; the exclusion `g:y`; the exclusion `g:*` | The same, in step 2 |

### Forced changes after this part

These clear vulnerable packages and are no steps: each leaves a library with another version than it asks for, or needs more changes than a step may have. They were tried after the steps above, each on top of the last.

| # | File | Section | Change | Clears | Does not fit |
|---:|---|---|---|---|---|
| 1 | `pom.xml` | managed dependency | Add `g:forced` with `3.0` (now `1.0`)<br>**Crosses a major line:** `g:forced` `1.0` → `3.0` | **1**<br>`g:forced` `1.0` → `3.0` | `g:forced` at `3.0` where `g:top@1.0` asks for `1.0` |

## Second part: across a major line

2 steps (5 changes). Applied to the project as it is, they clear 2 vulnerable packages. A step is made whole: its change, and the changes that complete it.

| # | File | Section | Change | Clears | What else moves |
|---:|---|---|---|---|---|
| 1 | `pom.xml` | parent | `g:parent`: change `1.0` to `2.0`<br>**Crosses a major line:** `g:parent` `1.0` → `2.0`<br>**Crosses a major line:** `g:pair` `1.7` → `2.0`<br>**With it:** dependency `g:lost` in `pom.xml`: write `1.2`, because the raise takes its managed version away, so it gets the version it had<br>**With it:** property `held.version` in `pom.xml`: change `1.0` to `1.4`, because a library now asks for this version<br>**With it:** managed dependency `g:pair` in `pom.xml`: write `2.0`, because it is released together with a package that moved<br>**Still vulnerable after it, with new advisories:** `g:a`: NEW-1, NEW-2<br>**Inside the major line:** `1.9` clears 1 | **2**<br>`g:a/b` `1.0` → `2.5`<br>`g:gone` `1.0`, no longer brought in | 1 package to another version, 2 new, 3 gone<br>**To another major version:** `g:far` `1.0` → `2.0`<br>**To a lower version:** `g:down` `1.0` → `0.9`<br>**To another scope:** `g:scope` `test` → `compile` |
| 2 | `a/b/pom.xml` | property in profile `p` | Add `x.version` with `r9` (now `r8`)<br>**The size of this step cannot be told** | **0** | Nothing |

## Advisories that the steps clear

| Part | Step | Package | Advisories |
|---|---:|---|---|
| First | 1 | `g:in` | I |
| First | 2 | `g:a/b` | A\|B |
| Second | 1 | `g:a/b` | A\|B |
| Second | 1 | `g:gone` | G |

## Left open

Neither part clears these. The reasons are those of the second part.

| Package | Version | Advisories | Why | Lowest release without advisories |
|---|---|---|---|---|
| `g:route` | `1.0` | R | A change clears it, and leaves a library with another version than it asks for: `g:up` to `4.0`, `g:lost` to `1.2`<br>**It clears:** `g:route`, `g:other`<br>**Does not fit:** `g:api` at `1.7` where `g:new@4.0` asks for `2.0`<br>**How far the search looked:** of 40 higher releases on this side of the major line, 6 tried, from `4.0` down to `3.1`; 12 ruled out without a trial, by an advisory or by the time of the release; 22 not looked at. | `2.0` |
| `g:many` | `1.0` | M | A change clears it, and needs more changes beside it than a step may have: `g:many` to `1.1`, `g:lost` to `1.2`<br>**It clears:** `g:many`<br>**How far the search looked:** of 1 higher release on this side of the major line, 1 tried, from `1.1` down to `1.1`. | none was found |
| `g:young` | `1.0` | Y | The releases without advisories are too new: 1.1<br>Released 2026-12-25 22:30 UTC<br>**New with the plan:** Y | none was found |
| `g:a` | `1.0`, with the plan `1.1` | X | The change that would help brings in another vulnerable package: \<b\> \| x | `1.2` |
| `g:b` | `1.0` |  | The search ended before this package was decided | not looked for |
| `g:c` | new with the plan: `1.0` |  | another\_reason | none was found |

**The first part alone also leaves 1 package that the second part clears:** `g:gone` (step 1).

**The second part leaves 1 package that the first part clears.** A step that fits the project as it is does not fit it after a step across a major line:

| Package | Version | Advisories | Why | Lowest release without advisories |
|---|---|---|---|---|
| `g:in` | `1.0` | I | A change clears it, and leaves a library with another version than it asks for: `g:in` to `1.1`<br>**Does not fit:** `g:api` at `2.0` where `g:in@1.1` asks for `1.1` | `1.1` |

## Cost

- Trials, each a resolution of the project after a change: 1
- Documents read from Maven Central: 1
- Seconds: 1.5
- Of the answers of Maven Central and OSV, 7 came from the cache directory of an earlier run and 2 from the network. The seconds are those of this run: a run without saved answers takes longer.

**The search stopped at its limit of 2 seconds,** in the first part, pins inside the major line. A higher limit can find more, and two runs that end by time can differ.
