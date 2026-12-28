# Java: a test whose answer the source fixes has one branch

## Outcome

The value walk knows which local names the source fixes: declared with a constant and never assigned again, so the
value is the same on every run, worked out with the rules of the Java language alone. A test of an `if`, a `?:` or a
`switch` with a fixed answer has one branch, and the walk follows only that one. The test of a loop is never settled. A request value that only the other branch would pass on does not
arrive, and no record is made, exactly as today when a name is set to a literal after it held an input.

Wherever a value is not fixed, both branches are walked as today. Two statements are walked more exactly than before:
a `switch` with a label, and `assert` ([Decision 4](#decisions)).

It follows from the measurement that step 5 of the [Java MVP order](../../project/scan-language-foundation.md#java-mvp-order-and-finish-line) asks for.
It builds on [servlets as entries](java-servlet-entries.md) (merged, PR 824).

## Contents

- [Why](#why)
- [Required reading](#required-reading)
- [The five questions](#the-five-questions)
- [Decisions](#decisions)
- [Every language](#every-language)
- [Scope and files](#scope-and-files)
- [Acceptance](#acceptance)
- [Result](#result)
- [Stated limits](#stated-limits)
- [What must not be claimed](#what-must-not-be-claimed)
- [Halt conditions](#halt-conditions)
- [Owner decisions](#owner-decisions)
- [Review](#review)
- [Change log](#change-log)

## Why

On BenchmarkJava-test, category `sqli`, 97 of 232 safe test cases get a record, and a judged run confirmed 81 of
them. All 81 are safe only through code whose result is fixed in the source. The decision model answers from
the probabilities of closed choices and writes nothing, so it does not do the arithmetic; a changed wording was
measured and left 75 of 81 confirmed. [What we tried](../../learnings/tried-and-dropped.md) says the same
twice: facts as text in a request move other answers, and for a branch that has ended, "the scanner decides it
from the code. Only what it cannot decide is asked."

**A finding that changes the plan.** The three shapes sit in two places. In 56 of the 97 cases the code is in
the handler. In 41 it is in a method of a nested class, `new Test().doSomething(request, param)`, which the walk
does not enter: the record exists there because a call that is not read keeps the inputs of its arguments.
So fixed values alone cannot reach those 41, whatever the rule is.

| Safe cases with a record, base | In the handler | In a nested class | Confirmed by the model |
|---|---:|---:|---:|
| Arithmetic test (`if` and `?:`) | 40 | 15 | 49 |
| `switch` on `"ABC".charAt(n)` | 16 | 6 | 21 |
| List: add, remove, get by index | 0 | 11 | 11 |
| Map: put and get by key | 0 | 9 | 0 |

Measured offline with a throwaway prototype of the design investigation (built with Go's `-overlay`, no source file changed), same sample commit, one binary with switches. The numbers are evidence for the decisions; the implementation reports its own:

| Built | Weak with a record (272) | Weak lost | Safe with a record (232) | Of the 81 confirmed, still recorded | SQL records | Tests |
|---|---:|---:|---:|---:|---:|---|
| Base `006f87622` | 196 | | 97 | 81 | 1,064 | pass |
| **A: fixed values** | 196 | 0 | 57 | 47 | 916 | pass |
| **A with methods of a fixed string** | 196 | 0 | 41 | 32 | 856 | pass |
| A, then C: enter `new T().m()` | 178 | **18** | 0 | 0 | 640 | pass |
| A, then B and C | 225 | 0 | 46 | 11 | 961 | 5 existing tests fail |

B is "a call that is not read also changes its receiver", the row that
[the servlet contract](java-servlet-entries.md#stated-limits) already names. The 18
weak cases that C alone loses are all lists and maps inside the nested method; today they have a record only
because the method is not entered. With B they come back, with 29 more weak cases that have no record today,
and so do 46 safe cases, all of them lists (29) and maps (17).

**This contract is step A.** B and C are the next two contracts, in that order. Their numbers are here so that
the whole way is visible; their prototypes are rough (see [limits](#stated-limits)).

No sink of a weak case is lost in A, counted per call and not per file. No case of another
category gets an SQL record. WebGoat-test and VulnerableApp-test give byte-identical reports in A and in A
with C; the prototype did not write the note of Decision 11. The rule does fire in real code: WebGoat-test has one settled test
(`boolean ipAddressKnown = true; … if (passwordCorrect && ipAddressKnown)`, `challenge1/Assignment1.java:37`),
which changes no record. BenchmarkJava-test has 419 places with a settled test over all its categories.

## Required reading

[Design principles](../../standards/design-principles.md), all of it;
[the value walk](java-value-walk.md), Decisions 2 to 4 and acceptance step 0;
[what was tried and dropped](../../learnings/tried-and-dropped.md), "Finding the weak code" and "Giving the
model more"; the Java Language Specification, sections 5.1 (conversions), 5.6 (numeric promotion), 15.15 to
15.25 (operators) and 15.29 (constant expressions).

## The five questions

1. **Pattern.** A test decides which of two pieces of code runs, and every value in the test is written in the
   source. One of the two never runs.
2. **Rule.** A name has a fixed value when its declaration gives it a constant and nothing in the text of its method
   assigns it. A constant comes from literals through operators whose result the language specification fixes. A test
   with a fixed value keeps one branch. Three cases: an `if` on arithmetic with a local number; a conditional
   expression on the same; a `switch` on a computed character with groups that fall through.
3. **Languages.** The rule has no word of Java in it. What differs is asked of each language in three
   questions: what is the value of this literal; what is the result of this operator on these values; which
   names can this piece of code change. Java answers the third from syntax alone, see Decision 2. The rule
   lives in `scan/internal/langjava`, because the walk it extends lives there and no shared walk exists. No
   shared code is changed, so the change has no language-specific conditional in shared code. The other
   three walks are not changed in this step ([what stays open](#every-language)).
4. **Simplest version.** One field on a value, one function that computes without effects, one set of assigned names
   for a method, one place where a test ends a branch. No order of statements, no test of a loop, no types beyond the declared
   type of a local; no fixed fields, results of calls, `null`, floating point, arrays or objects. Lost: tests that
   depend on those, and on a name that is assigned again.
5. **How it fails**, in three ways. *Not settled when it could be:* both branches are walked, a record stays, as today.
   *Settled wrongly:* a branch that runs is dropped and a weakness can lose its record. That is the worst
   error, so it has its own check: the generated test runs every program for real and fails when a call that
   runs has no record (acceptance step 0). A person sees it too: each settled test leaves a note in the report (Decision 11).
   *Settled rightly, and a record goes all the same:* the branch that cannot run was the only reason why the parent
   build had a record for a value that does arrive, by a way that the walk does not follow, for example in a later round
   of a loop, through a field or as the message of a caught exception ([more examples](#stated-limits), and the list is not
   complete). The same code without that branch has no record in the parent build either. This is accepted: a record kept
   alive through a branch that cannot run is the kind of false record that this step removes.
   The rule reads names and assignments, so it is only as right as the text that it reads: see Decision 2.

## Decisions

1. **A fixed value.** A value in the walk can carry "exactly this constant": a `boolean`, an integral number
   (`byte`, `short`, `char`, `int`, `long`) or a `String`. Only the value that a name holds carries it; a copy
   that an expression reads does not. It needs no rule for a join of two ways: nothing changes the name after its
   declaration, so every way that can read it holds the same value. `try`, `catch`, `finally`, `break`, `continue`
   and loops need none for the same reason.
   - *Gives up:* `float`, `double`, `null`, boxed numbers, enums, arrays, objects. They are not fixed, ever.
     Floating point is left out because its text form and rounding are a second set of rules; nothing
     measured needs it.
2. **Where a name gets one: at its declaration, and nowhere else.** A name is fixed when it is a local variable
   declared with an initializer that `constant` can compute (Decision 3), converted to the declared type, and nothing
   else in the text of its method assigns the name. **Whether a name is assigned is decided from the tokens of Java, not
   from the nesting of the grammar.** The text is the whole body of the method, with the lambdas, local classes and
   anonymous classes in it. The tokens are read once for a file, the assigned names once for a method.
   - *What counts as an assignment.* Parentheses aside, `++` or `--` stands next to the name on either side, or an
     assignment operator follows it: `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `&=`, `|=`, `^=`, `<<=`, `>>=`, `>>>=`. The longest
     operator that fits is taken, as in Java, so `==`, `<=`, `>=` and `!=` are none. A declaration with a value is one too;
     the declaration of the name itself must be the only one. Precedence plays no part.
   - *Why this misses none.* Java has three forms that assign a local variable: `name op= …`, `name++` or `name--`, and
     `++name` or `--name`, each also with parentheses around the name (JLS 15.14, 15.15, 15.26). In each the operator is
     the next token beside the name and the parentheses. A sign or a cast in front, as in `-n++` or `(byte) n++`, does not
     come between them. A local variable has no address, a called method cannot reach it, and a lambda or inner class can
     read it only when nothing assigns it again (JLS 4.12.4, 8.1.3). So without another assignment its value is the one of its
     declaration in every place that can read it (definite assignment, JLS 16), in whatever order the code runs.
   - *Marking more is harmless.* A field `x.n = …`, another `n` in a lambda or a class, a second declaration of `n`, an
     annotation element `n = …`, or `if (n) ++k;` can only leave a value open. Nothing looks at scopes.
   - **The tokens must be those of Java.** No value is fixed in a file unless the comments and the string, text block and
     character literals that the lexical rules of Java find in the raw text (JLS 3.4, 3.7, 3.10.4 to 3.10.7) stand at
     exactly the places where the syntax tree has its comments and literals. Then code is code in both, and the ends of
     methods, jumps and calls are where Java has them. A line end of two characters (CRLF) is no difference. When a
     comment or literal does not end, or has an escape that Java does not know, nothing is fixed.
     - *The one named check that stays:* a file with a backslash followed by `u`. Java turns such an escape into its
       character before it reads anything else, and the reader does not translate it: `// \u000a n = 5;` is an assignment.
     - *Why a comparison and not a list.* The same problem came in three forms, each found after the one before was
       closed by name: the Unicode escape, a carriage return without a line feed that ends a `//` comment (review pass 4),
       and a comment that the grammar opens inside a text block (review pass 5). By the stop rule the cause is asked for.
     - *What was dropped before it was built.* The lead first proposed to count: every place where the word of the name
       stands in the file must be an identifier of the tree. It does not hold, because the text around the name can differ.
       A text block and a comment can bring the two readings out of step, so that the grammar takes the inside of a text
       block for code. All forms ran on Java 25 and reached the sink:

       | What the grammar makes of `n = 9` | Parent build | Every word an identifier | Also inside the method | Comparison |
       |---|---:|---:|---:|---:|
       | a declaration, `int n = 9` | 1 | **0** | **0** | 1 |
       | a field, `port.n = 9` | 1 | **0** | **0** | 1 |
       | an assignment in another method | 1 | **0** | 1 | 1 |
       | the same through a lone carriage return, without the check of that time | 1 | **0** | 1 | 1 |

     - *Cost:* none measured on the three samples. In copies of their 3,715 Java files only the two with a Unicode escape differ.
   - **How the precedence form was found.** Until now the target of `++` was read from the nesting of the grammar, which
     reads `-n++` as `(-n)++` and `(byte) n++` as `((byte) n)++`. The assignment was not seen, and a branch that runs was
     dropped. The implementer found it between review passes 5 and 6, by comparing the syntax tree of the grammar with
     Java's own. It was in the pull request since the first build and is a rock by the sizing of the passes before: six forms
     (a cast, a cast in an index, `-`, `+`, `~`, a cast of a `char` before a `switch`) with one record in the parent build, none
     here, and the call ran on Java 25.
     - *Measured once, not a repeatable test:* 15,751 files that Java parses (3,715 of the samples, 79 of hand-made forms,
       11,957 random ones); 14,834 could be compared. Java has 89,652 assignments of a plain name in them. The nesting missed
       136, the tokens miss none. The tokens mark 989 places more: 705 names behind a dot, 261 words such as `return` or
       `yield` in front of `++n`, 22 in parentheses in front of `++`, 1 array. The scratch is `two-trees/` under the
       ignored records of this work.
   - The declared type is one of the eight above, written as the keyword, `String` or `java.lang.String`. `var`,
     `Object`, `Integer`, `CharSequence` and an array give none. The declaration converts as Java does
     (`byte b = (byte) 200` is -56).
   - A parameter is never fixed, in the handler or in an entered method. A method is also reached by calls that the
     walk does not enter (past the depth limit, through another object, a method reference, a recursion past the
     limit), and the record of a call inside it is made only while both branches are walked.
   - A pattern variable, a `catch` parameter, a lambda parameter, the variable of an enhanced `for`, a resource,
     a field and a local declared without a value are never fixed.
   - *Gives up:* a name that is assigned again, also when every way gives it the same value; `int n; n = 3;`; a name that
     is declared with a value twice in one method, as in two blocks.
   - *Gives up:* the result of a call is never fixed, also of an entered method (`int n = limit();`). Adding it
     needs the rule that an overridable method gives none. It is the first form to add, and it is not needed
     for anything measured.
3. **One function computes, and it changes nothing.** `constant(expression)` gives the value of a literal, of a
   name that is fixed, of a parenthesis, of a cast to one of the eight types, and of the unary, arithmetic,
   shift, relational, equality, bitwise, logical and conditional operators on such values. This is the set of
   JLS 15.29, taken whole, without floating point. An expression with an effect (assignment, `++`, a call), a
   field or anything else has no value. Because it has no effect, the walk can ask it anywhere without
   changing what the walk does.
   - Numbers follow the specification: operands are `int` unless one is `long`; results wrap; a shift count is
     cut to five or six bits; `/` and `%` by zero give no value; `Integer.MIN_VALUE / -1` wraps.
   - `&&` and `||` are settled by the left side alone when it decides.
   - Two strings are never compared with `==` or `!=`: that asks whether they are one object, which
     no value tells. `+` on strings is settled, with the text form that the language gives
     `int`, `long`, `char` and `boolean`.
   - **A fixed string has a length bound:** the one that the walk has for the text of any value (`maxTextBytes`, 4,000
     bytes). A literal or a sum above it has no value, so the name is not fixed and the test stays open. The lengths
     are added before the text is joined, because `String b = a + a;` doubles, line after line. No other operation makes
     a value grow: every number stays in 64 bits.
   - A text block and a literal, character or string, with a character outside the 16 bits give no value.
     A Unicode escape never reaches `constant`, by Decision 2.
   - A comparison that is only stored (`boolean b = n > 5;`) decides no branch and gets no note of
     Decision 11. A later `if (b)` does.
   - *Gives up:* `int j = i++;` is not fixed, because the right side has an effect; neither is `i`, by Decision 2.
4. **A test with a fixed answer ends the other state.** The walk already evaluates every test in one function,
   which returns the state when it is true and the state when it is false, and every reader of those states
   already skips a state that has ended (a `return` ends one today). So the whole rule is: at a leaf of a
   test, when `constant` gives `true`, the false state is ended, and the reverse. `if`, `?:`, `&&`, `||` and `!`
   follow without a line of their own. The test of a loop is left out (Decision 6). One repair comes with it: a conditional
   expression joins only the arms that can run.
   - *No way may be lost.* A settled test drops code, so the walk must know every other way to that code. This is a
     promise about code that runs: a call that runs is walked, and a value that arrives there by a way that the walk
     follows is in its record. It is no promise that each record of the parent build stays. When a value arrives only
     by a way that the walk does not follow, a record that stood on the dropped branch goes ([question 5](#the-five-questions)).
     Two statements hid a way. A `switch` with a label was skipped whole; now the statement behind a label is walked like any
     statement, so the walk sees its `break`, `continue`, `return` and `yield`, and the calls and inputs in it. An
     `assert` was walked as if it always ran; what follows it is now the join of not running, a true test, and a
     false test with its message. Both keep the gap `java_statement_unread`.
   - *Why `assert` belongs here.* `assert ok() : fail();`, where `fail` throws behind a settled test, would end every
     way, although assertions are off by default. The parent build has a record for the call after it.
5. **`switch`.** When the selector is fixed, a group is entered directly only if one of its labels has the same
   value or is not fixed (an enum name, a pattern, a guard). Java allows a value in one label only
   (JLS 14.11.1). When no label is equal, the default arm stays open, and so does the way past a `switch`
   without a default arm. A group that is not entered directly is still walked when the group above falls
   through into it.
   - A label that is not fixed stays open also beside an equal label. Java 25 compiles
     `case CharSequence t when t.length() > 0 -> 1; case "x" -> 2;` and gives 1 for `"x"`: a guarded pattern
     above the equal label takes the value first. Checked in the container of acceptance step 2.
   - The note of Decision 11 is written only when the `switch` closes a way.
6. **The test of a loop is never settled**, in `while`, `do` and `for` alike, and no part of it that `&&`, `||` or `!`
   joins. The walk goes through a loop once, and the two states behind the test stand for every round. They are not the
   two branches of one test. In `String q = "x"; do { if (stop()) break; q = a; } while (true); sink(q);` the state
   "the test is false" is the one that carries `q = a` to the `break` of the next round.
   - Tests of `if`, `?:` and `switch` stay settled, also inside a loop and in a `?:` that stands in the test of a
     loop. Their names never change, so the answer is the same in every round.
   - A name that a loop assigns is never fixed, by Decision 2. No other rule for loops is needed.
   - *Gives up:* code behind `while (true)` without a way out is walked, and so is the body of `while (false)`. Both are
     walked as in the parent build.
7. **A call on a fixed string is not settled in this step.** `"ABC".charAt(2)` has no value, so a `switch` on it keeps
   every group, as today. Settling it needs a list of methods of `java.lang.String` whose result the documentation fixes
   from the characters alone (`length`, `isEmpty`, `charAt`, `equals`, `startsWith`, `endsWith`, `contains`, `concat`,
   `substring`). The list is bounded by one final class, but it is a list, and a wrong row loses a weakness. Measured in
   the prototype it is worth 16 more safe cases here. The owner decides it after this step is measured.
   - Static methods (`Integer.parseInt`, `Math.max`, `String.valueOf`) are out for a second reason: `Integer` is a name
     that a file can give to its own class, so they would need name resolution.
8. **Collections are not in this rule.** Exact tracking of a list or map needs three things that fixed values
   do not: which class `new ArrayList<>()` is (name resolution), what each method of each collection class
   does (a model of `java.util`: `add`, `remove(int)` against `remove(Object)`, `set`, `addAll`,
   `Arrays.asList`, iterators), and proof that no other name or call holds the object. The first is fragile,
   the second is a list of library behavior that each review would extend, the third is alias analysis that
   the walk does not have. It is a different kind of rule: the language fixes `7 * 42`, a library fixes
   `list.remove(0)`.
   - So: **leave the list shape to the model, and say so.** In the judged run the model did not confirm the 9
     safe map cases (the key is readable text) and confirmed all 11 list cases (the index needs counting).
     After B and C, lists are the 29 safe cases that would remain to be confirmed wrongly, by projection.
   - What comes first for collections is recall, not precision: today `list.add(param)` loses the input, and
     29 weak cases have no record at all. That is step B.
9. **Where the fact is used: in the walk, and the record is not made.** Three ways were compared.

   | Way | A wrong fact | The saved report | Cost |
   |---|---|---|---|
   | (a) Send the fact to the model beside the question | The model follows it, so the weakness is as lost, after a paid call | Record with the model's status | One paid call for each; "facts as text" moved other answers in every earlier test, and only a paid test would show it |
   | (b) Keep the record and mark "this branch cannot run" | Visible on the record | Needs a status for a record that nothing reaches, a new saved field and a rule in both readers; the walk must follow dead branches and carry "arrives only through one" on each input | Every join gets a second meaning |
   | **(c) The value does not arrive** | The record is missing; seen only by the generated test, or by a list of settled tests | No new shape | Four small changes in the walk |

   The owner chose (c) on 2026-12-27. It is what the walk does today for `bar = "x";` after `bar = param;`. It claims nothing as safe: there is
   no record, and [a missing record never means safe](java-value-walk.md#what-must-not-be-claimed).
   It concludes only from code that it read and computed by the language's own rule. Kept records need no
   fact either: of the 111 weak cases of these four shapes with a record the model confirmed 107 without one.
10. **Cost.** `constant` spends the work of the file like every other step. It runs once for each
    declaration and each leaf of the test of a branch. The length bound of Decision 3 keeps each result small. The set of assigned names is made once for a method. BenchmarkJava-test: 3.8 to 4.8 s base, 4.4 to 5.5 s with A, three runs
    each on a loaded machine; the report shrinks from 61 MB to 54 MB.

11. **A settled test leaves a note.** For each test that the walk settles, the report gets one gap `java_branch_not_walked`
    at the test, once for a place: "Java test has a fixed answer in the source. The branch that cannot run is not walked."
    With Decision 2 the answer is the same on every way to the test, so the plain wording is true.
    For a `switch` it stands at the selector. It is a gap in the plain sense: code that was not walked. It goes into the
    report's list `gaps`, as `java_call_unread` does for a call that is not entered, and adds no field and no reader rule.
    It is not among the limits of any record: the record of the dropped branch does not exist, and a record of the
    branch that runs is as complete as before. So no status, confidence or recommendation changes through the note.
    - The test of a loop gets no note, also `while (true)`: it is never settled, and nothing behind it is left out.
    - *Why:* without it a wrongly dropped branch is visible only to tests. With it a person who misses a finding can
      see that the scanner skipped code at that line, and why.
    - *Cost:* BenchmarkJava-test gets 419 notes, one for each place; WebGoat-test one; VulnerableApp-test none.

## Every language

One rule for every language is met in the wording and not yet in the results: after this step the same
arithmetic test gives no record in Java and a record in JavaScript, Python and PHP. The owner approved the Java-first
step on 2026-12-27; the same rule for the other three walks is later work, and this page is its starting point. What each walk would have to answer, and why it is not a copy:

| Question | Java | JavaScript | Python | PHP |
|---|---|---|---|---|
| Value of a literal and result of an operator | JLS, integers that wrap | One number type, a double; `==` converts | Integers without a limit; `/` gives a float | Type juggling; `==` converts |
| What can change a local name | Declaration, assignment, `++` in the method text | Also an assignment in any nested function, at any later time; `eval` and `with` | Also `nonlocal` in a nested function; `exec` | Also `&$x`, `$$name`, `extract`, `global`, `eval` |
| So a name is never fixed when | (no case) | A nested function assigns it; the function uses `eval` or `with` | A nested function declares it `nonlocal` | It is taken by reference; the function uses a variable variable, `extract` or `eval` |

The set of assigned names and the ended state are the same idea in each walk. They are not shared code today
because there is no shared walk. Not looked at: whether the other three walks have a generated test.

The difference in results is a deferred capability under
[the rule for a language-specific difference](../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles):

| Point | Record |
|---|---|
| Scope | A request value behind a test with a fixed answer: no record in Java, a record in JavaScript, Python and PHP |
| Who sees it | A reader of the report, the decision model (one request less in Java) and the Remediation Framework (one item less) |
| Evidence | The measured numbers of [Why](#why) and of acceptance step 4 |
| Reason | The Java MVP is measured on a benchmark whose safe cases need it; each other walk needs the answers of the table above first |
| Owner decision | 2026-12-27, "Yes, build it", Java first |
| Ends when | The same rule is specified for the other three walks, or the owner drops it for them |


## Scope and files

One pull request, branch `scan-java-fixed-values`, base `stage` (PR 824, on which it builds, has
merged). Estimated 16 to 18 files. The prototype of A is one new file of about 500 lines (with its measuring switches) and
about 80 changed lines in six. The diff stays inside `scan/internal/langjava/`, `docs/scan/`, `.zazz/specifications/` and
`.zazz/project/`.

| Action | Files | What |
|---|---|---|
| Add | `scan/internal/langjava/flow_fixed.go`, `flow_fixed_test.go`, `constant_results_test.go` | Decisions 1, 2, 3, 5 and 11; the tables of acceptance steps 1 and 2 |
| Add | `scan/internal/langjava/flow_text.go`, `flow_text_test.go` | The tokens of Decision 2: the comparison of the readings and the assigned names |
| Add | `scan/internal/langjava/testdata/java-text/JavaText.java`, `texts.tsv`, `assignments.tsv` | The program of the second part of acceptance step 2 and what it printed |
| Add | `scan/internal/langjava/testdata/constant-results/ConstantResults.java`, `results.tsv` | The program of acceptance step 2 and what it printed |
| Edit | `source.go`, `values.go`, `flow.go`, `flow_expressions.go`, `flow_loops.go`, `flow_switch.go`, `flow_scopes.go` | The field; declarations; labels and `assert`; the leaf of a test; the test of a loop; the groups |
| Edit | `flow_generator_test.go`, `flow_generator_statements_test.go`, `flow_writer_test.go`, `flow_interpreter_test.go`, `flow_generated_test.go` | Acceptance step 0 |
| Edit | `docs/scan/detection-capabilities/sql-injection.md`, `docs/scan/analysis/database-injection.md`, `.zazz/specifications/spec-index.md`, `.zazz/project/scan-language-foundation.md`, `.zazz/specifications/scan/java-servlet-entries.md` (its limits table) | What is settled and what is not; the new gap; the score |

Out of scope: steps B and C; methods of a fixed string; fields and `static final` constants; results of calls;
collections; the other languages; the questions to the decision model; any saved field or reader rule.

## Acceptance

0. **Generated programs.** `TestJavaValueWalkGenerated` gets numbers. The prototype does this; 200,000 programs
   pass, with 138,947 tests that the walk has to settle.
   - **It generates in addition:** two `int` variables in each method; `=`, `+=`, `-=`, `*=`, `++`, `--` on them
     anywhere, also in loops and `try`; number expressions with `+ - * / % & | ^ << >> >>>`, literals up to
     `2147483647`, a character literal and an unknown number; comparisons as tests, alone and inside `&&`, `||`,
     `!`, `?:`, loop heads; a `switch` on a number with falling groups and a default arm.
   - **The interpreter computes** with 32-bit numbers of its own and takes the branch that really runs. It is
     written apart from `constant`.
   - **The witness.** Every method has one parameter that nothing assigns, and every marked call passes it
     last. So a call has a record with the witness exactly when the walk reaches it.
   - **Pass condition, added to today's:** (1) a call that runs in any run, in any round, has a record that
     names the witness; only a `work_limit` on the call excuses it. This is the check for a branch that was
     dropped and can run. (2) A test whose numbers are literals and variables that are declared once and
     never assigned must be settled: a record without a limit names no input that cannot arrive. For every
     other test the interpreter also tries the answer that the test does not have, and what arrives then is
     allowed in a record and not required. (3) The test of a loop can have either answer in every round, also when the
     source fixes it. What arrives in one round with either answer must be in the record, because the one walk
     stands for every round. The interpreter runs up to three rounds.
   - **What it excuses:** a record with the gap `java_loop_unresolved` may lack an input that arrives only in a later
     round, as before this step. So the test does not see an input that the parent build recorded through a branch that
     cannot run ([stated limits](#stated-limits)). A call without any input in its record cannot occur here, because
     of the witness.
   - **It also generates:** `assert` with an assignment, run with assertions on and off; loops, blocks and `switch`
     statements with a label, and jumps to them from inside, also from a `switch` with a label; a marked call behind a
     test on numbers in the update of a `for`; a method that calls itself with a number that counts; `++` and `--`
     behind a sign or a cast, in 5,850 of 20,000 programs.
   - **Each of these broken rules makes it fail** (20,000 programs): assignments read from the nesting of the grammar, 37
     programs; `++` in front of a name not seen, 12; the test of a loop is settled, 136; no
     folding at all, 1,410; a name that is assigned still counts as fixed, 99; `>` computed as `>=`, 120; a closed default
     arm, 3,163; a closed way past a `switch`, 240; `int` that does not wrap, 58; a shift count that is not cut, 74; a
     `switch` with a label skipped, 1,454; `assert` that always runs, 21; parameters fixed from arguments, 331; the
     declarations of a group that is not entered lost, 35; the wrong state ended, 2,769. The counts from the loop on are of
     review pass 3.
   - **It does not generate, and step 1 holds these:** `long`, `byte`, `short`, `char` variables; strings as fixed
     values and two strings compared with `==`; lambdas; a label of a `switch` that is not fixed beside an equal one;
     Unicode escapes, comments, text blocks and carriage returns; a comparison that is only stored; the statement text of an arm that cannot run.
1. **Table.** `TestJavaFixedValues`, one small handler per row, asserting record or no record. The prototype
   gave the stated result for 22 of 23 hand-made servlets, which are untracked and are rewritten as this
   table; the one other is `int j = i++;` of Decision 3, where the record stays:
   - *Record stays:* `"x".equals("x")` and `"ABC".charAt(2)` as a test or selector (Decision 7); every name that is
     assigned again: in a `try`, a `catch`, a `finally`, a loop, a branch, a lambda, a head or update of a `for`, by
     `++` or a compound assignment, also to the same value; a local declared without a value; `2147483647 + 1 > 0`;
     division by zero; `a == b` on two strings; `(byte) 200 > 0`; a `switch` that falls from the equal label into the
     group with the input; a `switch` without default and without an equal label; two boxed `Integer`; a field in the
     test; a Unicode escape in a comment, a string or a character of the file; a guarded pattern above the equal label
     of a `switch`; the input in the arm of `?:` that runs.
   - *Record stays, the forms of review passes 1 and 2:* a fixed argument of an entered method, also in a recursion with
     a counter, past the depth limit, through `C.this`, a static name, `new C()`, an anonymous or local class and a
     method reference; an assignment in an `assert`, in its message, in a `switch` with a label, in the qualifier of
     `x.new Inner()` and in a string template; an `assert` whose test or message always throws; a jump out of a
     `switch` with a label to an outer block or loop, and a `return` or `yield` in it; a test in the update of a `for`
     after a change in the body.
   - *Record stays, the forms of review pass 3:* a value that a later round carries out of a loop whose test is always
     true, by `break`, by a label, by `yield`, by `continue` of an outer loop, out of a `switch` or a `try`, and as the
     result of a method, for `do`, `while` and `for`; the body of `while (false)`; code behind `while (true)`; a fixed
     part of a longer loop test; a string above the length bound (`TestJavaFixedValuesStringBound`, also with 24 names
     that each double the one before).
   - *Record stays, the forms of review passes 4 and 5 and of the search after them:* `++` and `--` behind a sign, a cast
     or both, in an index, a sum, a lambda and before a `switch`; a carriage return that ends a `//` comment; an assignment
     or a jump between two text blocks that the grammar takes for one comment; an assignment that the grammar takes for a
     declaration, for a field, or for one in another method, by text blocks or by a carriage return.
   - *Settled all the same:* a name in a comment, a javadoc or a string; the name of a label, a method or a part of a longer
     name; a carriage return between statements or in a block comment; CRLF line ends; signs and comparisons beside the name.
   - *Record stays, and it is only a cost:* a field of the same name that is assigned, a second declaration of the name,
     and `if (n) ++k;`.
   - *No record inside a loop:* the branch of an `if`, a `?:` or a `switch` that cannot run, in each kind of loop, and
     in a `?:` in the test of a loop.
   - *No record:* the same sum as `long`; a computed `char`; a default arm that is not selected;
     `i > 5 && (bar = param) != null` with `i = 1`; `1 << 33 == 2`; a lambda that reads a fixed name; the arm of `?:`
     that cannot run; a test in the update of a `for` on a number that nothing assigns.
   - *No record, a stated limit held as it is:* a value of a later round of a loop, and a value in a field, beside a
     branch that cannot run and passes the same input on. Each has the note, and each stands beside the same code
     without that branch, which has no record either.
   - *No record and no note:* an escape inside a name, as in `s\u0069ze = 9;`. The grammar does not read it, the
     file gets `java_syntax_error` and is not walked, as before this work (`TestJavaFixedValuesEscapedName`).
   - Each row also with other names and, where it applies, as `if`, `?:` and `switch`. As the test of a loop each row keeps its record.
   - Each row that is settled has exactly one `java_branch_not_walked` at its test; each row that is not has none.
     No record of any row has that kind among its limits.
2. **The language's results, checked against Java.** A file of operands and results for every operator of Decision 3, with
   overflow, shifts by negative and large counts, narrowing casts, `char` arithmetic, `long` beside `int`, and string
   concatenation with characters outside ASCII. Rows that declare `x` check the conversion to the declared type. A small Java program makes it once on a real JDK, and it is saved as test
   data with the program beside it; `TestJavaConstantResults` compares `constant` with every row. The tests need no Java
   afterwards, and CI is unaffected.
   - **How it is made** (owner's word, 2026-12-27: use the Docker container): the image `maven:3.9.12-eclipse-temurin-25`
     that is already on the owner's machine (Temurin OpenJDK 25.0.2), run with `--network none` and only a scratch folder
     mounted. No image is pulled and nothing is installed. The language defines these operators alike in every version.
   - The rows are chosen by the program from fixed lists of edge values and all pairs of them, not by the code under test.
   - A row that the grammar does not read is named in the test, and the test fails when that list changes. Today
     it is one row, `0_17`: the grammar takes no underscore directly after the leading zero. A file with such a
     literal is not walked at all, so `constant` is never asked.
   - **The tokens, checked against Java the same way.** `JavaText.java` writes two files with the same image; the command
     stands at its top. `texts.tsv` has 11,955 texts made of comment marks, quotes, backslashes and line ends, with the
     places where the tokenizer of javac has comments and literals. Java refuses some; `TestJavaTextResults` holds the reader to
     the other 7,291. The tokenizer does not tell of a `//` comment that ends with the text, which 433 rows have; nothing can follow it.
     `assignments.tsv` has 5,894 pieces of code, of which javac reads 5,738, with the plain names that the syntax tree of javac assigns, with every
     operator, sign, cast and parenthesis; `TestJavaAssignmentResults` fails when one is missed, or when a name is found that is
     no field, element, declaration or cast in front of `++`.
     - *What this proves:* on these texts the reader has Java's comments, literals and assigned names. *What it does not:* it
       is no proof for every text, it says nothing of texts that Java refuses, and it does not check the syntax tree of the
       grammar, which the comparison in Decision 2 does for each file.
   - **Broken rules on the table** (`TestJavaFixedValues`): assignments read from the nesting, 12 rows fail; no comparison of
     the readings, 9 rows; the escape alone asked for, 5 rows. The other text block rows hold without the comparison,
     because the assignment is already found among the tokens. The comparison is needed for jumps and the ends of methods.
3. **What is checked as not lost.** No sink of a weak case of a sample loses its record (step 4). No probe of review
   passes 1 to 5, and none of the forms of Decision 2, has a record in the parent build and none here. The exception is the one in
   [stated limits](#stated-limits): a record that the parent build had only through a branch that cannot run, for a value
   that arrives by a way that the walk does not follow.
   Every existing test passes unchanged, except the five files of the generator. A report is
   compared with the report of the parent build on the same sample commit. VulnerableApp-test: byte-identical.
   WebGoat-test: identical once the entries of kind `java_branch_not_walked` are taken out of `gaps`; report
   their number and places (prototype: one settled test, `challenge1/Assignment1.java:37`).
4. **Score.** BenchmarkJava-test, category `sqli`: at least 196 weak cases with a record and no sink of a weak
   case lost; report the safe cases by shape and place as in the table above (prototype: 57). No case of another category has an SQL record. Entries unchanged (5,486).
   Report the gaps by kind against the base; fewer `java_call_unread`, `java_loop_unresolved` and `work_limit` are expected
   through records that are no longer made, and `java_branch_not_walked` is new. A record that stays can lose the
   limit `java_sql_text_unread`, when the branch that is no longer walked was the only one with other text.
5. **Readers.** For each sample a saved run passes `--validate-run` and the Agent's `remediate scan-inspect`.
6. **Gates.** `gofmt -l agent scan internal` prints nothing; `go vet ./...`; `go test -count=1 ./...`;
   `go test ./tools/docguard`; `go run ./tools/mdlint -base <parent>`; `go run ./tools/prsize -base <parent>`.

Stay offline. No live call is part of this step.

## Result

Measured offline on the build of this contract against the build of its parent, same sample commits:

| BenchmarkJava-test | Parent | This step |
|---|---:|---:|
| Weak `sqli` cases with a record (272) | 196 | 196 |
| Safe `sqli` cases with a record (232) | 97 | 57 |
| SQL records | 1,064 | 916 |
| Entries | 5,486 | 5,486 |
| `java_branch_not_walked` | 0 | 419 |
| `java_call_unread` | 15,534 | 15,183 |
| `java_loop_unresolved` | 108 | 91 |
| `work_limit` | 26 | 25 |

No sink of a weak case is lost; safe cases lose 79 sinks; no case of another category has an SQL record. 60 records
of weak cases lose the limit `java_sql_text_unread` and change in nothing else. The 57 safe cases that keep a record:
in a nested class 15 arithmetic, 6 `switch`, 11 list and 9 map cases; in the handler 16 `switch` cases on a method
of a fixed string (Decision 7). WebGoat-test: one note, at `challenge1/Assignment1.java:37`, and nothing else
changes. VulnerableApp-test: byte-identical. The generated test passes 200,000 programs with 166,431 tests that
the walk has to settle, 32,191 assertions, 26,820 `switch` statements with a label, 30,088 methods that call themselves,
16,362 calls in an update, 6,095 programs that run a loop with a fixed test, 3,209 of them its second round, and 58,320 with
`++` or `--` behind a sign or a cast. All 12,902 rows of the results file that the grammar reads agree with Java. The rule of
review pass 2 changed no byte of the three reports.

## Stated limits

- **A record can go with a branch that cannot run, although the value arrives by a way that the walk does not follow.**
  Known examples of such ways are a later round of a loop, a field, an element of a collection or an array,
  `StringBuilder.append`, a method that a subclass replaces, the message of a caught exception, a lambda parameter and a
  method of an anonymous class. **The list is not complete.** Where the parent build has a record for such a call, it can be
  only because the branch that cannot run passes the same input on. That record goes:

  ```java
  String where = "id = 0"; boolean raw = false; int n = 0;
  while (n++ < 2) {
    if (raw) { where = a; }                                 // cannot run
    stmt.executeQuery("SELECT * FROM t WHERE " + where);    // round 2 gets a
    where = a;
  }
  ```

  ```java
  boolean direct = false; this.held = a;
  stmt.executeQuery("SELECT * FROM t WHERE " + (direct ? a : this.held));
  ```

  Without the dead branch neither has a record in the parent build. Review pass 4 found it in 15 hand-written probes, 6
  with a loop and 9 with a builder, list, map, array or field, and confirmed four forms on Java 25. In 150,000 generated
  programs 44 call arguments lack an input that the parent build records and that arrives. In the loop forms
  `java_loop_unresolved` goes with the record, so only `java_branch_not_walked` is left, at the test.
- A name that is assigned again is never fixed, also when every way gives it the same value, and also when the
  assignment is to another variable of that name in a lambda or a local class.
- A settled test drops code, so it rests on the walk knowing every way to that code (Decision 4). Every kind of
  statement in the grammar is walked, or runs nothing where it stands (a local class). Parts of an expression that the
  walk does not evaluate, such as the qualifier of `x.new Inner()`, cannot jump, but a call in them has no record, as before.
- The grammar groups code in two more ways that differ from Java, without an error. Both were found by the comparison with
  Java's own tree, and a row of the table holds each. They cannot fix or settle anything wrongly:
  - `(m) - 1 * 2` is read as a cast of `-1` to a type `m`. No name of a type but the eight of Decision 1 gives a value, so the
    expression has none and the test stays open.
  - `case K -> x -> e` is read with the label `K -> x`. Such a label has no value, so the group stays open, and `e` is walked.
- A loop with a fixed test is walked like any loop. The body of `while (false)` is walked, and so is the code behind
  `while (true)` that nothing can reach. A record can stand there although the call never runs.
- A string longer than 4,000 bytes is not fixed, so a test on it stays open.
- **41 of the 97 safe cases are behind a nested class** and stay recorded until step C, which needs step B
  first: alone it loses 18 weak cases.
- Step C in the prototype: `new T(…).m(…)` is entered when exactly one class of the file is named `T` and it is
  a member of the handler's class or a top-level class of the file. The object is of class `T` itself, so no
  subclass stands in. Not checked: a record whose call is inside such a method, against both saved readers.
- Step B in the prototype is crude: it writes a gap at every such call, five existing tests fail
  (`TestJavaCodeUnbound`, `TestJavaDeserializationBinding`, `TestJavaHandlerForms`, `TestJavaRedirectLimit`,
  `TestJavaRedirectBoundary`), and `java_call_unread` grows from 14,206 to 22,003. It shows the direction and
  the numbers, not a design.
- Not fixed, by choice: fields, also `static final` ones; results of calls; `null`; floating point; `var`.
- A test in code that the walk does not reach (a nested class, a lambda body that is not entered) is not settled
  and gets no note.
- The model was not asked anything for this work. "Of the 81 confirmed" counts which of those test cases still
  have a record; how the model judges the remaining ones is not measured.

## What must not be claimed

A missing record does not mean safe. The numbers are for one generated application whose three shapes this
rule was designed against; WebGoat-test has one settled test and VulnerableApp-test none.

## Halt conditions

Stop and ask the owner when: a weak `sqli` case loses its record or a sink; the generated test finds a call that
runs without a record and the cause is not a plain defect of the implementation; a saved reader rejects a run;
a change outside the directories of [Scope and files](#scope-and-files) is needed; a row of the results file
cannot be met without floating point or a type outside Decision 1; a third review pass finds one more form of
a branch that runs and is dropped.

## Owner decisions

2026-12-27: build the rule and make no record behind a branch that cannot run ("Yes, build it"); Java first. Still the
owner's to decide after this step is measured: methods of a fixed string (Decision 7), and the order of steps B and C.

2026-12-28: the owner confirmed the narrower rule of Decision 2. The first approval was "a name has a fixed value when
every way to that place gave it the same value". Since review pass 2 a name that is assigned again is never fixed. It
settles less and never more, and costs nothing on the three samples.

2026-12-28: the owner approved, after review pass 3, "the test of a loop is never settled; a fixed string has a length
bound", and a fourth review pass.

2026-12-28: after review pass 4, "Fix and run pass 5": both findings are fixed, the first one by stating the limit and
not by changing the rule. The fifth review pass exceeds the limit of four by the owner's word.

2026-12-28: after review pass 5, "Build, run pass 6": a general check takes the place of the list of text differences, and a
sixth pass is allowed. The word count that was proposed first was dropped before it was built (table in Decision 2). The lead
chose the comparison of the readings and the reading of assignments from the tokens, and reports both to the owner.

## Review

Review tier: Standard, by the owner, because a wrong fixed value hides a finding. At least two passes, at most four; a fifth and a sixth are allowed by
the owner (2026-12-28). A pass asks: can a branch that runs be dropped (a name that something assigns, a way that the walk does not know,
overflow, conversion, `switch` with falling groups); is each fixed result what Java gives; does everything
outside the stated types stay not fixed; does the generated test fail for each broken rule; are the other
samples unchanged.

## Change log

2026-12-27. Initial contract, from the design investigation (a Fable agent, at the owner's request) and its prototype. The owner
approved building it and dropping the record. The lead left methods of a fixed string out of this step and added the note of
Decision 11.

2026-12-27. Made the tracked contract by the lead (Fable). Added: the handler parameter in Decision 2; where the note of
Decision 11 is saved and that it joins no record; the consequence for the WebGoat-test comparison in acceptance step 3,
which the prototype could not show because it wrote no note; the record of the deferred capability for the other
languages; halt conditions; the results file under `testdata/`.

2026-12-27. After the first build (implementer: Opus). Decision 5: a label that is not fixed stays open beside an equal
label, because Java 25 lets a guarded pattern stand above it (compiled and run in the container). Decision 2: no fixed
value in a file with a Unicode escape, because an escape in a comment can hide an assignment; this replaces the rule
for an escape in a literal. Decision 3: a stored comparison gets no note. Acceptance step 3: five existing rows of
`TestJavaValueWalk` get their note, because Decision 11 has no exception; the step said "unchanged" before the note
existed. Acceptance step 4: a kept record can lose `java_sql_text_unread`.

2026-12-27. After the fix round. The count of settled tests is 419 places, not 923: the prototype's 923 had methods of a
fixed string and nested classes switched on. An escape inside a name is not read by the grammar at all. One row of the
results file, `0_17`, is not read by the grammar and is named in the test. Added the measured result.

2026-12-27. After review pass 1 (two rocks, four pebbles). Decision 2: the walk trusts a fixed value only when it
evaluated every earlier assignment site of the name, one rule in place of the claim that the text is enough; `assert`
may not run; a parameter is never fixed at entry, because calls that are not entered reach the method too. Decision 6:
names of a loop by position. Decision 11: the note says "on a way". Acceptance steps 0 and 1 follow.
The fix added two clauses to Decision 2 that the brief did not have: a site in a `finally` block and a site in a lambda body.
A labeled `switch` stays unread as before this work: it leaves no stale value, and a call inside it has no record.

2026-12-27. After review pass 2 (two rocks of the same kind as in pass 1): the stop rule. No further guard. Decision 2 is a
new and narrower rule: a name is fixed only when its declaration gives it a constant and nothing in the text of its method
assigns it. The account of assignment sites, its clauses for `finally` and lambdas, the rule by position, the loop rule
(Decision 6) and the conversions of assignments are gone. A `switch` with a label is read like any `switch` (Decision 4).
The join after `assert` stays, for the reason in Decision 4. The results file has declarations in place of assignments. The
owner approved "every way to that place gave the same value"; this narrower rule settles less and never more, and its cost
on the samples is none. The owner confirmed it on 2026-12-28.

2026-12-28. After review pass 3 (two rocks, one pebble), with the owner's approval. Decision 6: the test of a loop is never
settled, because the walk goes through a loop once and its two states stand for every round; a `do` that is always true had
lost the value that a later round carries out. Decision 3: a fixed string has the length bound of the walk; before, each
line could double it. Decision 11: no note at the test of a loop, so the five rows of `TestJavaValueWalk` are again what
they were before this work, and `flow_test.go` is not changed. Acceptance steps 0, 1 and 3 and the stated limits follow.

2026-12-28. After review pass 4 (two pebbles), by the owner's decision. Decision 2: a carriage return without a line feed is
treated like a Unicode escape, because Java ends a line there and the grammar does not. Question 5, Decision 4, acceptance
steps 0, 1 and 3 and the stated limits say that a record can go with a branch that cannot run when its value arrives only by
a way that the walk does not follow. The rule for a settled test is unchanged.

2026-12-28. The owner confirmed the narrower rule of Decision 2 and the loop rule of Decision 6. The marks "for the owner
to confirm" are gone. Nothing else changes.

2026-12-28. After review pass 5 (one rock, one pebble), the stop rule, by the owner's decision. Decision 2: whether a name is
assigned is decided from the tokens of Java. The comments and literals of the file must stand where Java has them, which
replaces the check for a carriage return; the check for a Unicode escape stays. The tokens beside a name replace the
target that the grammar gives, which hid `-n++` and `(byte) n++`; the implementer found that form between passes 5 and 6.
Both readings are held to results from Java 25. The stated limit is worded as an open list. Question 5, acceptance steps 0 to 3,
the file table and the stated limits follow.
