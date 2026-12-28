# Split an unusually long capability record

Preserve the assigned path unless a move is authorized. Keep the original
key, update the index and incoming references together, and check the links.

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
