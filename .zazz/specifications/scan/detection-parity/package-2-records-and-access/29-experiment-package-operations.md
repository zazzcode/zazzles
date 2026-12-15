# 29 Experiment: what does this package call do?

No product branch. Scripts and results on branch `parity-experiment-packages`, base `stage`. Package 2, after [17](17-experiment-access-and-fields.md); it may run while package 1 is built. Its result gates one point of section 2.4 of [15](15-record-operations.md) and point 5 of [16](16-entry-access.md), nothing else.
Parent: [package 2](README.md) · [shared contract](../contract.md)

## 1. The question to answer

Code Scan knows HTTP clients, loggers, mail libraries, ORMs and password checks by name. Can one closed question to the model, with the call and the way back to its import, replace these lists, for libraries the scanner has never heard of?

## 2. What is known

- For MongoDB the question "what is the call?" was answered for every judged call, with the receiver path as evidence, and no method list ([learnings](../../../../learnings/detection-generalization/README.md#what-was-accepted-and-what-was-not)).
- For SQL, calls that take statement text and are not database calls were sorted correctly by that question.
- A draft about SQL drivers got 10 of 12 unseen JavaScript and 9 of 9 Python forms, and did not claim made-up packages. Asking "do you know this package" does not work; asking what the call does, works.
- Not known: other kinds of operations, ORMs, the number of calls in a real project, and how often the answer is wrong for a package the model cannot know.

## 3. The request

The call; the definition path of its receiver from the import to the call; the declared version; which argument takes a request value; the code of the statement around it. Under 2,000 characters. The same request for every language.

**`operation_kind`**: "What does this call do with the marked argument? Decide from the call and its definition path. If the package is not known to you and the code does not show it, answer cannot_tell."

| Answer | Description |
| --- | --- |
| `sends_request` | Uses it as, or in, the address of a request to another service |
| `runs_command` | Runs it, or a part of it, as a command or code |
| `opens_file` | Uses it as a file path |
| `reads_records`, `changes_records`, `creates_records`, `deletes_records` | Uses it to select or write records in a data store |
| `writes_log` | Writes it to a log |
| `renders_page` | Compiles it as a template or writes it into a page |
| `checks_secret` | Compares it with a stored secret |
| `sends_message` | Sends it as, or to, a mail or message |
| `transforms` | Returns a value made from it, with no other effect |
| `none_of_these` | Another effect |
| `cannot_tell` | Not shown |

## 4. Steps

1. **Count, without the model.** In all saved applications: calls into packages that receive a request value and are in no table, distinct by package, version, member path and argument. Report the number for each application. If the median is above 40, the general use is too expensive. Then only calls with a structural reason are asked: an argument
   that looks like an address, a path or a filter object, or a result that is sent.
2. **Check set**, labeled from the library's documentation by two Opus readers: 150 calls, 50 for each language. A third from libraries that the scanner knows, with their names as they are: at least 50 calls in all, pooled over the lists. A third from real libraries that are in no table. A third from invented packages, half with a telling call (`client.post(url, …)`), half with a neutral one
   (`x.handle(v)`).
3. **Arms**: the request as above, 150; with the version left out, 50; the neutral sentence, 30. Wording on 20 development calls, twice: 40. **Total at most 270 requests**, one attempt each, `gpt-6-luna`, approved by the owner after step 1.

## 5. Pass rule, fixed now

| Measure | Pass |
| --- | --- |
| Right kind for known and real unknown libraries | at least 85%, and at least 80% in each language |
| An operation with an effect answered `transforms` or `none_of_these` | at most 5% |
| Invented packages with a neutral call answered with a kind | at most 5%. They should be `cannot_tell` |
| Known libraries, pooled over all lists (at least 50 calls): the kind that the list gives | at least 95%, reported for each list as information |

## 6. What each result means

| Result | Product |
| --- | --- |
| Passes | A package call that receives a request value and is in no table gets one request, shared by all calls with the same package, version, member path and argument. Its answer lets [15](15-record-operations.md) make its fact, and the family its record, capped at Review. The lists stay: removing a list while unknown packages stop at Review would turn Confirmed records into Review (decision 3 of [package 2](README.md#decisions-for-the-owner)). The fourth measure is the evidence for a later decision to lift the cap for a kind |
| Passes only for some kinds | The same for these kinds |
| Fails | The lists stay. Unknown packages stay stop records with their name ([04](../package-1-following-code/04-visible-stops.md)). The result goes into the learnings |

Cost if it passes: expected 5 to 25 more requests for a typical application, less than 1 KB of answer each. They are small: a tenth of a general request. Step 1 gives the true number.

## 7. Acceptance

| AC | Criterion |
| --- | --- |
| AC-1 | Counts, labels, pass rule and approval come before the first request |
| AC-2 | Every measure for each language and each third of the set, with errors listed |
| AC-3 | The register of [specific code](../specific-code.md) says for each entry what the result means for it |
| AC-4 | No file of the scanner changes |

## 8. Change log

- 2026-12-15 · Drafted.
- 2026-12-15 · Review 1: the known-library measure is pooled; lists stay while the cap at Review holds.
