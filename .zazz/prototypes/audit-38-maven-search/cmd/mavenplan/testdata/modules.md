# Upgrade plan for `pom.xml`

**Result:** 10 vulnerable packages, 5 cleared inside the major line by 3 steps (3 changes), 5 left, 1 without an answer about advisories. The project has 7 modules, and a package counts once in each module that has it.

**What this plan says, and what it does not:** A step fits when, after it, every library still gets each package at the version that its own POM asks for, or at a higher one inside the same major line. Where the project did not keep to that before the plan, a step does not make it worse. That is read from POMs and from nothing else: the plan does not say that the project compiles or runs. It does not see packages of different groups that are released together, and it does not see an API that moved to another name. A step that crosses a major line can need changes of the code.

**How to use it:**

- **First part, inside the major line.** No step of it leaves the major version of a value that it writes. Make the steps in their order. Each was tried on top of those before it, and all of them together. You can stop after any step: none needs a later one, and none needs the second part.
- **There is no second part.** The search across the major line found no step that is not in the first part.

**Fit:** 0 places where a library does not get the version it asks for before the plan, 0 with the first part. A step adds no such place.

## First part: inside the major line

3 steps (3 changes). Applied to the project as it is, they clear 5 vulnerable packages. A step is made whole: its change, and the changes that complete it.

| # | File | Section | Change | Clears | What else moves |
|---:|---|---|---|---|---|
| 1 | `pom.xml` | managed dependency | Add `commons-codec:commons-codec` with `1.15` (now `1.11`) | **3**<br>`commons-codec:commons-codec` in `a` `1.11` → `1.15`<br>`commons-codec:commons-codec` in `b` `1.11` → `1.15`<br>`commons-codec:commons-codec` in `d` `1.11` → `1.15` | Nothing |
| 2 | `c/pom.xml` | managed dependency | Add `commons-codec:commons-codec` with `1.15` (now `1.11`) | **1**<br>`commons-codec:commons-codec` in `c` `1.11` → `1.15` | Nothing |
| 3 | `e/pom.xml` | managed dependency | Add `commons-codec:commons-codec` with `1.15` (now `1.11`) | **1**<br>`commons-codec:commons-codec` in `e` `1.11` → `1.15` | Nothing |

## Advisories that the steps clear

| Part | Step | Package | Advisories |
|---|---:|---|---|
| First | 1 | `commons-codec:commons-codec` in `a` | GHSA-made-up\_1, GHSA-made-up\_2 |
| First | 1 | `commons-codec:commons-codec` in `b` | GHSA-made-up\_1, GHSA-made-up\_2 |
| First | 1 | `commons-codec:commons-codec` in `d` | GHSA-made-up\_1, GHSA-made-up\_2 |
| First | 2 | `commons-codec:commons-codec` in `c` | GHSA-made-up\_1, GHSA-made-up\_2 |
| First | 3 | `commons-codec:commons-codec` in `e` | GHSA-made-up\_1, GHSA-made-up\_2 |

## Left open

| Package | Version | Advisories | Why | Lowest release without advisories |
|---|---|---|---|---|
| `org.apache.httpcomponents:httpcore` in `a` | `4.4.13` | GHSA-made-up\_1, GHSA-made-up\_2 | The releases without advisories are pre-releases or another variant of the package: 4.4.16-beta1 | none was found |
| `org.apache.httpcomponents:httpcore` in `b` | `4.4.13` | GHSA-made-up\_1, GHSA-made-up\_2 | The releases without advisories are pre-releases or another variant of the package: 4.4.16-beta1 | none was found |
| `org.apache.httpcomponents:httpcore` in `c` | `4.4.13` | GHSA-made-up\_1, GHSA-made-up\_2 | The releases without advisories are pre-releases or another variant of the package: 4.4.16-beta1 | none was found |
| `org.apache.httpcomponents:httpcore` in `d` | `4.4.13` | GHSA-made-up\_1, GHSA-made-up\_2 | The releases without advisories are pre-releases or another variant of the package: 4.4.16-beta1 | none was found |
| `org.apache.httpcomponents:httpcore` in `e` | `4.4.13` | GHSA-made-up\_1, GHSA-made-up\_2 | The releases without advisories are pre-releases or another variant of the package: 4.4.16-beta1 | none was found |

## Not known

The advisories of these packages could not be read. They can be vulnerable:

- `org.slf4j:slf4j-api` in `f`

## Cost

- Trials, each a resolution of the project after a change: 4
- Documents read from Maven Central: 18
- Seconds: N

The search ended by itself, within its limits.
