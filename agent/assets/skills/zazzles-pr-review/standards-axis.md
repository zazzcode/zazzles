# Standards review

Use the target's documented conventions and their cited evidence. If documentation is incomplete,
state where the rules were sought and use observed conventions from target code and CI. Cite the
specific rule or precedent behind each finding. Review only the pinned change and its effects.

- Check scope, branch, title, required template and prescribed checks against target rules.
- Inspect dependency and test conventions, install policy, release-age settings and the quality of
  assertions at the application boundary. Look for deleted, skipped or weaker cases.
- Flag incidental churn or duplication, unmaintainable changes or a widened dependency scope. Check
  operational and security effects introduced by the diff and the target's own safety requirements.
- Give a severity, location, effect and repair for each actionable finding. Mark overlap with the
  specification axis when the same issue violates both.
