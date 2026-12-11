#!/bin/sh
# This example has no approved high/critical deferral. Every objective must be met.
set -eu
jq -e '
  .schema == "zazzles.audit.comparison/v1" and .kind == "summary" and
  .binding.status == "bound" and .status != "incomparable" and
  .objective_result.result == "met_in_compared_state" and
  .objective_result.regressions == 0 and .counts.advisory_transitions.whole.inconclusive == 0
' "$1" >/dev/null || { echo "Not verified: inspect the saved comparison" >&2; exit 1; }
jq -c '{comparison_id,status,result:.objective_result.result,reasons:.objective_result.reasons,
  regressions:.objective_result.regressions,copies:.counts.copy.whole,records:.counts.record.whole,
  transitions:.counts.advisory_transitions.whole}' "$1"
