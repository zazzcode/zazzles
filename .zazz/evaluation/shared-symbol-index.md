# Shared symbol index: results of step 0

[Proposal](../proposals/shared-symbol-index.md) · 2026-12-25 · Code Scan

This record holds what step 0 of the proposal measured: the comparison of whole applications, a throwaway trial of the index for Python and JavaScript, and a census of the forms that step 1 repairs. It ends with the owner's decisions.

- **Base:** `stage` at `52c4a8bb8`. No model and no key were used.
- **The trial code is not merged.** Its interface is copied into the [proposal](../proposals/shared-symbol-index.md#what-the-trial-built), so that it can be built again.
- **Outcome:** the index works on every test and on 18 applications, whose reports do not differ from `stage`. It is not equal to the old lookups. Seven differences are known: two from reading the code, five from two reviews that wrote their own programs. Two are repaired in the trial, five are listed below, and others may exist. Its shared part is smaller than the code of the two languages. The owner chose the direct repairs. The index stays a proposal for the time when a second user of the lookup is ready.

## Step 0a: the comparison

- Draft [pull request 658](https://github.com/zazzcode/zazzles/pull/658) adds `TestCompareApplications`. Three review passes; the third found nothing to change. On 2026-12-25 it was ready for review and not merged.
- Two runs on one commit are equal: 17 applications, 3,561 lines (1,768 records, 1,472 entries, 304 gaps, 17 reports), byte for byte.
- Applications: ThreatByte, dvwa, juice-shop, nodejs-goof, oss-oopssec-store, python-insecure-app, vuln-nextjs, vuln-nextjs-pollution-fixtures, vuln-symfony, vulnerable-node, vulnerable-python-app, vulnerable-typescript-app, vuln-django-play-plus, VCX-nestjs-key, VulnerableApp-php, laravel-vuln-lab, NodeGoat.
- Not in the runs: vulnpy and Damn-Vulnerable-GraphQL-Application (both need the owner's word), capital and pygoat (they are in the census below).

## Step 0b: the trial of step 1a

One lookup in `parse` (`symbols.go`) and one adapter for each language. `calledDefinition` of Python and of JavaScript both ask it.

| | Lines |
|---|---:|
| New, shared (`parse/symbols.go`) | 186 |
| New, Python adapter | 125 |
| New, JavaScript and TypeScript adapter | 84 |
| New, in the two callers | 17 |
| **New, all** | **412** |
| Moved from the old files into the adapters (not counted) | 32: Python 18, JavaScript 14 |
| Old lines removed | 145: Python 80, JavaScript 65 |
| Old lines kept in `unread_calls.go` | 228: Python 99, JavaScript 129 |

Every count leaves out blank lines and keeps comments. A line of an adapter whose text the old file of that language already held is moved, not new, as the proposal says.

**The first version of the trial lost answers, and no test and no application showed it.** Both `TestUnreadCallDefinition` tables passed at the first run, and the comparison on 18 applications was equal. An independent review then found three defects by writing its own programs:

| Defect of the first version | Example | `stage` | First version |
|---|---|---|---|
| The members that were still to be read were dropped when one import led to another | `from lib import ledger` and `ledger.touch(name)`, where `lib/__init__.py` has `from .b import ledger` | The method | Nothing |
| A declared function at the end of a chain of names cost one more step | 14 names in a row for one JavaScript function | The function | Nothing |
| The limit of imports was checked one import too early | A ninth Python import that gives a module | The module | Nothing (read in the code for the first version; run by the second review on the repaired one) |

The first two are repaired in the trial. The repair of the third did not hold, as a second review showed. Three rows were added to the two tables; they pass on `stage` and on the trial.

**With these repairs, the tests and the applications show no difference:**

- Both `TestUnreadCallDefinition` tables pass, with the three new rows.
- `TestArchitectureBaseline` passed without a new golden, and so did the `parse`, `langpy`, `langjs`, `pipeline`, `judge` and `cli` packages. This was run with the first version; with the repaired one, the three lookup packages were run again.
- The comparison on 18 applications, the 17 above and dvpwa: 3,676 lines, byte for byte the same as on `stage`.
- The Python census below gives the same counts with the first and the repaired version. The census of JavaScript and TypeScript was run with the first version only.

**Five differences are known and not repaired. No test of the repository has them, and no report of the 18 compared applications shows them:**

1. **Python, a module name in brackets:** `(b).check(name)`. `stage` reads the brackets away in one place and not in another, and gives nothing. The trial reads them away everywhere and gives the function.
2. **JavaScript, a member call that reaches a class which has a method with the name of that member,** such as `b.Ledger()` for a class `Ledger` with a method `Ledger`. `stage` takes the last name of the call as the method and shows it. The trial shows nothing, because the call constructs no object.
3. **Python, a ninth import in a row that gives a module,** with a member read from it. `stage` gives the function, the trial gives nothing. This is the third defect above; its repair did not hold.
4. **Python, a method called on the result of a method: a wrong answer.** `Ledger().make().touch(name)`, or `item = ledger.make()` and then `item.touch(name)`, where `make` returns an object of another class. `stage` gives nothing. The trial gives `touch` of `Ledger`, which is code that the call does not run. The walk takes every call for a construction and does not see that the callee is a method.
5. **JavaScript, a method that is taken out of its object and called by a plain name:** `const { touch } = new Ledger()` and `touch(name)`, or `const t = ledger.touch` and `t(name)`. `stage` gives nothing, the trial gives the method.

**What this means:**

- **The tables and the applications are not enough as a gate for the move.** Each of two reviews found differences that both had passed. A real build needs rows of its own: an import behind an import with a member, a chain at each limit and one longer, a call on the result of a call, and a method that is called by another name.
- **The list is not complete.** Equality was shown only for the shapes that someone ran.
- The trial was not repaired again after the second review. It was made to measure lines and to find such differences, and the decision does not depend on them.

### What the trial says about decision 1

The proposal's rule: take the index when the trial stays within 450 lines, shows no difference, and its shared part is at least as large as the new code of both languages together.

| Condition | Result |
|---|---|
| At most 450 new lines | Yes: 412 |
| No difference | **No.** Equal in every test and on 18 applications, but five differences are known, one of them a wrong answer |
| Shared part at least as large as the new code of both languages | **No: 186 shared against 209** (125 + 84) |

**By the rule: the direct repairs.**

- **Most of the shared file is used by both languages:** about 145 of its 186 lines. About 22 serve JavaScript only (a loaded module as a value, a written object, the limit of all steps), and about 19 serve Python only (a module as an answer, its names, the limit of imports in a row). These three numbers are an estimate from reading.
- **Even so it is smaller than the two adapters,** because the counting stays apart, as the proposal expected. Python follows an assigned value only when it is a construction; JavaScript follows every value. So the adapter decides what is a step, and the shared code only counts.
- **Step 1b needs none of it.** The new forms (declared type, base class, class itself) are Python only in step 1.

What speaks for the index all the same: it changed no report of 18 applications, it removes 145 lines, and a later consumer (the source slice of pull request 643, the stored-record facts of issue 645) asks one function. It can be built later from the description in the proposal.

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

The row "object made in the function or once in a module" uses the lookup of the trial, so it can hold calls of difference 4 above. They were not looked at one by one.

**Against the gate** ("each form occurs in at least two applications outside tests, or costs a route"):

| Form | Two applications | Costs a route | Gate |
|---|---|---|---|
| Method on a typed parameter, with the bare `*` | No, capital only | Yes: the operations in its repositories have no route | Passes by the second clause |
| Method of an object made in the code | Yes, three | | Passes |
| Method called on the class itself | Yes: pygoat, and the unused application dvpwa | Yes, in dvpwa: its 10 recorded SQL operations have no route | Passes |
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
| JavaScript | 7 | 8,171 | 891 | 1,930 | 2,565 | 2,770 | 15 | 0 |
| TypeScript | 4 | 16,801 | 1,906 | 7,267 | 6,167 | 954 | 6 | 501 |

- "Can change" in JavaScript is mostly juice-shop: 2,463 calls in files that write to their objects.
- "File not read" is juice-shop: files with a syntax error for the reader.
- 86 of the Python calls are in no column: they are the forms of the table above that the lookup does not resolve (declared type, class itself, field of `self`).
- No call hit the limit of steps.

### The unused application (decision 7)

**dvpwa**, [anxolerd/dvpwa](https://github.com/anxolerd/dvpwa) at `4a8f4a4`, named by the owner on 2026-12-25. Nobody had read or scanned it. On 2026-12-21 it was a candidate for another test and was rejected unread, because the scanner knows its web framework by name; that does not matter for how names are written. It has 21 Python files and 219 calls outside tests. It is not in the [sample list](../project/vulnerable-sample-apps.md).

| Form of step 1 | dvpwa |
|---|---:|
| Method called on the class itself, the class has it | **25** |
| Every other form of the table above | 0 |

- **16 of the 25 are in the handlers** (`sqli/views.py`), one is in the function that finds the signed-in user, and 8 are a class method that builds an object from a row. The handlers import each class by name and call a static method on it: `await Student.create(conn, data['name'])`. This is acceptance case 3 of the proposal.
- **What `stage` records:** 34 records and 29 entries. The five classes have 12 SQL operations. 10 of them are recorded, under `function Student.create` and the like, none under a route, and so without the request value. 9 are Review and 1 is Poor practice. The two in the methods that list rows have no record. The 12 routes themselves have only page and redirect records.
- **So the form costs routes in code that we did not choose.** With step 1b, each of the 10 recorded operations would get a second record under the routes that call it.
- The declared types in dvpwa are of the driver (`conn: Connection`), not of project classes, so "parameter with a declared type" does not occur. That form is still seen in capital only.

## Decisions of the owner, 2026-12-25

The numbers are those of the [table in the proposal](../proposals/shared-symbol-index.md#decisions-for-the-owner).

| # | Decision | Answer |
|---:|---|---|
| 7 | An unused Python application for step 0 | dvpwa |
| 1 | Index or direct repairs | **Direct repairs.** The index is not built now |
| 8 | This adapter before the other steps of Language Adapters | No answer needed. It follows from decision 1: no adapter is built |
| 2 | New following before the work budget and the second walk of the parity plan | **Yes,** under the one rule for new following |

Decisions 9 and 5 (two records or one; whether a sure constant may take a gap away) were open when this record was written.

**Open with the owner:** how the direct repairs fit the reorganization of the language code in draft pull request 635 and its stack. Three open pull requests change Python files that the repairs change too: 635 (`unread_calls.go`), 640 (`calls.go`, `flow.go`) and 643 (`modules.go`, `general_entries.go`).

## Not done

- Damn-Vulnerable-GraphQL-Application and vulnpy were not read or counted.
- dvpwa has no judged run. Whether its known SQL weakness is Confirmed after step 1b is not known.
- No paid request.
