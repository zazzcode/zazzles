# 28 Browser attributes, browser values and scripts in pages

Branch `scan-browser-values`, base `stage` after package 2. Package 3, wave 1, lane B. Patterns 31 to 33.
Parent: [package 3](README.md) · [shared contract](../contract.md)

Rule 1 sets records to not applicable, an exception of [contract, rule 1.2](../contract.md#1-invariants) that needs the owner's approval (decision 1 of [package 3](README.md#decisions-for-the-owner)). Without it, media attributes keep Review with the effect shown. The lead completes this file in place from the merged facts, and has it reviewed, before its branch starts.

## 1. Capability

A URL attribute is judged by what the element does with it. Browser values are followed on the ways that pages use. Script inside a page that the server builds is read for JavaScript, Python and PHP.

## 2. Behavior

1. **What an attribute does**, from the HTML standard, one table for all languages and template engines:

   | Effect | Attributes |
   | --- | --- |
   | `navigates`: a script URL runs | `href` of `a`, `area`; `action`, `formaction`; `src` of `iframe`, `frame`; `data` of `object`; `src` of `embed` |
   | `loads_code` | `src` of `script`; `href` of `link` with `rel` stylesheet, `preload` as script or `modulepreload` |
   | `loads_media`: no script runs | `src` and `srcset` of `img`, `video`, `audio`, `source`, `track`; `poster` |

   `loads_media` runs no script, so the claim does not apply: the record stays, Go sets it to not applicable with the HTML standard as its contract, and no request is sent. Breaking out of the attribute is a matter of encoding and stays a claim where the output is raw text. An unknown element or a component keeps the behavior of today.
2. The effect is part of the record. `output_context` keeps its values, so the question and its choices do not change. Records of media attributes in JSX change their status and are listed in the comparison.
3. **Browser sources**: values of the router of a page framework come from the URL: `useRouter().query`, `useSearchParams()`, `useParams()`. This belongs to the connector. **Ways**: `ref.current` is an element; state setters, effects and event handlers are callables of 06, so `setX(value)` and the later read of `x` connect.
4. A page with a browser source and no entry gets an entry. A client page without any record is listed in the report's coverage, not as an entry.
5. **Scripts in pages**: literal `<script>` blocks are given to the browser reader (`langjs.AnalyzeInlineScripts`) from PHP files and Twig templates, and from literal HTML text returned by a handler in any language. Places where the server puts a value are holes: a hole inside a script is a server output of today, and for the browser reader it is an unknown value.

## 3. Cost

Scripts in pages: at most 1 MB for each file and 200 scripts for each project, then a gap. State and effects spend from the entry budget. Expected 0 to 5 more requests, and fewer for media attributes.

## 4. Tests and acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Each row of the table in JSX, in a server template and in text returned by Python and PHP |
| AC-2 | Router value, search parameter and hash through state, a ref and an effect into raw HTML, text and a link |
| AC-3 | The same inline script in an Express response, a Jinja template, a PHP file and a Twig template gives the same record |
| AC-4 | An element with an invented component name keeps today's result |
| AC-5 | No record is lost. Only records of media attributes become not applicable |

AC-1 to AC-4 are package tests; AC-5 is `recorddiff` on all saved applications.

## 5. Measurement

New records: at most 50 requests, standard pass rule. Records that become not applicable send no request; the lead reads each one on the saved applications. Pass: each is an attribute of the `loads_media` row on an element the table names.

## 6. What stays specific, and why

React's way to write raw HTML and the router functions of Next.js, as a connector. The attribute table belongs to the HTML standard. Another browser framework gets plain DOM sources and sinks.

## 7. Change log

- 2026-12-15 · Drafted. About 30 counted files.
- 2026-12-15 · Review 1: the not-applicable status is a named exception with its own pass rule; package 3, lane B.
