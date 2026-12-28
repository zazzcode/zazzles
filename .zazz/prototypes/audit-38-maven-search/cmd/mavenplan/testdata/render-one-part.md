# Upgrade plan for `pom.xml`

**Result:** 4 vulnerable packages, 2 cleared inside the major line by 3 steps (3 changes), 2 left; 1 more cleared by 1 forced change after the first part, outside the rule of fit.

**What this plan says, and what it does not:** A step fits when, after it, every library still gets each package at the version that its own POM asks for, or at a higher one inside the same major line. Where the project did not keep to that before the plan, a step does not make it worse. That is read from POMs and from nothing else: the plan does not say that the project compiles or runs. It does not see packages of different groups that are released together, and it does not see an API that moved to another name. A step that crosses a major line can need changes of the code.

**How to use it:**

- **First part, inside the major line.** No step of it leaves the major version of a value that it writes. Make the steps in their order. Each was tried on top of those before it, and all of them together. You can stop after any step: none needs a later one, and none needs the second part.
- **There is no second part.** The search across the major line found no step that is not in the first part, or it ended before the second part was whole.

**Fit:** 2 places where a library does not get the version it asks for before the plan, 3 with the first part. A step adds no such place.

**Not planned for:** 4 vulnerable packages that the advisories name and the plan was not asked about.

## First part: inside the major line

3 steps (3 changes). Applied to the project as it is, they clear 2 vulnerable packages. A step is made whole: its change, and the changes that complete it.

| # | File | Section | Change | Clears | What else moves |
|---:|---|---|---|---|---|
| 1 | `pom.xml` | dependency | `g:in`: change `1.0` to `1.1`<br>**Across the major line:** `2.0` clears 3; no step: The change that would help brings in another vulnerable package | **1**<br>`g:in` `1.0` → `1.1` | Nothing |
| 2 | `pom.xml` | parent | `g:parent`: change `1.0` to `1.9` | **1**<br>`g:a/b` `1.0` → `1.5` | Nothing |
| 3 | `a/b/pom.xml` | property in profile `p` | Add `x.version` with `r9` (now `r8`)<br>**The size of this step cannot be told** | **0** | **The new entry also states, as the inherited one does:** the scope `test`; the exclusion `g:y`; the exclusion `g:*` |

### Forced changes after this part

These clear vulnerable packages and are no steps: each leaves a library with another version than it asks for, or needs more changes than a step may have. They were tried after the steps above, each on top of the last.

| # | File | Section | Change | Clears | Does not fit |
|---:|---|---|---|---|---|
| 1 | `pom.xml` | managed dependency | Add `g:forced` with `3.0` (now `1.0`)<br>**Crosses a major line:** `g:forced` `1.0` → `3.0` | **1**<br>`g:forced` `1.0` → `3.0` | `g:forced` at `3.0` where `g:top@1.0` asks for `1.0` |

## Advisories that the steps clear

| Part | Step | Package | Advisories |
|---|---:|---|---|
| First | 1 | `g:in` | I |
| First | 2 | `g:a/b` | A\|B |

## Left open

| Package | Version | Advisories | Why | Lowest release without advisories |
|---|---|---|---|---|
| `g:gone` | `1.0` | G | No change that was tried moves it to a release without advisories | none was found |
| `g:route` | `1.0` | R | No change that was tried moves it to a release without advisories | none was found |

## Cost

- Trials, each a resolution of the project after a change: 1
- Documents read from Maven Central: 1
- Seconds: 1.5

**The search stopped at its limit of 2 seconds,** in the first part, pins inside the major line. A higher limit can find more, and two runs that end by time can differ.
