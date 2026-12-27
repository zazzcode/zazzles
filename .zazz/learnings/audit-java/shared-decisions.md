# Java runtime support and shared decisions

[Java research](README.md) · [Design principle 2](../../standards/design-principles.md#2-one-rule-for-every-programming-language) · [Audit lifecycle](../../architecture/sca-design.md#runtime-lifecycle-reporting)

**A missing reading can change what we know without changing the rule for support.**
The [Java runtime review](https://github.com/zazzcode/zazzles/pull/803) exposed the
difference between reading a declaration, looking up a dated fact and deciding what
to tell the owner. These observations concern one review, through `302f11da7` on
2026-12-27. They describe work on the Java branch, with no claim that it has landed.

## What belongs together

| Example | What the review established |
| --- | --- |
| A Maven compiler property or Gradle toolchain spells a Java version as `1.8` | The Java reader can normalize the value to line 8 and keep its source. It cannot tell whether that line is still supported. |
| A project declares a compiler level through another property | Follow the referenced property. A framework name alone cannot establish which value the setting uses. |
| Release dates and upstream maintenance change over time | The Java schedule in the proposed snapshot records the sources for lines 7 through 27. The lifecycle calculation uses the schedule and the assessment date. |
| The same deployment evidence is missing for multiple runtimes | A shared limit remains applicable. The inability to read one particular input is a separate observation. |

## What changed in review

1. **One limit displaced another.** A Java-specific message replaced `deployment_unobserved`.
   The [first review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8125807227)
   compared a project without an image and one with a measured release. The
   [correction](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126184116)
   retained the shared limit when applicable and recorded `image_java_not_read` separately.
   The review also found five reading rules that could be removed without a test failing.
2. **Recognizing one more form left another uncertain.** Gradle text in strings, nested
   settings and conditional assignments challenged the reader. The correction limited
   what it claimed to read. A declaration it could not interpret retained its location
   and a reason. A file with no declaration conveys different evidence.
3. **An unresolved level appeared alongside a known one.** The
   [second review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126422464)
   found that the saved evidence and the short summaries told different stories.
   The [owner's decision](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8126747520)
   kept the existing status rule for this slice and allowed a temporary Java note in
   the digest and summary. Whether mixed evidence should yield `unknown` for every
   runtime remains open. Passing tests alone did not settle the product decision.

## Questions for later work

- A `.tool-versions` entry has a common shape. Could one reader accept the tool name
  and return the declaration to each consumer? The Java review identified other
  runtimes as follow-up work.
- A CI file may have shared structure and different task settings. Which parts of the
  file walk can consumers reuse, and which values need a tool-specific interpretation?
- Can every support statement link to its dated source? Java supplied examples.
  Coverage for other runtimes was outside this review.

These are candidate improvements. The review did not compare registration designs,
measure the cost of shared readers across products or establish equivalent behavior
on every runtime. The [Code Scan adapter proposal](../../proposals/language-adapters.md#outcome)
was a separate decision.
