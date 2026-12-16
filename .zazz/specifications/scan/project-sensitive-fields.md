# One project list of sensitive field names for Code Scan and the Agent

## Capability and authorization

Owner direction, 2026-12-16: the key words for sensitive fields are configurable for each project, with one list for both tools. The
maintainer of the target application edits it. Zazzles ships a foundation list. The scanner uses the same file and has no hard-coded
names. Names with a star work in any case, such as `*TOKEN`. Fix S19 of the [standalone fixes](detection-parity/standalone-fixes.md),
under the [shared contract](detection-parity/contract.md). No paid requests: what the decision model gets does not change.

## Problem

Code Scan finds personal data in log calls by fixed words in the field name, such as email and phone. `log.info(form["full_name"])`
gives no record, and a project cannot add its own names. The Agent reads a project list, `.zazzles/policies/redacted-fields.yaml`, to
decide which fields it masks. The two lists differ: `username`, `address` and `tax_id` are only in the file, `iban`, `passport` and
`mobile` only in the scanner. So the scanner can miss what the Agent masks, and the other way round.

## Behavior

### 1. One file

`.zazzles/policies/pii-redacted-fields.yaml` in the scanned project. Code Scan finds log calls that write one of these fields. The
Agent masks them. The comment at the top of the file says so, says that credentials are in it too, and shows how to add a name.

```yaml
version: 1
credentials:
  - "*token"
identifiers:
  - full_name
tax_ids:
  - ss_number
```

`credentials` gives the hint credential. `identifiers` and `tax_ids` give the hint personal data. When a name matches entries of both,
credential wins, as today. Records, their text and the request to the decision model keep their form.

### 2. Which list counts

| In the project | List in use |
| --- | --- |
| The file | That file alone. Nothing is added to it in secret |
| No file | The foundation list |
| An invalid file | The foundation list, and the report says why the file was not used |
| Only the old `redacted-fields.yaml` | The foundation list and the names of the old file together |
| Both files | The new one. The report says that the old one is ignored |

The old file holds whole names only and was written for the Agent alone. Used alone it would lose records that the scanner finds today,
such as `newPassword`. That is why the foundation list stays beside it.

**A name that the maintainer takes out is no longer reported, but not silently.** The report lists the foundation entries that the
project's file does not have. It also lists one that the file moved out of `credentials`, because some records need a credential. This also shows an old file after an update of Zazzles, and a project that tries to hide something.

### 3. How a name matches

- Upper and lower case make no difference. Camel case and each character that is no ASCII letter or digit separate words alike (`_`, `-`, `.`,
  space, `[`, `:`): `ss_number` finds `SS_NUMBER`, `ssNumber`,
  `ss-number` and `ssnumber`.
- Without a star, the entry is the whole name: `address` does not find `ip_address`.
- `"*token"` is a name that ends with it: `API_TOKEN`, `resetToken`, `apitoken`, and `token` itself. `"token*"` starts with it.
  `"*token*"` contains it.
- A separator beside the star asks for a whole word: `"*_pin"` finds `user_pin`, `userPin` and `pin`, but not `shoppin`.
  `"*_email_*"` finds the word email anywhere, as the scanner does today.
- A word starts after a separator, at an upper-case letter after a lower-case letter or digit, and at the last upper-case letter before a
  lower-case one (`SSNValue` is `SSN` and `Value`).
- A star is allowed only at the start, at the end or both. There is no other pattern language. An entry with a star has at least three
  letters or digits.
- Entries hold only letters, digits, `_`, `-` and the star. At most 64 characters an entry and 1,000 entries a file.
- `- *TOKEN` without quotes is a reference in YAML. The message for it says "put the name in quotes".
- Entries with the same text are an error. Entries that differ only in spelling, such as `ssn` and `SSN`, are not, because the list
  installed today has them.

The Agent compares with the same code. Every name that it accepts today stays accepted.

A name that is taken out between two scans could look like a repair. So the scan report saves the names in use with their group, and the
comparison of the Agent holds a log record with `sensitive_fields_changed` when a name that found it is not in the later list, or was a
credential and is none now. The text of the name is compared. No other record and no whole verification is held. Putting the name back as it
was ends the hold. Adding a name, taking out another one or editing a comment holds nothing.

### 4. Foundation list

One YAML file in the Zazzles repository, embedded by one shared package. The Agent installs it, and the scanner uses it.

- It keeps every name that the scanner or the installed file finds today. The words of today become `"*_email_*"` and the like; the parts
  of today (`password`, `passwd`, `secret`) become `"*password*"` and the like.
- It adds names that nearly always mean a person or a credential: `ss_number`, `ss_no`, full, first and last name, street address, date of
  birth, national ID, driver license, bank and other account number, diagnosis, card number, `cvv`, `iban`, passport, `"*token"`, client
  secret, private key.
- It leaves out names that often mean something else: `name`, `"*_address"`, `license_number`, `ip_address`. They are for the project.
- `username` and `address` count from the start (owner, 2026-12-16).

### 5. Read safely

