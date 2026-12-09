#!/bin/sh
# usage: compare.sh <bundle> <saved copies.txt> <saved digest.md> <notes file>
# Prints three lines: the copy count, whether the copy set matches, and the recommendation drift.
# Exit status is non-zero only when the copy set differs.
here=$(dirname "$0")
now=$(sh "$here/copies.sh" "$1")
printf 'copies %s\n' "$(printf '%s\n' "$now" | grep -c .)"
status=0
if [ "$now" = "$(cat "$2")" ]; then echo 'copy set matches'; else echo 'copy set differs'; status=1; fi
if grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' "$1/digest.md" | diff - "$3" >/dev/null; then
    echo 'recommendation drift: none'
else
    echo 'recommendation drift: see notes'
    { echo "recommendation drift in $1"; grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' "$1/digest.md" | diff - "$3"; } >> "$4"
fi
exit "$status"
