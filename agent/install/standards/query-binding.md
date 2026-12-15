# Bind values through the database driver

For a known query repair, identify the driver, caller, authenticated identity,
expected result set and existing transaction boundary. Document project
conventions for repositories and database access here.

- Bind values with the driver's parameter API. Keep SQL structure fixed.
  Map supported sort and column choices to reviewed identifiers. Preserve
  account restrictions and intended wildcard, ordering and paging behavior.
- Check the statement and parameter order. Include ordinary punctuation,
  empty results and separate accounts with overlapping data. Exercise the
  real driver when available and report any substitutes.
- Verify the actual rendered results and echoed search term. Recheck the
  original operation and caller. Record separately whether the original
  finding remains, the same query was covered and its behavior passed.
