# Update project logging policy

Use this guide when asked to change what gets redacted or how a safe event
looks. Paths start at the target repository root. The project owns the
following files. Keep shared examples synthetic and keep run evidence private.

| Request | Edit |
|---|---|
| Change the fixed replacement text | `.zazzles/settings.yaml` |
| Protect a project field or alias | `.zazzles/policies/redacted-fields.yaml` |
| Change the implementation rule | `.zazzles/standards/sensitive-data-logging.md` |
| Route a new activity to a standard | `.zazzles/standards/index.yaml` |

## Make one reviewed change

1. Check local instructions, the working diff and the index. Match either
   repository-relative path prefixes or applicable activities. Read only
   matching standards from that directory. If a required standard is absent
   or conflicts with local policy, document the gap and reconcile it with
   the project. Preserve custom files. Reinstall seeds missing files only.
2. Trace the known caller and backend before classifying the field. For
   example, add the exact key `loginProof` under `credentials` when it
   carries the credential. Use `identifiers` for personal identifiers and
   `tax_ids` for tax numbers. Check for existing spellings across groups.
   Store only field names. Never store submitted values or log samples.
3. For a format change, edit only `logging.redaction_marker` in version 1
   settings. For example, use `"VALUE REDACTED ****"`. Use a constant
   regardless of input length. Omission is preferred when possible.
4. Review the diff, keep unrelated owner changes intact and test with
   synthetic values. Pin the reviewed policy before running both sides.
   If policy changes, repeat both captures. Updating YAML alone cannot
   change application behavior or establish scan coverage.
5. Follow the [source strategy](sources.md) and [test checklist](behavior.md).
   Summarize affected callers, policy changes, controls, untested paths and
   rollback. Review these files in the application repository. Changes to
   shared defaults, installer or skill belong in Zazzles.
