#!/bin/sh
# Reserve one immutable attempt; record its successful commit only after all Verify rows pass.
set -eu
action=$1 phase=$2 lane=$3
case "$phase" in [0-9][0-9]) ;; *) exit 2 ;; esac
case "$lane" in serial) prefix=attempt ;; cut) prefix=cut-attempt ;; *) exit 2 ;; esac
dir="$(dirname "$0")/../run/phase-$phase"
receipt="$dir/$lane-verified"
case "$action" in
    begin)
        mkdir -p "$dir"
        n=1
        while ! mkdir "$dir/$prefix-$n" 2>/dev/null; do
            [ -d "$dir/$prefix-$n" ] || exit 1
            n=$((n + 1))
        done
        echo "$n"
        ;;
    record)
        n=$4
        case "$n" in ''|*[!0-9]*) exit 2 ;; esac
        [ -d "$dir/$prefix-$n" ] || exit 1
        tmp=$(mktemp "$receipt.XXXXXX")
        trap 'rm -f "$tmp"' EXIT
        printf '%s %s\n' "$(git rev-parse --verify HEAD)" "$n" > "$tmp"
        mv "$tmp" "$receipt"
        ;;
    parent)
        read -r commit n < "$receipt"
        [ "$(git rev-parse --verify HEAD)" = "$commit" ] || { echo 'parent has advanced' >&2; exit 1; }
        case "$n" in ''|*[!0-9]*) exit 1 ;; esac
        case "$lane" in
            serial) echo ".zazzles/ephemeral/2026-12-09-1/audit-$phase-attempt-$n" ;;
            cut) echo ".zazzles/ephemeral/2026-12-09-1/cut-$phase-attempt-$n-after" ;;
        esac
        ;;
    *) exit 2 ;;
esac
