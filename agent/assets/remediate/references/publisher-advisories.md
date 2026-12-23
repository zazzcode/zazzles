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

## Steps

1. **List** the name and version of each installed package: from the lockfile, or
   from the installed environment when the project has none.
2. **Find the source repository** of each package in what is already on disk:
   `repository` in an npm package's `package.json`, `Project-URL` in a Python
   package's `METADATA`, `source.url` in `composer.lock`. If it is missing there,
   look the package up in its public registry. Never send the name of a private
   package to a public service.
3. **Get the advisories** of each repository once, with at most eight requests at
   a time. Put only `OWNER/NAME` from a `github.com` address into the command:

   ```sh
   gh api --paginate "repos/OWNER/NAME/security-advisories?state=published&per_page=100"
   ```

   Run it outside the trial environment, with the read access that you were
   given. Save the answers with the run records. For a project outside GitHub,
   read the advisories that it publishes itself.
4. **Compare** each installed version with the affected range. Match the
   advisory's package name and ecosystem, because one repository can hold several
   packages. If the advisory covers several release lines, or its range has no
   upper bound, look for the fixed version of the installed line. A range that you
   cannot read is undecided.
5. **Plan** a match like a finding from Audit: choose a version outside the range,
   or report that there is none. Name the publisher as the source in the PR. Keep
   these findings apart from Audit's counts and from the signed records.

## Report

Write what was checked, and when: "No known advisories in OSV (Audit) and in 212
publisher repositories, checked 2026-12-23. 9 packages could not be checked with
their publisher." Never write only "all advisories cleared".

List each package that you could not check, with the reason: private, no source
repository, no published advisories to read, no access or rate limit. List
undecided ranges too. A failed request is not a zero.
