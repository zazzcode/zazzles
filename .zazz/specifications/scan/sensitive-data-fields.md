# Project sensitive data fields

The owner wants a clearer name for the shared [project list](project-sensitive-fields.md) as part of [logging](java-logging.md). Keep the YAML format, names, groups, precedence within a list, credentials and fallback behavior. No new matching or analyzer rules.

## Contract

1. Prefer `.zazzles/policies/sensitive-data-fields.yaml` in the shared loader for Scan and Agent. With no such file, keep `pii-redacted-fields.yaml`, then the original `redacted-fields.yaml` with foundation names, then foundation alone. An invalid preferred file reports a problem and uses the foundation, just like an invalid project file today. Never silently merge two project lists. Identify the highest-priority ignored file when present.
2. Keep both existing filenames intact. Seed both the preferred and compatibility names on new installations. When only one project list exists, seed the missing name from the existing valid bytes, including custom names, without overwriting either. Skip an invalid source with a diagnostic. Retain the original whole-name migration. Document that copies do not stay synchronized. Neither a scan nor a saved report read writes a file.
3. Keep old report summaries valid. Both readers and the schema must accept the preferred filename and retain exact provenance. Keep digest, observation and warning semantics. Test old, new, both, missing, invalid, irregular and migration cases. Confirm custom names from a single project list work across Java, PHP, Python, JS and TS using inert fixtures. Confirm installer preview, update, rollback and removal preserve custom files.
4. The lead owns shared policy edits, integration and review. Deliver in the [HTTP context draft](java-http-context.md), now estimated at 45–65 counted files. Include the same offline checks, independent reviews and CI. Rollback leaves installed policies in place. Keep the compatibility file until older modules have retired.
