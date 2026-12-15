# Validate input at the application boundary

Use this standard when a known requirement governs incoming data. Determine
the expected shape from the contract, downstream use and existing tests.
Record unresolved business rules before introducing a new rejection.

1. Identify every caller and the authoritative server boundary. Specify
   required and optional fields, types, nulls, lengths or ranges, allowed
   values, unknown keys and any normalization. Preserve accepted formats.
2. Reuse the project's validator and error format. If none fits, compare
   native validation and supported libraries in a remediation spec. For
   example, a TypeScript project could select Zod. Record the chosen tool,
   version policy, schema location and error mapping in the target standard.
   Route it by activity or path in the index. Review dependency and lockfile
   changes before using a new package. Installing this guide adds no package.
3. The server MUST validate before side effects. Pass only parsed values to
   downstream code. Return the agreed error on rejection without disclosing
   the original input. Keep authorization, parameterized queries and
   context-specific output encoding in place.
4. Test normal, missing, wrong-type and boundary values, including the largest
   valid and first invalid sizes where relevant. Assert the status, response
   shape, downstream arguments and absence of side effects on rejection.
   Show the intended failure before editing and rerun unchanged for each
   caller. Check the same operation again and record remaining evidence gaps.
