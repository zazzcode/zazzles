# Shared symbol index: results of step 0

[Proposal](../proposals/shared-symbol-index.md) · 2026-12-25 · Code Scan

This record holds what step 0 of the proposal measured: the comparison of whole applications, a throwaway trial of the index for Python and JavaScript, and a census of the forms that step 1 repairs. It ends with the owner's decisions.

- **Base:** `stage` at `52c4a8bb8`. No model and no key were used.
- **The trial code is not merged.** Its interface is copied into the [proposal](../proposals/shared-symbol-index.md#what-the-trial-built), so that it can be built again.
- **Outcome:** the index works and changes nothing, but its shared part is smaller than the code of the two languages. The owner chose the direct repairs. The index stays a proposal for the time when a second user of the lookup is ready.

## Step 0a: the comparison

- Draft [pull request 658](https://github.com/zazzcode/zazzles/pull/658) adds `TestCompareApplications`. Three review passes; the third found nothing to change. It was not merged when this record was written.
- Two runs on one commit are equal: 17 applications, 3,561 lines (1,768 records, 1,472 entries, 304 gaps, 17 reports), byte for byte.
- Applications: ThreatByte, dvwa, juice-shop, nodejs-goof, oss-oopssec-store, python-insecure-app, vuln-nextjs, vuln-nextjs-pollution-fixtures, vuln-symfony, vulnerable-node, vulnerable-python-app, vulnerable-typescript-app, vuln-django-play-plus, VCX-nestjs-key, VulnerableApp-php, laravel-vuln-lab, NodeGoat.
- Not in the runs: vulnpy and Damn-Vulnerable-GraphQL-Application (both need the owner's word), capital and pygoat (they are in the census below).

## Step 0b: the trial of step 1a

One lookup in `parse` (`symbols.go`) and one adapter for each language. `calledDefinition` of Python and of JavaScript both ask it.

| | Lines |
|---|---:|
| New, shared (`parse/symbols.go`) | 198 |
| New, Python adapter | 125 |
| New, JavaScript and TypeScript adapter | 84 |
| New, in the two callers | 17 |
| **New, all** | **424** |
| Moved from the old files into the adapters (not counted) | 32: Python 18, JavaScript 14 |
| Old lines removed | 145: Python 80, JavaScript 65 |
| Old lines kept in `unread_calls.go` | 244: Python 107, JavaScript 137 |

Lines are counted as the proposal says: a line of an adapter whose text the old file already held is moved, not new. Comments and blank lines of the shared file are in the 198.

**Differences: none found.**

- Both `TestUnreadCallDefinition` tables pass unchanged (they passed at the first run).
- `TestArchitectureBaseline` passes without a new golden, and so do the `parse`, `langpy`, `langjs`, `pipeline`, `judge` and `cli` packages.
- The comparison on the 17 applications with `ZAZZLES_COMPARE_EQUAL=1`: 0 lines gone, 0 new, 0 reports changed; the files are byte for byte the same.
- The same on the unused application dvpwa (115 lines): no difference.

**Two differences are known from reading the code. No test and no application has them:**

1. Python: `(b).check(name)`, with the module in brackets. The old lookup gave nothing, the trial gives the function.
2. JavaScript: a class with a method that has the name of the class, called as `b.Ledger()`. The old lookup showed that method, the trial shows nothing.

### What the trial says about decision 1

The proposal's rule: take the index when the trial stays within 450 lines, shows no difference, and its shared part is at least as large as the new code of both languages together.

| Condition | Result |
|---|---|
| At most 450 new lines | Yes: 424 |
| No difference | Yes |
| Shared part at least as large as the new code of both languages | **No: 198 shared against 209** (125 + 84) |

**By the rule: the direct repairs.** The margin is small, but the reason behind it is not:

- **What the two lookups share is the walk:** follow one definition, read a member of it, stop at a limit. That is about 120 of the 198 lines.
- **The rest of the shared file serves one language:** a loaded module as a value, a written object and three of the five "can it change" questions are asked by JavaScript only; a module as an answer, its names and the limit of imports in a row by Python only.
- **The counting stays apart,** as the proposal expected. Python follows an assigned value only when it is a construction; JavaScript follows every value. So the adapter decides what is a step, and the shared code only counts.
- **Step 1b needs none of it.** The new forms (declared type, base class, class itself) are Python only in step 1.

What speaks for the index all the same: it changed nothing, it removes 145 lines, and a later consumer (the source slice of pull request 643, the stored-record facts of issue 645) asks one function. It can be built later from this trial without loss.

## Step 0b: the census

Counted by a throwaway test beside the trial, with the lookup of the trial, in files that are no tests or migrations. A count says how often a form stands in the code, not how many weaknesses it hides.

### Python: the forms of step 1

| Form | capital `70c0bfd` | pygoat `2aa4cc1` | vuln-django-play-plus | vulnapp-python | Others | Applications |
|---|---:|---:|---:|---:|---|---:|
| Method on a parameter with a declared type, the class has the method | 26 | 0 | 0 | 0 | 0 | 1 |
| The same, but the method is in no project class (a package base) | 8 | 0 | 0 | 0 | 0 | 1 |
| Method of an object made in the function or once in a module | 1 | 9 | 10 | 0 | 0 | 3 |
| Method called on the class itself, the class has it | 0 | 6 | 0 | 0 | 0 | 1 |
| The same, but the method comes from a package base (`View.as_view()`) | 6 | 0 | 36 | 0 | 0 | 2 |
| Method on a field of `self` that the constructor sets | 4 | 0 | 0 | 0 | 0 | 1 |
| Call of a method with parameters after a bare `*` | 28 | 0 | 0 | 0 | 0 | 1 |
| Call of a plain function with parameters after a bare `*` | 26 | 0 | 0 | 0 | 0 | 1 |
| Import of everything from a project module | 0 | 1 | 0 | 0 | 0 | 1 |
| Names that only that import gives | 0 | 9: 8 functions, 1 class | 0 | 0 | 0 | 1 |
| Read of a constant text from another project file | 27 | 0 | 0 | 12 | python-insecure-app 2 | 3 |

Others: ThreatByte, python-insecure-app, vulnerable-python-app, vulnerable-flask-app.

**Against the gate** ("each form occurs in at least two applications outside tests, or costs a route"):

| Form | Two applications | Costs a route | Gate |
|---|---|---|---|
| Method on a typed parameter, with the bare `*` | No, capital only | Yes: the operations in its repositories have no route | Passes by the second clause |
| Method of an object made in the code | Yes, three | | Passes |
| Method called on the class itself | Yes: pygoat, and the unused application dvpwa | Yes, in dvpwa: 10 SQL operations have no route | Passes |
| Field of `self` | No, capital only | Not shown | Not in step 1, as planned |
| Import of everything | No, pygoat only | Yes: the 9 handlers of `challenge/urls.py` | Passes by the second clause |
| Constant from another file | Yes, three | | Passes. The count is an upper limit: most of these texts are messages, not paths |

**The four counts of "Seen in" of the proposal:**

| Proposal | Counted here |
|---|---|
| capital: 26 calls of repository methods on typed parameters | 26 |
| capital: 24 of the 26 go to a method with a bare `*` | 28 calls of any method with a bare `*`; they are not split by the form of the object here |
| pygoat: 9 of 9 routes of `challenge/urls.py` through a star import | 9 names that only the star import gives |
| Damn-Vulnerable-GraphQL-Application: 1 record with a constant from another file | Not counted: the application needs the owner's word |

### What every call refers to, by language and reason

The lookup of the trial, asked for the callee of every call. Most calls go to a package or the language, so "not defined" is the normal answer.

| Language | Applications | Calls | Function or method of the project | Not defined | Form not read | Can change | Several definitions | File not read |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Python | 8 | 6,679 | 584, and 166 constructions of a project class | 3,909 | 1,529 | 236 | 169 | 0 |
| JavaScript | 7 | 9,229 | 891 | 1,930 | 2,565 | 2,770 | 15 | 0 |
| TypeScript | 4 | 16,801 | 1,906 | 7,267 | 6,167 | 954 | 6 | 501 |

- "Can change" in JavaScript is mostly juice-shop: 2,463 calls in files that write to their objects.
- "File not read" is juice-shop: files with a syntax error for the reader.
- No call hit the limit of steps.

### The unused application (decision 7)

**dvpwa**, [anxolerd/dvpwa](https://github.com/anxolerd/dvpwa) at `4a8f4a4`, named by the owner on 2026-12-25. Nobody had read or scanned it. On 2026-12-21 it was a candidate for another test and was rejected unread, because the scanner knows its web framework by name; that does not matter for how names are written. It has 21 Python files and 219 calls outside tests. It is not in the [sample list](../project/vulnerable-sample-apps.md).

| Form of step 1 | dvpwa |
|---|---:|
| Method called on the class itself, the class has it | **25** |
| Every other form of the table above | 0 |

- **16 of the 25 are in the handlers** (`sqli/views.py`), one is in the function that finds the signed-in user, and 8 are a class method that builds an object from a row. The handlers import each class by name and call a static method on it: `await Student.create(conn, data['name'])`. This is acceptance case 3 of the proposal.
- **What `stage` records:** 34 records and 29 entries. All 10 SQL operations of the five classes are recorded under `function Student.create` and the like, none under a route, and so without the request value. 9 are Review and 1 is Poor practice. The 12 routes themselves have only page and redirect records.
- **So the form costs routes in code that we did not choose.** With step 1b, each of the 10 operations would get a second record under the routes that call it.
- The declared types in dvpwa are of the driver (`conn: Connection`), not of project classes, so "parameter with a declared type" does not occur. That form is still seen in capital only.

## Decisions of the owner, 2026-12-25

The numbers are those of the [table in the proposal](../proposals/shared-symbol-index.md#decisions-for-the-owner).

| # | Decision | Answer |
|---:|---|---|
| 7 | An unused Python application for step 0 | dvpwa |
| 1 | Index or direct repairs | **Direct repairs.** The index is not built now |
| 8 | This adapter before the other steps of Language Adapters | Not needed: no adapter is built |
| 2 | New following before the work budget and the second walk of the parity plan | **Yes,** under the one rule for new following |

Decisions 9 and 5 (two records or one; whether a sure constant may take a gap away) were open when this record was written.

**Open with the owner:** how the direct repairs fit the reorganization of the language code in draft pull request 635 and its stack. Three open pull requests change Python files that the repairs change too: 635 (`unread_calls.go`), 640 (`calls.go`, `flow.go`) and 643 (`modules.go`, `general_entries.go`).

## Not done

- Damn-Vulnerable-GraphQL-Application and vulnpy were not read or counted.
- dvpwa has no judged run. Whether its known SQL weakness is Confirmed after step 1b is not known.
- No paid request.
