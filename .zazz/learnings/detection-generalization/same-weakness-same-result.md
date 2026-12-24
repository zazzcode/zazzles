# The same weakness, written another way

**Finding (2026-12-23).** Whether Code Scan sees a weakness still depends on how the code is written. In 583 small programs with a real
weakness, 515 have a record (88 %). The main cause: when a language reader cannot follow a value to a dangerous call, it makes no
record of the weakness, and for 56 of the 68 lost programs the report does not say so. Without a record the decision model is never asked.

The owner's direction of the same day: the same weakness, written in another ordinary way, gives the same result, and being right comes
before the cost of calls. Nothing on this page is built or decided, and the work waits in
[issue 605](https://github.com/zazzcode/zazzles/issues/605). Supports [recall first](../../standards/scan-design.md#recall-first-confidence-informs).

## How often it happens

34 pull requests on the language readers, from [231](https://github.com/zazzcode/zazzles/pull/231) on, had an independent review. In 31 the
review found a serious case of the same thing written another ordinary way. One pull request can have several causes.

| Cause | Pull requests | What helps |
|---|---:|---|
| The value is lost, and there is no record | 20 | Record more. A better request cannot help |
| One record hides another | 8 | Keep both |
| A check is trusted because of its shape | 9 | Show the check to the model and ask |
| Harmless code is taken for dangerous | 8 | Ask the model whether this is the operation |

In eight of these series the repeated reviews ended with the same turn: stop listing what is dangerous, list what is known to be safe, and
keep the rest.

## The number

Seven weaknesses, each written in 25 to 30 ordinary ways, in three languages. A free scan of all of them takes seconds.

| | Python | PHP | JavaScript | All |
|---|---:|---:|---:|---:|
| Weak programs with a record | 181 of 203 | 174 of 186 | 160 of 194 | **515 of 583** |
| With the same status as the plain form too | 178 | 165 | 148 | **491** |

A record means a record of that weakness, in a free scan without the model. In 5 of the 515, all of them SQL, it does not know the value from
outside.

Seven forms cause 58 of the 68 losses: a function under a second name, such as `go = os.system` (12, all three languages);
unpacking or renaming (12, PHP and JavaScript); `:=` (7) and `d["k"] = v` (7), both Python; a list filled step by step (7, six of them
JavaScript); a class method that runs the call (7) and a loop (6), both JavaScript. In its language, a form is lost for almost every weakness
at once.

**A record is not yet a question.** The test goes one step further than the count above and looks at the request that the model would get. 494 of
the 583 have a record at the dangerous call whose request holds that call and the value from outside. 68 have no record. For 20 the scanner sends
nothing, because it holds the outcome for fixed. For one the request lacks the code that matters.

## Another tool as a yardstick

OpenGrep 2.2, with short rules written for the same calls, found 571 of the 583. It marked 57 of 180 harmless twins, and
Code Scan has a record for 61, which the model still judges. On 19 sample applications it pointed to 40 places that Code Scan does not trace. Two of them are dangerous calls that we miss, such as
`logger.info(f'search {q}')`. The other way round, Code Scan traced 255 places that OpenGrep did not, partly because the rules were short.
It could be a free check during development. In the product it would be a second engine with its own lists of calls.

## What was proposed

A dangerous call should never end in silence. It would become a record, a question to the model with the whole function, or a counted line in
the report, and a "no" of the model would never mean Protected. Counting comes first and needs no model. The question would follow only if a
paid test of 300 requests passes, with its rule written before. The same test compares it with asking the model which line of a function is the
weak one. On the 19 applications about 920 calls would be open, against 1,581 requests today. In a sample of 60, a value from outside arrives
in 4. No answer of the model to such a question was measured yet.

**The rule of that test, for each of the two questions:** at least 31 of 34 lost programs found, at most 3 of 34 harmless twins marked, at least
18 of 20 weak functions of the sample applications with the right line, at most 2 of 20 safe ones marked, and all but one of 44 repeated
requests answered the same. The programs, and what each should give, are in
[issue 605](https://github.com/zazzcode/zazzles/issues/605).

This is also why the rule for HTML that a function returns was
[stopped](../tried-and-dropped.md#finding-the-weak-code): it is one more rule that recognizes a weakness by its shape.

## How firm it is

- **The programs were chosen by a reader of our code.** 88 % is a yardstick for changes and not the share on real code. On unseen code with pages
  15 of 23 weak places had no record ([pages](../held-back-findings/asking-about-a-page.md)).
- **The pull requests and the samples of 60 and 40 were read by one Opus agent.** Of the 31 it read 26 closely and 5 by their headings. The lead
  repeated the scan of the 583 programs and got the same number.
- **The 920 calls come from a rough list,** and the OpenGrep numbers from one run, with rules by the same agent. Nobody repeated either.
- **Not covered:** functions that no route calls, values that pass through several files, and weaknesses without a dangerous call, such as a missing
  check of the owner.
- **The programs are a test now:** `TestWrittenWays` in `scan/internal/judge`, with the list of what is missing in `testdata/written_ways/gaps.txt`.
