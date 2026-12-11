#!/bin/sh
# Run after verifying the approved parent commit, input hashes and target identities.
set -eu
before=$1 reviewed=$2 bound=$3
mkdir -p "$(dirname "$bound")"
tmp=$(mktemp "${bound}.XXXXXX")
trap 'rm -f "$tmp"' EXIT
summary=$("$ZAZZLES_AUDIT" compare --before "$before" --after "$before" --format summary)
side=$(printf '%s\n' "$summary" | jq -er 'select(.binding.status == "bound") | .before_id')
jq --arg side "$side" '.before_id = $side' "$reviewed" > "$tmp"
# Audit validates every key. An unresolved baseline target must never be silently dropped.
answer=$("$ZAZZLES_AUDIT" compare --before "$before" --after "$before" --objective "$tmp")
printf '%s\n' "$answer" | jq -e '
  .binding.status == "bound" and
  (.objective_result.kind != "bounded" or
   (.objective_result.targets | length > 0 and all(.[]; .outcome == "remaining")))' >/dev/null
mv "$tmp" "$bound"
