# Java runtime support and shared decisions

[Java research](README.md) · [Design principle 2](../../standards/design-principles.md#2-one-rule-for-every-programming-language) · [Audit lifecycle](../../architecture/sca-design.md#runtime-lifecycle-reporting)

**A missing reading can change what we know without changing the rule for support.**
The [Java runtime review](https://github.com/zazzcode/zazzles/pull/803) exposed the
difference between reading a declaration, looking up a dated fact and deciding what
to tell the owner. These observations concern one review, through `d2b072a8b` on
2026-12-27. They describe work on the Java branch, with no claim that it has landed.

## What belongs together

| Example | What the review established |
| --- | --- |
| A Maven compiler property or Gradle toolchain spells a Java version as `1.8` | The Java reader can normalize the value to line 8 and keep its source. It cannot tell whether that line is still supported. |
| A project declares a compiler level through another property | Follow the referenced property. A framework name alone cannot establish which value the setting uses. |
| Release dates and upstream maintenance change over time | The Java schedule in the proposed snapshot records the sources for lines 7 through 27. The lifecycle calculation uses the schedule and the assessment date. |
| The same deployment evidence is missing for multiple runtimes | A shared limit remains applicable. The inability to read one particular input is a separate observation. |

## One mapping with two callers

At [the reviewed revision](https://github.com/zazzcode/zazzles/pull/803/commits/302f11da76aa89cd895fd9927cd64aee222a1deb),
[`versionText`](https://github.com/zazzcode/zazzles/blob/302f11da76aa89cd895fd9927cd64aee222a1deb/audit/internal/lifecycle/normalize.go#L52)
routes a Java declaration to [`javaVersionText`](https://github.com/zazzcode/zazzles/blob/302f11da76aa89cd895fd9927cd64aee222a1deb/audit/internal/lifecycle/java.go).
It can distinguish an alias, a line and a release. [`LineKey` and `JavaLine`](https://github.com/zazzcode/zazzles/blob/302f11da76aa89cd895fd9927cd64aee222a1deb/audit/internal/freshness/runtime_schedule.go#L25)
show where the line comes from. Both callers use `JavaLine` for the mapping. Counting
the two runtime checks alone would miss that shared owner.

A separate question is whether Audit has enough evidence to suggest a release.
[37h, D-6 and the slice table](https://github.com/zazzcode/zazzles/blob/302f11da76aa89cd895fd9927cd64aee222a1deb/.zazz/specifications/audit/37-java/37h-java-runtime-support.md#L149)
defer the target to slice 2 with the vendor evidence. That is a scoped capability gap.

## Grouping the rationale

[Section 8 of the Java contract](https://github.com/zazzcode/zazzles/blob/d2b072a8b44cd872e21d0d91c3b4892f663f212e/.zazz/specifications/audit/37-java/37h-java-runtime-support.md#L230)
groups related branches into ten rows. For example, two callers share the explanation
for using `JavaLine`. The table also records `freshness.lineStatus` separately.
It reads an upstream state that snapshot validation allows only for Java. Looking
only for the runtime name would miss that decision. The [Audit lead's account](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127480557)
explains how the table exposed it.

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
4. **A setting could be present without affecting the answer.** In the
   [third review](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8127062295),
   five of thirty public Maven parents produced `unknown` even though the project's
   own release setting decided the level. The [reported repair](https://github.com/zazzcode/zazzles/pull/803#issuecomment-8127509659)
   compares the effective answer with each uncertain profile off and on. The review
   records limits on the number of profiles and on interactions between them.

The [discussion with the Audit lead](https://github.com/zazzcode/zazzles/issues/816#issuecomment-8127439113)
distinguishes the temporary summary notice in item 3 from a change to shared policy.
This evidence comes from Dependency Audit alone. No Code Scan run was part of it.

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
