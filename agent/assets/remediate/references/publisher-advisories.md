# Look up the publishers' own advisories

A project often publishes an advisory in its own repository days before the
databases have it. Until then Audit can report zero for an affected package, or
recommend an affected version.

Do this check for **every** installed package, direct and transitive, also those
that you do not change:

- at the baseline, after its Audit capture;
- before you choose a version: for that version and for each new version it
  brings into the lockfile;
- on the final head.

## Let Audit look first

If `audit run --help` shows `--publisher-advisories`, add that flag to every `audit run`.
Then read `publisher_advisories` in `findings.json`:

| `state` | What to do |
|---|---|
| `done` | Every installed package was checked. Skip the steps below. |
| `partial` | Do the steps below only for the packages in `not_checked` and the advisories in `undecided`. An entry without a package name stands for its whole project. Never look up a package with the reason `not_public`. |
| `rate_limited` | First read [when the check could not finish](#when-the-check-could-not-finish). Then do the steps below only for what is left, as for `partial`. |
| `nothing_to_ask` | No package is proven to be public. Look up none, and list them as not checked. |
| Any other, or no such object | Do the steps below for every package. |

Where `state` is not `done`, first read [when the check could not finish](#when-the-check-could-not-finish).
If none of its cases applies, do what the table says.

Audit counts these advisories in its totals. Where `advisories[].publisher_only` is
`true`, name the publisher as the source in the PR.

Audit does not check a package that an upgrade would newly bring in. Do the steps below for
it before you choose the version, and for a version that Audit did not recommend. In a
comparison, `publisher_check_incomplete` means that the fix is not proven.

### When the check could not finish

`ZAZZLES_AUDIT_GITHUB_TOKEN` is an optional GitHub token for this check. Look whether your shell has
it, with this command. Never print its value.

```sh
printenv ZAZZLES_AUDIT_GITHUB_TOKEN | grep -q . && echo set || echo "not set"
```

Take the first case that applies.

- **GitHub refused the token:** an entry in `not_checked` has the reason `no_access` and the cause
  `HTTP 401, token refused`. The token is invalid or expired. Say this in the PR's
  [overview](behavior.md#start-with-the-overview): the team has to renew or remove it. This is never a
  clean result. Do the steps below for what is left, as the table says.
- **The check stopped at a rate limit** (`state` is `rate_limited`), and the command says `set`: after
  the limit is over, at most an hour, run the same audit again, on the same commit, into a new folder.
  It goes on from the shared cache. Use the new capture in place of the first one; at the baseline, do
  this before any work that uses the first capture. If it stops again, do the steps below for what is
  left.
- **The check stopped at a rate limit, and the command says `not set`:** do the steps below for what is
  left. Name the variable once in the overview, as something that the team can set up for a complete
  check: a GitHub token for public repositories, without any permission. Link the [setup
  steps](https://github.com/zazzcode/zazzles/blob/stage/docs/agent/installing.md#optional-a-github-token-for-publisher-advisories).

Never create a token, never ask for one in the chat, and never put the token of a signed-in `gh`, or
any other token that you find, into the variable.

Do not compare the count of an audit whose check stopped early, at the limit, at a refused token or at
its time limit, with the count of another audit. The two checks left out different packages.

## Steps

Without the flag, or for what Audit left open:

1. **List** the name and version of each installed package: from the lockfile, or
   from the installed environment when the project has none. Set private packages
   apart: those from the project itself, a folder, or a registry or Git address
   that is not public. The lockfile and the registry settings show this. If you
   cannot tell, treat the package as private. Never send the name of a private
   package to a public service.
2. **Find the source repository** of each other package in what is already on disk:
   `repository` in an npm package's `package.json`, where `OWNER/NAME` alone means
   GitHub; `Project-URL` or `Home-page` in a Python package's `METADATA`;
   `source.url` in `composer.lock`. If it is missing there, or GitHub answers 404 in
   step 3, take the address of the newest version from the public registry. Make at
   most eight requests at a time, here and in step 3.
3. **Get the advisories** of each repository once. Put only `OWNER/NAME` from a
   GitHub address into the command, without `.git` at the end, and only if both
   parts consist of letters, digits, `.`, `_` and `-`:

   ```sh
   gh api --hostname github.com --paginate "repos/OWNER/NAME/security-advisories?state=published&per_page=100"
   ```

   Run it outside the trial environment, with the read access that you were
   given. Save the answers with the run records.

   An empty list counts as zero, except for these two. If you are not sure whether a
   package is one of them, read its repository's README or security policy:
   - **A read-only copy of a part of a larger repository,** such as `symfony/*` and
     `illuminate/*`: ask the main repository.
   - **A project with its own list,** such as Django, or one outside GitHub: read
     that list.
4. **Compare** the installed versions with the advisories. Go through every advisory
   of the repository and rule it out only for one of these reasons:
   - It names a different package. Another spelling, or an older or newer name of
     the same package, is not a different one: `SQLAlchemy` is `sqlalchemy`,
     `PyPDF2` is now `pypdf`, and `next.js` means `next`.
   - The installed version is clearly outside the affected range. A comma can also
     separate release lines: `< 1.1.22, >= 2.0.0 < 2.1.8` includes 1.1.11.
   - The installed version is at or above the fixed version of its own release line.
   - Audit already lists it for that version under the same GHSA or CVE number.

   Read the text of every other advisory. It is a match, or undecided if the text
   does not settle it.
5. **Plan** a match like a finding from Audit: choose a version outside the range,
   or report that there is none. Name the publisher as the source in the PR. Keep
   the findings of your own lookup apart from Audit's counts and from the signed records.

## Report

Write this in the PR's [overview](behavior.md#start-with-the-overview).

List each match with its advisory, package and version, and whether it is fixed or
open. If neither Audit nor a publisher has an open one, write what was checked, and
when. Name the tool that Audit used: "No known advisories in npm audit (Audit) and in
212 publisher repositories, checked 2026-12-23. 9 packages could not be checked with
their publisher." Never write only "all advisories cleared".

List each package that you could not check, with the reason: private, no source
repository, no published advisories to read, no access or rate limit. List
undecided advisories too. A failed request is not a zero.
