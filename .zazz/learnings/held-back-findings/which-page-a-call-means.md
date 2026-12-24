# Which page a call means

**Finding (2026-12-22 and 23).** `res.render('index')` names a page, not a file. The only choices that held in review were the template
folder that the application itself ties to the route, and a name that exactly one file has. Every rule that picked between two files
by their place showed a wrong page in some ordinary project.

The change is in [PR 512](https://github.com/zazzcode/zazzles/pull/512), with the findings of each review pass as comments. The
current rule is rule 4 of the [contract](../../specifications/scan/unread-page-output.md#1-rules).

**How firm it is.** Every wrong page below was shown on a small project that a reviewer wrote, with a stub in place of the model. None
was seen in a sample application or in a labeled set. The weak places Confirmed stayed at 14 of 23 and 7 of 23 on the two sets
through all five passes. So these are errors that the measurements could not see, not errors that they counted.

## Designs in order

| Design | Found by | What went wrong |
| --- | --- | --- |
| Take the folder and the engine from any settings of the package, and let the scanner read the page | [Pass 1](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7978054748) | Settings of another application or of a test replaced the page. A raw finding became Protected, and other records disappeared |
| Show those settings to the model, and still use them to choose the page | [Pass 2](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7978479028) | The page and its layout could still be those of another application |
| JavaScript: the name has to fit one file of the package. Python: the nearest folder above the route | [Pass 3](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7979011457) | The nearest folder was the wrong one for a Flask blueprint. The JavaScript rule held back ordinary projects with `views/index` and `views/users/index` |
| One rule for all languages, which prefers the file with the shorter path | [Pass 4](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7979935684) | A wrong page in eight project layouts, for example a start page above the template folder |
| **Kept: the tied folder is final. Without one, exactly one file may have the name** | [Pass 5](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7980366676) | Two smaller errors in how a folder is tied (below). The reviewer found the rule itself right |

Two things about this order are worth keeping:

- **The reviewer of pass 3 had already proposed the rule that was kept**: choose only by an established template folder, otherwise
  show none. The fix added one more step, a preference for the shorter path, to win back common names. Pass 4 removed exactly that
  step. When a review says "or none", an added preference is a new guess.
- **The guess bought nothing that could be measured.** The reviewer of pass 4 compared the build with and without the preference on
  33 sample applications: 141 records with an unknown output, 17 held back, and all 47 records of a render call with their page,
  the same in both.

## What it teaches

- **Settings of another file are evidence, never a fact.** The model may see them, with the remark that they can belong to another
  application. The scanner concludes nothing from them.
- **A tied folder is final.** When it does not have the page, looking elsewhere is a guess again.
- **Tying a folder is itself a claim.** It does not hold when the file makes two application objects, when the package sets two
  folders, or when the path has no `__dirname` and so starts where the application is started. Reading `__dirname + '/views'` as a
  tied folder made a sub-application with its own folder get the page of the main application, until a second folder setting in the
  package ended the tie. An engine can also be set up with a folder of its own (`.configure(…)`) and then ignores the one of the
  application. Pass 5 accepted this as a limit, and the lead tied no folder wherever the text `.configure(` stood. [Pass 6](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7989530762) showed that a
  logger or a comment then took the page away from ordinary projects. Now the call is read: one that hands over the application names the folder.
- **A file can count without being shown.** A page that is a program (`.jsx`) or a second candidate still shows that the name is
  not clear.
- **The price is known.** Without a tied folder, a common name such as `views/index` beside `views/users/index` stays in Review. So
  does a page beside an unrelated file of its name, such as `index.txt`, `index.xml` or a backup copy.
- **One file with the name is still not proof.** Pass 5 saw these as accepted limits: when the real page lies outside the package
  and its folder is computed, the one file of that name inside is shown. A PHP file or a template of another framework is shown as
  the page of an Express call when it is the only file of that name.
- **A search over all files of a name needs a limit before it needs speed.** The first shared rule compared every candidate with
  every other for each call. A project with 3,000 files named `index.html` did not finish in 15 minutes. The answer is now kept for
  each name, more than 200 files of one name give no page, and that project takes 1.2 s (0.9 s before the change).
- **Reading a file has a side effect.** The search read every file of the name before it looked at the extension, and each file
  that a reader reads goes into its list of inputs. In a project with two languages the same file was then in two lists, and the
  saved report was refused: a normal scan failed and wrote nothing. No sample application has two languages with a file of the
  same name, so 33 applications and CI were green. The same reads took 1.98 GB in a large project and 0.16 GB after the fix.

## For a reader of Java or Go

From the review of pass 4. The Java layout was run as a small project. The remark about Go is from the reviewer's knowledge of
`html/template` and was not run.

- **Java.** A welcome file `src/main/webapp/index.tpl` beside `WEB-INF/views/index.tpl` is a classic layout with two files of one
  name. The rule by place chose the welcome file. By the kept rule two files of one name give no page, unless a reader ties the folder.
- **Go.** A parsed template is named by the base name of its file or by a `define` name, and the file that is parsed last wins. "The
  nested file has the longer name" is not true there. How a Go reader ties a page to its files is not designed yet.

## Ideas that are not tested

- **Let the other render calls show the folder.** A folder is a template folder when the page names of the application's other
  render calls exist in it: `views/` has `index`, `users/index` and `posts/show`, while `src/` has only `index`. This uses evidence
  of the project instead of the place of one file, needs no folder names, and could win back common names. The reviewer of pass 4
  proposed it for the change that collects [page calls](../page-calls/noticing-page-calls.md).
- **Count a file as a candidate by a sign of an engine**, or because it lies in the tied folder, instead of by a list of extensions
  that are no pages. Proposed in pass 4 from reading only.
