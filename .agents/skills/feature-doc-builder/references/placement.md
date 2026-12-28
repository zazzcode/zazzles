# Choose the file layout for a feature document

## Output Naming and Placement

Use methodology naming guidance:

- Feature requirements document: `<DOCS_ROOT>/features/{feature-key}.md`
- Features index: `<DOCS_ROOT>/features/index.yaml`

Filename authority rule:

- An explicit user-provided feature document filename or path wins over generated names.
- Do not infer a replacement filename from the feature title, a broad capability label,
  or a previous mistaken document name.
- If two filenames appear in the conversation or repo state, ask which one is canonical
  before editing paths, indexes, or downstream specification references.
- If the user explicitly renames the feature document, update the feature index and all
  downstream references in the same change.

Keep `features/` flat by default: one feature key maps to one feature document. Do not
create a sibling feature document for additional discussion about the same feature.

Only split a feature into subdocuments when the feature document itself becomes large
enough to need it, typically around 700-800+ lines. Treat that range as a prompt to
consider the structure, not as a mechanical line-count rule. If a split is needed, split
by logical feature sections such as overview, user flows, feature roadmap, data model,
integration notes, or open questions. Do not split by arbitrary line ranges.

When that happens, replace the file with a directory using the same feature slug:

```text
<DOCS_ROOT>/features/{feature-key}.md
```

becomes:

```text
<DOCS_ROOT>/features/{feature-key}/
```

Use numbered filenames so the directory listing stays organized. The entry point should
be named `0-feature-summary.md`, matching the first section of a normal feature
document. It should orient readers to the feature and include a table of contents
linking to the other section documents. Continue with logical section documents such as
`1-user-flows.md`, `2-feature-roadmap.md`, or `3-data-model.md`, using names that
match the actual feature structure. The feature key and feature identity remain the
same.
