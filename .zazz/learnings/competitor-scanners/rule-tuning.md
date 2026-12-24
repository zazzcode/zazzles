# Rule tuning: what it takes to balance detections and false positives

[Overview of the scanners](README.md)

What we learned on 2026-12-22 and 2026-12-23 from setting up Semgrep CE, OpenGrep, Bearer and CodeQL for the
[scanner comparison](../../../docs/scan/scanner-comparison.md). Seven applications, each scanned once with each setup. AI agents judged every reported
place from the source ([how](../../evaluation/scanner-runs-20261222.md#false-positive-review)).

## The finding

**Adding many rules finds little more and buries it in false positives. Leaving out test files and switching off a few noisy rules helps far more
than adding hundreds.** Rules have to be chosen by what they give, not only added.

The comparison now uses the balanced setup (owner, 2026-12-23): fewer false positives, at the cost of a few detections.

**Key:** `Detected vulnerabilities` (`False positives`), seven applications together.

| Scanner | All rules | Balanced | Rules switched off |
|---|---:|---:|---:|
| Semgrep CE | 128 (797) | 121 (104) | 32 |
| OpenGrep | 137 (800) | 131 (113) | 32 |
| Bearer | 98 (772) | 93 (121) | 11 |
| CodeQL, tuned | 94 (195) | 92 (62) | 14 |

## The chore behind the balanced numbers

What it took to get from the first column to the second, for four scanners and seven applications:

1. **Collect rules.** 1,592 for Semgrep CE and OpenGrep, out of five collections. For Bearer, 23 rule files had to be written or changed, because its own rules did not
   know the input of Flask, FastAPI or Next.js.
2. **Judge every result.** 2,977 places were read in the source, one by one. Without that, nobody can tell a noisy rule from a useful one.
3. **Decide rule by rule.** Up to 32 rules were switched off for each scanner, and each scanner lost 2 to 7 real detections by it.
4. **Do it again.** For another application, a new framework or a new version of the rules, the choice has to be checked again: on an application that
   took no part in it, Semgrep CE has 247 false positives and not 104.

A team that does not do this gets either the noise of all rules or the gaps of a small set. Vendor labels do not replace it, as the setups below show.

## What each reading rests on

- **One rule can be half of the noise.** `detect-object-injection` reports every `object[variable]`. It was false at 368 places and real at 4 for Semgrep
  CE, and detected no known vulnerability. Bearer's `javascript_lang_logger_leak` was false at 392 and real at 10, and detected none either.
- **Scanning test files cost 120 to 172 false positives for each of Semgrep CE, OpenGrep and Bearer, and found nothing in the keys.** Bearer skips test files
  by default, and Semgrep skips test folders. We had turned both off to be thorough. Of the 143 places where Bearer's rule about hardcoded JavaScript secrets
  was false, 142 are in test files.
- **The same weakness is often reported by several rules.** That is why 32 rules can go and only 7 detections of 128 with them.
- **A noisy rule can still be the only one that finds something.** Bearer's `javascript_express_exposed_dir_listing` is false at 28 places and is the only
  rule for four known open folders of Juice Shop. They are lost.
- **More rules did find more, at a high price.** The 1,592 rules detect 13 more than Semgrep's 28 usual packs, with 544 more false positives.
- **What vendors say about a rule is a weak guide.** See the next table. Leaving out Semgrep's low-confidence rules loses 40 detections and keeps
  `detect-object-injection`, because that rule states no confidence.

## Setups that were compared

Counted by filtering the saved results of the runs with all rules, not by new scans. Semgrep CE unless named. Which rules belong to a pack, a confidence
or a precision comes from the rule files and the CodeQL results, which are not in this repository, so those rows cannot be recomputed from it.

| Setup | Detected (false positives) | Without test files |
|---|---:|---:|
| All 1,592 rules | 128 (797) | 128 (668) |
| The 28 packs of the first run | 115 (253) | 115 (192) |
| Semgrep's `default` pack | 96 (145) | 96 (121) |
| Semgrep's `owasp-top-ten` pack | 54 (51) | 54 (49) |
| Without rules that Semgrep marks as audit | 100 (664) | 100 (547) |
| Without rules of low confidence | 88 (625) | 88 (520) |
| Only rules of medium or high confidence | 44 (52) | 44 (51) |
| Only rules of severity ERROR | 62 (134) | 62 (99) |
| **Balanced** | | **121 (104)** |
| Bearer, all rules | 98 (772) | 98 (600) |
| Bearer, without severity low | 94 (331) | 94 (167) |
| Bearer, only critical and high | 73 (279) | 73 (123) |
| **Bearer, balanced** | | **93 (121)** |
| CodeQL tuned, all queries | 94 (195) | 94 (170) |
| CodeQL tuned, precision medium or better | 85 (136) | 85 (136) |
| CodeQL tuned, precision high or better | 80 (80) | 80 (80) |
| **CodeQL tuned, balanced** | | **92 (62)** |

If nobody can review results first, start with the vendor's default set: Semgrep's `default` pack has a fifth of the false positives and three
quarters of the detections. For Bearer, leave out severity low and keep its default of skipping test files: that is almost as good as the balanced setup.

## How the balanced rules were chosen

Results in test files are left out first. Then one rule for every scanner: a rule is switched off when it is **false at 3 places or more, and at more than twice as many places as it is real**.
[choose-balanced-rules.py](../../evaluation/choose-balanced-rules.py) applies it, and its
[result](../../evaluation/balanced-rules-20261223.json) lists every rule with its counts and every detection that is lost.

| Limit, Semgrep CE | Detected (false positives) |
|---|---:|
| More false than real | 116 (76) |
| **More than twice as many** | **121 (104)** |
| More than three times as many | 123 (127) |

## How firm this is

- **The rules were chosen on the applications they are scored on, so the balanced numbers are favorable to these scanners.** When the rules are
  chosen on six applications and counted on the seventh, the gain is smaller:

  | Scanner | All rules | Balanced | Chosen without the application that is counted |
  |---|---:|---:|---:|
  | Semgrep CE | 128 (797) | 121 (104) | 123 (247) |
  | OpenGrep | 137 (800) | 131 (113) | 133 (256) |
  | Bearer | 98 (772) | 93 (121) | 89 (186) |
  | CodeQL, tuned | 94 (195) | 92 (62) | 93 (115) |

  The direction holds: false positives still fall by 41% to 76%. **On an application that is new to it, expect the last column, not the
  balanced one.** Only two applications are mainly JavaScript or TypeScript, so many of those rules have one application to learn from.
- **BenchmarkPython does not test the choice.** None of the rules switched off changes its result.
- **Real weaknesses that no key lists are lost too.** Semgrep CE has 228 places with a real weakness instead of 295, and Bearer 213
  instead of 402. Most of Bearer's are passwords of seeded accounts, repeated in test files.
- **A rule is judged by its verdicts, and those come from AI agents** that read the source and ran nothing.

## For the next comparison

- **Leave test files out**, unless an answer key has a weakness there.
- **Review first, then choose.** Without a verdict for each place, nobody can tell a noisy rule from a useful one.
- **Fix the limit once for all scanners**, and publish the rules switched off, the detections lost and the count on applications left out.
- **Count true but harmless results apart.** Tuned CodeQL still has 384 places of that kind. They are not false, but somebody has to read them.
- **Code Scan needs the same review of its false positives** before its column is compared with these.

## The data behind it

The full table with all rules is an interesting data point of its own, and stays in the [run record](../../evaluation/scanner-runs-20261222.md#known-vulnerabilities-found).

| Data | Where |
|---|---|
| Every reported place with its verdict, reason and proof | [false-positive-review-20261222.json](../../evaluation/false-positive-review-20261222.json) |
| Rules switched off, detections lost, counts by application | [balanced-rules-20261223.json](../../evaluation/balanced-rules-20261223.json) |
| Every result of every scanner with all rules | [Sample folders](../../../docs/samples/README.md#results-of-other-scanners) |
| Versions, rule sources and options | [Test configuration](../../evaluation/scanner-test-configuration.md) |

## Why results were false, with all rules on

| Reason | Semgrep CE | OpenGrep | Bearer | CodeQL, out of the box | CodeQL, tuned |
|---|---:|---:|---:|---:|---:|
| No outside value gets there | 290 | 287 | 67 | 8 | 89 |
| The value is not a secret or personal | 59 | 59 | 509 | 3 | 13 |
| A check or escape already stops it | 123 | 133 | 54 | 52 | 46 |
| The code never runs | 144 | 145 | 67 | 1 | 4 |
| Tests and developer scripts | 111 | 104 | 55 | 4 | 25 |
| Other | 70 | 72 | 20 | 5 | 18 |
| **Total** | **797** | **800** | **772** | **73** | **195** |
