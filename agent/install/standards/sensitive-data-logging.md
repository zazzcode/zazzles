# Sensitive data in logs

Apply this standard to a known logging operation in a web application or
service. Record the event's purpose and audience. Prefer a constant event
such as `[auth] login attempt` when an operator needs only an attempt count.

## Decide what to protect

- Trace the submitted fields through aliases and transformations to the
  backend authentication call. A field used to verify a credential MUST
  stay out of every log argument even if its name is opaque. Treat logging
  a password or reusable token as a defect.
- Treat a submitted username as identifying data. Omit it by default.
  Document any need for account correlation and prefer an approved opaque
  reference. Unnecessary raw identity logging is a privacy concern. Keep
  severity and exposure judgments tied to evidence.
- Protect Social Security numbers and **all** tax identifiers, including
  local equivalents of TIN, ITIN, EIN and VAT numbers. Review project field
  aliases, object projections, serialized payloads, error objects, headers,
  request context, traces and downstream destinations. A missing catalog
  entry gives no assurance. Record unresolved flows and owners.
- Review the field policy and marker before editing. A configured name is
  a review hint. Confirm the actual role. Keep application-specific examples
  and any sensitive evidence out of shared policy files.

## Implement and prove one event

1. Pin the original revision, policy, operation, caller and behavior. Inspect
   existing tests. Retain benign inputs for both success and rejection.
   Revise the fixed variant's assertion first. Keep the training variant
   available. Prove the test fails on submitted values reaching the logger.
2. Prefer omission. If the event shape matters, replace the entire value
   with the same constant marker regardless of input length, such as
   `user=[REDACTED] password=[REDACTED]`. Never include a submitted value,
   prefix, suffix, derived length or fallback. Construct the safe event
   before logging. Do not forward additional arguments or the request object.
3. Rerun unchanged assertions. Check event count, every argument, serialized
   output and downstream behavior, including authentication arguments,
   session state and redirects. Exercise all transports and error paths
   in scope with synthetic inputs. Record omitted destinations and doubles.
4. Pin an opt-in `logging_privacy` check with one reviewed `approved_event`.
   Rescan the same registration and caller on both revisions. Require an
   affirmative original operation and the exact fixed event. Missing calls,
   unsupported shapes or changed policy MUST stay open. A different event
   can violate the format without leaking data.
5. Use the source strategy and PR checklist. Require independent removal
   review, all original callers and full integrated verification. Retain
   open questions about middleware, exporters and retention. Recheck for
   recurrence only against accepted history.
