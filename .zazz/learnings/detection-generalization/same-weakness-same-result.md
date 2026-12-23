# The same weakness, written another way

**Finding (2026-12-23).** Whether Code Scan sees a weakness still depends on how the code is written. In 583 small programs with a real
weakness, 515 have a record (88 %). The main cause: when a language reader cannot follow a value to a dangerous call, it makes no record,
and in Python and PHP it does not say so. Without a record the decision model is never asked.

The owner's direction of the same day: the same weakness, written in another ordinary way, gives the same result, and being right comes
before the cost of calls. Nothing on this page is built or decided. Supports [recall first](../../standards/scan-design.md#recall-first-confidence-informs).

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

Seven weaknesses, each written in about 29 ordinary ways, in three languages. A free scan of all of them takes seconds.

| | Python | PHP | JavaScript | All |
|---|---:|---:|---:|---:|
| Weak programs with a record | 181 of 203 | 174 of 186 | 160 of 194 | **515 of 583** |
| With the same status as the plain form too | 178 | 165 | 148 | **491** |

Seven forms cause 58 of the 68 losses: a function under a second name, such as `go = os.system` (12), unpacking or renaming (12), `:=` (7),
`d["k"] = v` (7), a list filled step by step (7), a class method that runs the call (7) and a loop (6). A form is lost for almost every
weakness at once.

## Another tool as a yardstick

OpenGrep 2.2, with short rules written for the same calls, found 571 of the 583 and marked 57 of 180 harmless twins. Code Scan marked 61.
On 19 sample applications it pointed to 40 places that Code Scan does not trace. Two of them are dangerous calls that we miss, such as
`logger.info(f'search {q}')`. It is a free check during development. In the product it would be a second engine with its own lists of calls.

## What was proposed

A dangerous call never ends in silence. It becomes a record, a question to the model with the whole function, or a counted line in the
report, and a "no" of the model is never Protected. On the 19 applications 920 calls would be open, against 1,581 requests today. In a sample
of 60, a value from outside arrives in 4. No answer of the model to such a question was measured yet.

This is also why the rule for HTML that a function returns was
[stopped](../tried-and-dropped.md#finding-the-weak-code): it is one more rule that recognizes a weakness by its shape.

## How firm it is

- **The programs were chosen by a reader of our code.** 88 % is a yardstick for changes and not the share on real code. On unseen code with pages
  15 of 23 weak places had no record ([pages](../held-back-findings/asking-about-a-page.md)).
- **The pull requests and the samples of 60 and 40 were read by one Opus agent.** Of the 31 it read 26 closely and 5 by their headings. The lead
  repeated the scan of the 583 programs and got the same number.
- **Not covered:** functions that no route calls, values that pass through several files, and weaknesses without a dangerous call, such as a missing
  check of the owner.
- The programs are kept outside the repository. Making them a test is the first proposed step.
