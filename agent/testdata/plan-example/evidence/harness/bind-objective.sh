#!/bin/sh
# Run after verifying the approved parent commit, input hashes and target identities.
set -eu
before=$1 reviewed=$2 bound=$3
# plan.md is the exact file whose SHA the independent review approved.
name=${reviewed##*/}
plan=${reviewed%/plan/phases/*}/plan.md
hash=$(sha256sum < "$reviewed")
grep -Fqx "| Objective $name | \`${hash%% *}\` |" "$plan" || { echo "objective differs from reviewed plan" >&2; exit 1; }
[ ! -e "$bound" ] || { echo "choose a fresh attempt for this objective" >&2; exit 1; }
mkdir -p "$(dirname "$bound")"
tmp=$(mktemp "${bound}.XXXXXX")
trap 'rm -f "$tmp"' EXIT
summary=$("$ZAZZLES_AUDIT" compare --before "$before" --after "$before" --format summary)
# For this single-root npm example, confirm the captured manifest and lock of the
# original parent. Final objectives compare to the already verified starting audit.
if [ "${name%%-*}" != 06 ]; then
    for input in package.json package-lock.json; do
        expected=$(jq -er --arg path "$input" '
          .observed.projects[] | select(.dir == "." and .ecosystem == "npm") |
          .inputs[] | select(.path == $path and .state == "present") | .sha256
        ' "$before/raw/comparison-context.json")
        actual=$(sha256sum < "$input")
        [ "${actual%% *}" = "$expected" ] || { echo "parent input differs: $input" >&2; exit 1; }
    done
fi
side=$(printf '%s\n' "$summary" | jq -er 'select(.binding.status == "bound") | .before_id')
jq --arg side "$side" '.before_id = $side' "$reviewed" > "$tmp"
# Audit validates every key. An unresolved baseline target must never be silently dropped.
answer=$("$ZAZZLES_AUDIT" compare --before "$before" --after "$before" --objective "$tmp")
printf '%s\n' "$answer" | jq -e '
  .binding.status == "bound" and
  (.objective_result.kind != "bounded" or
   (.objective_result.targets | length > 0 and all(.[]; .outcome == "remaining")))' >/dev/null
mv "$tmp" "$bound"