The file comes from the scanned project, which is not trusted. It is read inside the project only, with no symbolic link in any part of
the path, as a plain file of at most 64 KiB, with strict keys and without YAML anchors, aliases or tags. Every failure has a fixed text:
not readable, too large, not a plain file, not valid YAML, put the name in quotes, unknown key, wrong version, invalid name, double name.
No message and no report has a part of an invalid file. One package, `internal/sensitivefields`, reads, checks and matches for both tools.

### 6. The report says what was used

`findings.json`, the text output and the HTML report say which list was used, its path and SHA-256, the number or the list of its names, the problem of an
invalid file, and the missing foundation entries. A record of a matched name has the entry that matched, such as `*token`. The saved
fields are optional, and both readers accept them in the same change. They are not sent to the decision model.

### 7. Install and update

- A new installation gets `pii-redacted-fields.yaml`.
- An update never changes an existing `pii-redacted-fields.yaml`.
- An update of a project with only the old file writes the new file: the foundation list, and in each group the names of the old file that
  the foundation list does not match, or does not have as the credential that they are in the old file. The old file stays, and the output says when it can be deleted: when the project will not go back to the
  earlier version. An old file that is not valid stays
  alone: nothing is written, and the output says why.
- Rollback and removal treat the new file like the other project files that belong to the maintainer.

## What stays in code, and why

- The HTTP headers `Authorization`, `Proxy-Authorization` and `Cookie`, and cookies as a whole, carry credentials by the HTTP standard.
  The place decides there, not a name that a project chooses. Their record stays as strong as today, whatever the file says.
- Option names of libraries, such as `secret` of a session package, are part of the library's interface.
- `securityNameHints` in `langjs/mass_assignment.go` and the same list in `langphp/security_fields.go` answer another question: which
  fields must a client not set. `role` in a log is harmless. A file of its own is a possible later step.
- The practice checks of Next.js (`secretName` in `langjs/next_practice.go`, and `email` beside it) look at names of environment
  variables, page properties, web storage and URLs, not at logged fields. Using the project's list there changes other records and needs a
  measurement of its own. That is a possible later step as well.

## Limits

- Names only. A field with a neutral name that holds personal data is not found.
- One list for a scanned project. A repository with several applications that is scanned as one has one list.
- The list changes log records only. The checks of Next.js for values in the browser and in the URL keep their own names, see above.

## Tests and acceptance

1. Each rule of section 3, with names that match and similar names that do not.
2. The old word lists, kept in the test alone, against the foundation list on many names: whatever the old lists find is found, with the
   same hint.
3. Each row of section 2 and each failure of section 5: the scan ends normally, says it, and shows no content of an invalid file.
4. A name that only the project's file has gives a record in JavaScript, TypeScript, Python and PHP. A foundation entry taken out gives
   none, and the report names it.
5. One table of files and expected results runs against the shared package. The Agent and the scanner each have a test that they use it.
6. Agent: new installation, update with the old file, both files, an invalid old file, rollback, removal.
7. A request to the decision model is the same, byte for byte, with the new saved fields as without them.
8. No file: no record of the 13 saved applications is lost. Each new or changed record is looked at and listed here.
9. The example of the user page is tested with a scan.

### Records of the 13 applications

Free scans without a project file, compared with `stage`: no record lost, 2 new, 3 with one more hint. Nothing else in a record changed,
except the new saved entry on the 10 log records in which the list found a name.

| Application | Log call | Change | Right? |
| --- | --- | --- | --- |
| nodejs-goof | `routes/index.js:71`, `POST /login` | New: `username` is logged | Yes |
| nodejs-goof | `routes/users.js:37`, `POST /users` | New: the saved record with `address` is logged | Yes |
| vulnerable-node | `routes/auth.js:23`, `POST /login/auth` | `username` beside `password` | Yes, both are in the text |
| vulnerable-python-app | `app.py:76`, `POST /api/login` | `username` beside `password` | Yes, both are in the logged query |
| vulnerable-typescript-app | `src/server.ts:74`, `POST /api/login` | `username` beside `password` | Yes, both are in the logged query |

## Places to change

`internal/sensitivefields` (new); `agent/install/specs.go`, `agent/install/policies/`, `agent/install/testdata/installed-files.txt`,
`agent/internal/codescan/logging_policy.go`, `agent/assets/remediate/references/project-settings.md`;
`scan/internal/parse/log_data_class.go` and its callers in `langjs`, `langpy` and `langphp`; the report model and both readers;
`docs/scan/detection-capabilities/sensitive-data-logging.md`, `docs/agent/installing.md`, `.zazz/architecture/saved-results.md`.

## Change log

- 2026-12-16: first version. Decided by the lead: an old-name file counts together with the foundation list, so that no record of today is
  lost; a separator beside a star asks for a whole word; spellings of one name are no double name; an update writes a new file and keeps
  the old one.
- 2026-12-16, after review 1: a moved entry is listed, the comparison holds a record whose name is gone, keys in quotes are read whole in JavaScript, more
  names in the foundation list, and the Next.js checks are named as an exception.
- 2026-12-16, after review 2: the hold is on the one log record, not on the verification; every character that is no letter or digit separates words.
- 2026-12-16, after review 3: the report saves the names in use, and the Agent compares these instead of the digest.
