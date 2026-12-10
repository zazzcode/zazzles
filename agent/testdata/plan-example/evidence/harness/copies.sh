#!/bin/sh
# usage: copies.sh <bundle>   (needs ZAZZLES_AUDIT)
# One sorted line per distinct affected copy: name version scope band, read with audit query.
# This example reads the JSON field order the planner saw; a real plan adjusts the sed to its bundle.
"$ZAZZLES_AUDIT" query deps --bundle "$1" | grep -o '"id":"[^"]*"' | cut -d'"' -f4 |
while read -r id; do "$ZAZZLES_AUDIT" query dep "$id" --bundle "$1"; done |
grep '"copy"' |
sed -n 's/.*"name":"\([^"]*\)".*"version":"\([^"]*\)".*"scope":"\([^"]*\)".*"band":"\([^"]*\)".*/\1 \2 \3 \4/p' | sort -u
