#!/bin/sh
# Structural check of a written remediation plan.
#
# Usage: plan-lint.sh <run directory>
#
# The run directory holds plan.md and plan/phases/<nn>-<slug>.md. It also checks referenced phase objectives.
# It checks structure, never content: the plan review owns content. Exit 0 when every check passes.
# Otherwise it exits 1 and prints one line per failed check:
#
#   plan-lint: <check-id> <file>: <what is wrong>
#
# A ledger disposition is a two-digit phase number, "left open", or "not applied: cleared by row <n>"
# (with 0 copies).
#
# Checks: summary-input, plan-sections, phase-sections, phase-link, phase-unlisted, ledger-sum,
# ledger-disposition, placeholder, step-command, undo-empty, phase-order, verify-dry-run, run-dry-run-audit, blocks-depends, precondition-step, delivery-column, delivery-value, alone-evidence, stacked-evidence, pr-table, pr-body-check, branch-check, copies-check, target-line,
# deciding-line, push-gate, retirement-hits, touched-code, context-flag, effect-check.

if [ "$#" -ne 1 ] || [ ! -d "$1" ]; then
    echo 'Usage: plan-lint.sh <run directory>' >&2
    exit 2
fi
dir=${1%/}
status=0

fail() {
    printf 'plan-lint: %s %s: %s\n' "$1" "$2" "$3"
    status=1
}

# awk helper shared by every fence-aware program: a fence opens with three or more backticks or tildes
# and closes only with the same character, at least as long, and nothing else on the line, so a shorter
# inner fence in copied output does not close the block.
FENCE_AWK='function isfence(line,   m, c, n, rest) {
    if (match(line, /^[ \t]*(```+|~~~+)/) == 0) return 0
    m = substr(line, RSTART, RLENGTH); rest = substr(line, RSTART + RLENGTH)
    gsub(/^[ \t]+/, "", m); c = substr(m, 1, 1); n = length(m)
    if (!infence) { infence = 1; fc = c; fn = n; return 1 }
    if (c == fc && n >= fn && rest ~ /^[ \t]*$/) { infence = 0; return 1 }
    return 0
}
'

# Level-2 headings outside code fences, one per line.
h2() {
    awk "$FENCE_AWK"'isfence($0) { f = infence; next } !f && /^## / { sub(/^## +/, ""); sub(/[ \t]+$/, ""); print }' "$1"
}

# The body of a level-2 section, fences included.
body() {
    awk -v h="$2" "$FENCE_AWK"'
        isfence($0) { f = infence; if (sec) print; next }
        !f && /^## / { t = $0; sub(/[ \t]+$/, "", t); sec = (t == "## " h); next }
        sec { print }' "$1"
}

# Level-3 headings of a section body read from standard input.
h3() {
    awk "$FENCE_AWK"'isfence($0) { f = infence; next } !f && /^### / { sub(/^### +/, ""); sub(/[ \t]+$/, ""); print }'
}

PLAN_SECTIONS='Summary
Run
Decisions taken on a default
Copy ledger
Revisions'
SUMMARY_PARTS='Owner or committer input needed
Counts
Left open
Target line
Phases
Pull requests'
PHASE_SECTIONS='Goal
Depends on
Audit rows and copies
Steps
Verify
If a step fails
Undo
Checkpoint'

# The sections a phase document has: every phase after 00 also has the touched-code section.
phase_sections() {
    base=${1##*/}
    if [ "${base%%-*}" = 00 ]; then
        printf '%s\n' "$PHASE_SECTIONS"
    else
        printf '%s\n' "$PHASE_SECTIONS" | awk '{ print } /^Audit rows and copies$/ { print "Code weaknesses in touched code" }'
    fi
}

plan="$dir/plan.md"
if [ ! -f "$plan" ]; then
    fail plan-sections plan.md 'file is missing'
    exit 1
fi

# The phase documents that exist, as plan/phases/<file>.
phase_files=
if [ -d "$dir/plan/phases" ]; then
    for file in "$dir"/plan/phases/*.md; do
        [ -f "$file" ] && phase_files="$phase_files plan/phases/${file##*/}"
    done
fi

# plan-sections and summary-input
if [ "$(h2 "$plan")" != "$PLAN_SECTIONS" ]; then
    fail plan-sections plan.md 'want the sections Summary, Run, Decisions taken on a default, Copy ledger, Revisions, in that order'
fi
parts=$(body "$plan" Summary | h3)
if [ "$(printf '%s\n' "$parts" | sed -n 1p)" != 'Owner or committer input needed' ]; then
    fail summary-input plan.md 'the Summary must open with the subsection "Owner or committer input needed"'
elif [ "$parts" != "$SUMMARY_PARTS" ]; then
    fail plan-sections plan.md 'want the Summary subsections Owner or committer input needed, Counts, Left open, Target line, Phases, Pull requests, in that order'
fi

# phase-link: every link in the Phases table resolves.
linked=$(body "$plan" Summary | awk "$FENCE_AWK"'
    isfence($0) { f = infence; next }
    f { next }
    /^### / { sec = ($0 ~ /^### Phases[ \t]*$/); next }
    sec && /^\|/ {
        line = $0
        while (match(line, /\]\([^)]*\)/)) {
            print substr(line, RSTART + 2, RLENGTH - 3)
            line = substr(line, RSTART + RLENGTH)
        }
    }')
if [ -z "$linked" ]; then
    fail phase-link plan.md 'the Phases table links no phase document'
fi
for target in $linked; do
    target=${target#./}
    case "$target" in
        /*|../*|*/../*) fail phase-link plan.md "link $target leaves the run directory"; continue ;;
    esac
    [ -f "$dir/$target" ] || fail phase-link plan.md "link $target does not resolve to a file"
done

# phase-unlisted: every phase document is linked from the plan.
for file in $phase_files; do
    found=
    for target in $linked; do
        [ "${target#./}" = "$file" ] && found=1
    done
    [ -n "$found" ] || fail phase-unlisted "$file" 'the phase document is not linked in the plan Phases table'
done

# ledger-sum and ledger-disposition
phase_numbers=
for file in $phase_files; do
    base=${file##*/}
    phase_numbers="$phase_numbers ${base%%-*}"
done
affected=$(body "$plan" Summary | sed -n 's/.*Affected copies: *\([0-9][0-9]*\).*/\1/p' | sed -n 1p)
ledger=$(body "$plan" 'Copy ledger' | awk -F'|' -v phases="$phase_numbers" "$FENCE_AWK"'
    function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
    # Hide a pipe that is escaped or inside an inline code span, so it does not split a cell.
    function protect(s,   out, i, c, n, span) {
        out = ""; n = length(s)
        for (i = 1; i <= n; i++) {
            c = substr(s, i, 1)
            if (c == "\\" && substr(s, i + 1, 1) == "|") { out = out "\001"; i++; continue }
            if (c == "`") span = !span
            if (c == "|" && span) { out = out "\001"; continue }
            out = out c
        }
        return out
    }
    BEGIN { n = split(phases, p, " "); for (i = 1; i <= n; i++) known[p[i]] = 1 }
    isfence($0) { f = infence; next }
    f || !/^\|/ { next }
    { $0 = protect($0); rows++ }
    rows <= 2 { next }
    {
        line = trim($2); copies = trim($4); disp = trim($5)
        if (copies !~ /^[0-9]+$/) { print "copies\t" line "\tcopies is not a number: " copies; next }
        total += copies
        if (disp == "left open") next
        if (disp ~ /^not applied: cleared by row [0-9]+$/) {
            if (copies != 0) print "disposition\t" line "\ta line that is not applied has 0 copies, got " copies
            next
        }
        if (disp !~ /^[0-9][0-9]$/) { print "disposition\t" line "\twant one phase number, left open or not applied: cleared by row <n>, got: " disp; next }
        if ((disp in known) && copies > 0) print "effect\t" disp
        if (!(disp in known)) print "disposition\t" line "\tphase " disp " has no document"
    }
    END { print "total\t" total + 0; print "rows\t" (rows > 2 ? rows - 2 : 0) }')
total=$(printf '%s\n' "$ledger" | awk -F'\t' '$1 == "total" { print $2 }')
rows=$(printf '%s\n' "$ledger" | awk -F'\t' '$1 == "rows" { print $2 }')
problems=$(printf '%s\n' "$ledger" | awk -F'\t' '
    $1 == "copies" { print "plan-lint: ledger-sum plan.md: ledger line \"" $2 "\": " $3 }
    $1 == "disposition" { print "plan-lint: ledger-disposition plan.md: ledger line \"" $2 "\": " $3 }')
if [ -n "$problems" ]; then
    printf '%s\n' "$problems"
    status=1
fi
if [ "${rows:-0}" -eq 0 ]; then
    fail ledger-sum plan.md 'the Copy ledger has no lines'
elif [ -z "$affected" ]; then
    fail ledger-sum plan.md 'the Summary has no "Affected copies: <number>." line'
elif [ "$total" != "$affected" ]; then
    fail ledger-sum plan.md "ledger copies sum to $total, the Summary says $affected"
fi

# Compare each capture with the literal declaration path in the Run table. Join continued
# commands first, then isolate each command from chains and Markdown table cells.
context=$(body "$plan" Run | awk -F'`' '/^\| Comparison context \|/ {print $2; exit}')
resolved_gate=
if body "$plan" Run | grep -Fqx '| Resolved lockfile gate | Required |'; then
    resolved_gate=1
fi
native_only=
if body "$plan" Run | grep -Fqx '| Comparison context | Not verified: audit compare unavailable |'; then
    native_only=1
fi
case "$native_only:$context" in
    1:) ;;
    :.zazzles/ephemeral/*/comparison-context.json) ;;
    *) fail context-flag plan.md 'the Run table must name the run comparison-context.json in backticks' ;;
esac
for file in plan.md $phase_files; do
    if ! awk -v context="$context" '
        function check(line,    parts,n,j,words,m,k,seen) {
            gsub(/\$\{ZAZZLES_AUDIT\}/, "$ZAZZLES_AUDIT", line)
            n = split(line, parts, /[;&|`]/)
            for (j = 1; j <= n; j++) {
                sub(/[[:space:]]*#.*/, "", parts[j]); gsub(/["\047]/, "", parts[j])
                if (parts[j] !~ /(^|[[:space:]\/])(audit|\$ZAZZLES_AUDIT)[[:space:]]+run([[:space:]]|$)/) continue
                sub(/^.*(audit|\$ZAZZLES_AUDIT)[[:space:]]+run[[:space:]]*/, "", parts[j])
                if (parts[j] ~ /^(-h|--help)([[:space:]]|$)/) continue
                if (!context) bad = 1
                m = split(parts[j], words, /[[:space:]]+/); seen = 0
                for (k = 1; k <= m; k++) {
                    if (words[k] == "--comparison-context" && words[k+1] == context) seen++
                    else if (words[k] == "--comparison-context=" context) seen++
                    else if (words[k] ~ /^--comparison-context(=|$)/) bad = 1
                }
                if (seen != 1) bad = 1
            }
        }
        /\\[[:space:]]*$/ { sub(/\\[[:space:]]*$/, " "); prefix = prefix $0; next }
        {check(prefix $0); prefix = ""}
        END {check(prefix); exit bad}' "$dir/$file"; then
        fail context-flag "$file" 'each audit capture must use the declaration recorded in Run'
    fi
done

# run-dry-run-audit: the Run table has the Dry-run audit row.
if ! body "$plan" Run | grep -q '^| Dry-run audit |'; then
    fail run-dry-run-audit plan.md 'the Run table has no "Dry-run audit" row'
fi

# target-line: the Summary's Target line section is one of the two sentences or a table in which each
# package has exactly one Chosen "yes" row, and two rows are latest and smallest.
target=$(body "$plan" Summary | awk "$FENCE_AWK"'
    isfence($0) { f = infence; next }
    f { next }
    /^### / { sec = ($0 ~ /^### Target line[ \t]*$/); next }
    sec && NF { print }')
if [ -z "$target" ]; then
    fail target-line plan.md 'the Summary has no "Target line" section'
elif [ "$target" != 'No phase crosses a major.' ] && [ "$target" != 'Posture frozen: smallest clearing move.' ]; then
    problems=$(printf '%s\n' "$target" | awk -F'|' '
        function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); gsub(/`/, "", s); return s }
        !/^\|/ { print "the section is neither a table nor one of the two sentences"; bad = 1; exit }
        { rows++ }
        rows == 1 { for (i = 2; i < NF; i++) { c = trim($i); if (c == "Package") pc = i; if (c == "Candidate") cc = i; if (c == "Chosen") hc = i }
                    if (!pc || !cc || !hc) { print "the table needs the columns Package, Candidate and Chosen"; bad = 1; exit }
                    next }
        rows == 2 { next }
        { p = trim($pc); c = trim($cc); h = trim($hc); n[p]++; if (h == "yes") yes[p]++
          if (c == "latest") lat[p]++; else if (c == "smallest") sm[p]++ }
        END {
            if (bad) exit
            if (!length(n)) print "the table has no rows"
            for (p in n) {
                if (yes[p] != 1) print "package " p " has " yes[p] + 0 " rows with Chosen yes, want exactly one"
                if (n[p] == 2 && (lat[p] != 1 || sm[p] != 1)) print "package " p " has two rows that are not latest and smallest"
                if (n[p] > 2) print "package " p " has more than two rows"
                if (n[p] == 1 && lat[p] != 1 && sm[p] != 1) print "package " p " has a candidate that is not latest or smallest"
            }
        }')
    if [ -n "$problems" ]; then
        printf '%s\n' "$problems" | while IFS= read -r line; do fail target-line plan.md "$line"; done
        status=1
    fi
fi

# branch-check: phase 00's first step checks that the run's branch names are free.
base_doc=$(ls "$dir"/plan/phases/00-*.md 2>/dev/null | sed -n 1p)
if [ -n "$base_doc" ] && ! body "$base_doc" Steps | awk "$FENCE_AWK"'/^### / { n++ } n == 1 { print }' | grep -q 'git branch --list'; then
    fail branch-check "plan/phases/${base_doc##*/}" 'the first step of phase 00 must check with git branch --list that the run branch names are free'
fi

# phase-order: phase 00 exists and the highest-numbered phase is the final verification.
has_baseline=
last_file=
for file in $phase_files; do
    base=${file##*/}
    [ "${base%%-*}" = 00 ] && has_baseline=1
    last_file=$file
done
if [ -z "$has_baseline" ]; then
    fail phase-order plan/phases 'phase 00 (the baseline) has no document'
fi
if [ -n "$last_file" ]; then
    heading=$(sed -n 1p "$dir/$last_file" | tr 'A-Z' 'a-z')
    case "$heading ${last_file##*/}" in
        *'final verification'*|*final-verification*) ;;
        *) fail phase-order "$last_file" 'the highest-numbered phase must be the final verification (title or slug)' ;;
    esac
fi

# delivery: the Phases table has a Delivery column; each row is parallel, none or stacked on an earlier
# existing phase; each parallel phase after 00 has its alone-run folder.
delivery=$(body "$plan" Summary | awk "$FENCE_AWK"'
    BEGIN { FS = "|" }
    isfence($0) { f = infence; next }
    f { next }
    /^### / { sec = ($0 ~ /^### Phases[ \t]*$/); col = 0; rows = 0; next }
    sec && /^\|/ {
        rows++
        if (rows == 1) {
            for (i = 2; i < NF; i++) { c = $i; gsub(/^[ \t]+|[ \t]+$/, "", c); if (c == "Delivery") col = i }
            if (!col) print "nocolumn"
            next
        }
        if (rows == 2 || !col) next
        n = $2; d = $col
        gsub(/^[ \t]+|[ \t]+$/, "", n); gsub(/^[ \t]+|[ \t]+$/, "", d)
        print n "\t" d
    }')
if [ "$delivery" = nocolumn ] || [ -z "$delivery" ]; then
    fail delivery-column plan.md 'the Phases table has no Delivery column'
else
    tab=$(printf '\t')
    while IFS="$tab" read -r number value; do
        if [ "$value" != none ]; then
            copies_doc=$(ls "$dir"/plan/phases/"$number"-*.md 2>/dev/null | sed -n 1p)
            if [ -z "$native_only" ] && [ -n "$copies_doc" ] && ! body "$copies_doc" Verify | grep -q 'copies[^ |`]*\.txt'; then
                fail copies-check "plan/phases/${copies_doc##*/}" 'the Verify section of a change phase must name its copies.txt expectation'
            fi
            pr_doc=$(ls "$dir"/plan/phases/"$number"-*.md 2>/dev/null | sed -n 1p)
            if [ -n "$pr_doc" ]; then
                case "$(body "$pr_doc" Checkpoint | tr '\n' ' ')" in
                    *.pr.md*grep*) ;;
                    *) fail pr-body-check "plan/phases/${pr_doc##*/}" 'the Checkpoint of a phase with a pull request must name its .pr.md body and give the grep scrub check' ;;
                esac
            fi
        fi
        case "$value" in
            none) ;;
            parallel)
                if [ "$number" != 00 ] && [ ! -d "$dir/evidence/dry-run/alone-$number" ]; then
                    fail alone-evidence plan.md "phase $number is parallel but evidence/dry-run/alone-$number/ does not exist"
                fi ;;
            'stacked on '[0-9][0-9])
                base=${value#stacked on }
                case " $phase_numbers " in
                    *" $base "*)
                        if [ "$(expr "$base" + 0)" -lt "$(expr "$number" + 0)" ]; then
                            phase_doc=$(ls "$dir"/plan/phases/"$number"-*.md 2>/dev/null | sed -n 1p)
                            if [ ! -d "$dir/evidence/dry-run/stacked-$number-on-$base" ] &&
                                ! { [ -n "$phase_doc" ] && body "$phase_doc" Checkpoint | tr '\n' ' ' | grep -q 'stack parent chain equals the serial apply order'; }; then
                                fail stacked-evidence plan.md "phase $number is stacked on $base but evidence/dry-run/stacked-$number-on-$base/ does not exist and its Checkpoint does not state that its stack parent chain equals the serial apply order"
                            fi
                        else
                            fail delivery-value plan.md "phase $number is stacked on $base, which is not an earlier phase"
                        fi ;;
                    *) fail delivery-value plan.md "phase $number is stacked on $base, which has no document" ;;
                esac ;;
            *) fail delivery-value plan.md "phase $number has Delivery \"$value\"; want parallel, stacked on <nn> or none" ;;
        esac
    done <<ENDROWS
$delivery
ENDROWS
fi

# pr-table: the Pull requests subsection holds the per-pull-request table.
pr_header=$(body "$plan" Summary | awk "$FENCE_AWK"'isfence($0) { f = infence; next } f { next } /^### / { sec = ($0 ~ /^### Pull requests[ \t]*$/); next } sec && /^\|/ { print; exit }')
if [ "$pr_header" != '| Phase | Delivery | Branch | Cut on | Reason | Expectations | Copies open | Files changed |' ]; then
    fail pr-table plan.md 'the Pull requests subsection needs a table headed: Phase, Delivery, Branch, Cut on, Reason, Expectations, Copies open, Files changed'
fi

# blocks-depends: every phase in the owner-input Blocks cell exists, and each blocked phase after the
# first lists a blocked phase under Depends on.
blocked=$(body "$plan" Summary | awk -F'|' "$FENCE_AWK"'
    isfence($0) { f = infence; next }
    f { next }
    /^### / { sec = ($0 ~ /^### Owner or committer input needed[ \t]*$/); next }
    sec && /^\|/ { rows++; if (rows > 2) print $(NF - 1) }' | grep -o '[0-9][0-9]' | sort -u)
if [ -n "$blocked" ]; then
    first=$(printf '%s\n' "$blocked" | sed -n 1p)
    for number in $blocked; do
        case " $phase_numbers " in
            *" $number "*) ;;
            *) fail blocks-depends plan.md "the Blocks cell names phase $number, which has no document"; continue ;;
        esac
        [ "$number" = "$first" ] && continue
        file=$(ls "$dir"/plan/phases/"$number"-*.md 2>/dev/null | sed -n 1p)
        needs=$(body "$file" 'Depends on' | grep -o '[0-9][0-9]')
        found=
        for dep in $needs; do
            printf '%s\n' "$blocked" | grep -qx "$dep" && found=1
        done
        [ -n "$found" ] || fail blocks-depends "plan/phases/${file##*/}" "phase $number is blocked but lists no blocked phase under Depends on"
    done
fi

# placeholder: no angle-bracket hint is left in the plan or a phase document.
for file in plan.md $phase_files; do
    hit=$(awk "$FENCE_AWK"'isfence($0) { f = infence; next } !f { gsub(/`[^`]*`/, ""); gsub(/<br *\/?>/, ""); print FNR ":" $0 }' "$dir/$file" |
        grep -E '(^|[^A-Za-z0-9_])<[A-Za-z][A-Za-z0-9 _./:-]*>' | grep -v '<https\{0,1\}:' | sed -n 1p)
    if [ -n "$hit" ]; then
        fail placeholder "$file" "unfilled placeholder at line ${hit%%:*}: ${hit#*:}"
    fi
done

# Rendered plans use literal run-relative paths. The approved plan pins the bytes used
# before rebinding; a digest row for another file cannot vouch for this objective.
run_id=${context%/comparison-context.json}
run_prefix=".zazzles/runs/${run_id##*/}"
check_pin() {
    obj=$1
    [ -f "$dir/plan/phases/$obj" ] || return 1
    hash=$(if command -v sha256sum >/dev/null; then sha256sum < "$dir/plan/phases/$obj"; else shasum -a 256 < "$dir/plan/phases/$obj"; fi) || return 1
    body "$plan" Run | grep -Fqx "| Objective $obj | \`${hash%% *}\` |"
}

# Tokenize only optional Python batch commands. The plan is data, never shell input.
batch_command() {
    python3 -I -c '
import re
import shlex
import sys
text = sys.stdin.read()
# Mark only complete, expanding tool arguments before shlex removes quoting.
# A shell cannot pass NUL as input, so a literal argument cannot forge this marker.
if "\x00" in text:
    print("invalid-batch")
    sys.exit()
for name in ("ZAZZLES_COMPARE_BATCHES", "ZAZZLES_AUDIT"):
    variable = r"\$(?:" + name + r"|\{" + name + r"\})"
    word = r"(?<!\S)(?:" + variable + r"|\"" + variable + r"\")(?!\S)"
    text = re.sub(word, lambda match: "\x00" + name, text)
try:
    args = shlex.split(text, comments=True)
except ValueError:
    print("invalid-batch")
    sys.exit()
if len(args) < 2 or args[0] != "python3":
    print("invalid-batch")
    sys.exit()
helper = args[1]
flags = {"--audit", "--before", "--after", "--objective", "--objective-sha256", "--before-id", "--out"}
values = dict(zip(args[2::2], args[3::2]))
portable = helper == "\x00ZAZZLES_COMPARE_BATCHES"
valid = (portable or helper.startswith("/") and helper.endswith("/compare-batches.py"))
valid = valid and len(args) == 2 + 2 * len(flags) and values.keys() == flags
if valid:
    valid = all(value and not value.startswith("--") for value in values.values())
    audit = values["--audit"]
    valid = valid and (audit.startswith("/") or audit == "\x00ZAZZLES_AUDIT")
if valid:
    print("batch", values["--objective"], values["--objective-sha256"])
else:
    print("invalid-batch")
'
}

# Extract Audit comparisons from command cells and fenced shell lines. Print their objective
# path, or "descriptive" for comparisons without one. Ignore shell comments and prose.
objectives() {
    awk -v resolved_gate="$resolved_gate" "$FENCE_AWK"'
        function command(s,    n,a,i,obj,gated,disabled) {
            if (s ~ /^[[:space:]]*python3[[:space:]]/ && s ~ /(compare-batches\.py|ZAZZLES_COMPARE_BATCHES)/) {
                print "python-command " s
                return
            }
            sub(/#.*/, "", s); gsub(/["\047]/, "", s)
            gsub(/\$\{ZAZZLES_AUDIT\}/, "$ZAZZLES_AUDIT", s)
            sub(/^[[:space:]]+/, "", s); sub(/[[:space:]]+$/, "", s)
            n=split(s,a,/[[:space:]]+/)
            if (s !~ /^([^[:space:]]*\/audit|audit|\$ZAZZLES_AUDIT)[[:space:]]+compare[[:space:]]/) return
            obj="descriptive"
            for (i=1;i<=n;i++) {
                if (a[i]=="--objective") obj=a[i+1]
                if (a[i]=="--gate") gated=1
                if (a[i] ~ /^--gate=/) disabled=1
                if (a[i] ~ /^--row(=|$)/) return
            }
            if (resolved_gate && (!gated || disabled)) print "missing-gate"
            print obj
        }
        isfence($0) {next}
        infence {command($0);next}
        /^\|/ {n=split($0,cells,/`/); if(n>=3) command(cells[2])}' |
    while IFS= read -r line; do
        case "$line" in
            'python-command '*) printf '%s\n' "${line#python-command }" | batch_command || printf '%s\n' invalid-batch ;;
            *) printf '%s\n' "$line" ;;
        esac
    done
}

# Check extra serial or standalone-model objectives as well as the deciding phase objective.
batch_pins() {
    printf '%s\n' "$paths" | while read -r type path approved; do
        case "$type" in
            invalid-batch) return 1 ;;
            batch)
                name=${path##*/}
                [ "$path" = "$run_prefix/plan/phases/$name" ] || return 1
                printf '%s\n' "$name" | grep -Eq "^$number-([a-z0-9]+-)*objective\.json$" || return 1
                check_pin "$name" && [ "$approved" = "${hash%% *}" ] || return 1 ;;
        esac
    done
}

has_objective() {
    obj="$number-$1.json"
    check_pin "$obj" || return 1
    printf '%s\n' "$paths" | awk -v reviewed="$run_prefix/plan/phases/$obj" \
        -v prefix="$run_prefix/evidence/run/phase-$number/" -v obj="$obj" -v kind="$1" '
        $1=="batch" && kind=="objective" && $2==reviewed {found=1}
        $0==reviewed {found=1}
        index($0,prefix)==1 {
            n=split(substr($0,length(prefix)+1),a,"/")
            if (n==2 && (a[1] ~ /^attempt-[1-9][0-9]*$/ || a[1]=="attempt-$ATTEMPT") && a[2]==obj) found=1
        }
        END {exit !found}'
}

for file in $phase_files; do
    base=${file##*/}; number=${base%%-*}
    [ "$number" != 00 ] || continue
    verify=$(body "$dir/$file" Verify)
    paths=$(printf '%s\n' "$verify" | objectives)
    if printf '%s\n' "$paths" | grep -qx missing-gate; then
        fail effect-check "$file" 'the resolved lockfile gate requires --gate in each Audit comparison in Verify'
    fi
    batch_pins || fail effect-check "$file" 'batch Verify needs a complete command and the approved phase objective path and digest'
    if [ -n "$native_only" ]; then
        if [ -n "$paths" ] || ! printf '%s\n' "$verify" | grep -Fq 'Not verified: audit compare unavailable'; then
            fail effect-check "$file" 'record the native-only hold in Verify without running Audit compare'
        fi
        if printf '%s\n' "$ledger" | grep -q "^effect[[:space:]]$number$"; then
            fail effect-check "$file" 'a native-only phase cannot claim a ledger clear'
        fi
    elif [ "$file" = "$last_file" ]; then
        has_objective threshold || fail effect-check "$file" 'final Verify needs its pinned threshold objective'
        if printf '%s\n' "$ledger" | grep -q '^effect[[:space:]]' && ! has_objective objective; then
            fail effect-check "$file" 'final Verify needs its pinned bounded objective for the ledger clears'
        fi
    elif printf '%s\n' "$ledger" | grep -q "^effect[[:space:]]$number$"; then
        has_objective objective || fail effect-check "$file" 'Verify must compare with its own pinned phase objective'
    elif ! printf '%s\n' "$verify" | grep -Eq '^No objective: .+'; then
        fail effect-check "$file" 'state why this phase has no ledger clears in a No objective line'
    elif ! printf '%s\n' "$paths" | grep -qx descriptive &&
         ! printf '%s\n' "$verify" | grep -Eq '^No objective: test-only([ .]|$)'; then
        fail effect-check "$file" 'a no-clear dependency change needs a descriptive comparison'
    fi
done

# phase-sections, step-command and undo-empty
for file in $phase_files; do
    path="$dir/$file"
    if [ "$(h2 "$path")" != "$(phase_sections "$file")" ]; then
        fail phase-sections "$file" 'want the sections Goal, Depends on, Audit rows and copies, Code weaknesses in touched code (every phase after 00), Steps, Verify, If a step fails, Undo, Checkpoint, in that order'
    fi
    commands=$(body "$path" Steps | awk "$FENCE_AWK"'
        isfence($0) { f = infence; next }
        f && NF { n++ }
        END { print n + 0 }')
    if [ "$commands" -eq 0 ]; then
        fail step-command "$file" 'the Steps section has no fenced command or edit'
    fi
    first_step=$(body "$path" Steps | h3 | sed -n 1p | tr 'A-Z' 'a-z')
    case "$first_step" in
        *precondition*) ;;
        *) fail precondition-step "$file" 'the first step under Steps must check the preconditions and change nothing' ;;
    esac
    if ! body "$path" Verify | grep -q '^Dry run:'; then
        fail verify-dry-run "$file" 'the Verify section has no "Dry run:" line'
    fi
    if [ -z "$(body "$path" Undo | awk 'NF { print "x"; exit }')" ]; then
        fail undo-empty "$file" 'the Undo section is empty'
    fi
done

# deciding-line: the first step of every phase after 00 names its deciding line, and the line it quotes
# holds no version number (the tools are accepted by phase 00's rule, never by a literal version).
# push-gate: no command line of a phase starts with git push; a push is the tail of a gate or in a script.
# retirement-hits: every row of a Retirement search table has one disposition.
for file in $phase_files; do
    path="$dir/$file"
    base=${file##*/}
    if [ "${base%%-*}" != 00 ]; then
        sentence=$(body "$path" Steps | awk "$FENCE_AWK"'
            isfence($0) { f = infence; next }
            f { next }
            /^### / { n++; on = 0; next }
            n == 1 && !on && /^Deciding line:/ { on = 1; print; next }
            on && (!NF || /^[A-Z][A-Za-z ]*:/) { exit }
            on { print }')
        quoted=$(printf '%s\n' "$sentence" | grep -o '`[^`]*`')
        if [ -z "$sentence" ]; then
            fail deciding-line "$file" 'the first step must name its deciding line in a sentence starting "Deciding line:"'
        elif [ -z "$quoted" ]; then
            fail deciding-line "$file" 'the "Deciding line:" sentence quotes no line in backticks'
        else
            version=$(printf '%s\n' "$quoted" | grep '[0-9]\.[0-9]' | sed -n 1p)
            [ -z "$version" ] || fail deciding-line "$file" "the deciding line quotes a version number: $version"
        fi
    fi
    push=$(awk "$FENCE_AWK"'
        isfence($0) { f = infence; next }
        f && /^[ \t]*git push([ \t]|$)/ { print FNR; exit }' "$path")
    [ -z "$push" ] || fail push-gate "$file" "line $push is a bare git push; make it the last command of the scrub gate (gate && git push) or put it in a script the phase runs"
    hits=$(awk -F'|' -v phases="$phase_numbers" "$FENCE_AWK"'
        function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
        function protect(s,   out, i, c, n, span) {
            out = ""; n = length(s)
            for (i = 1; i <= n; i++) {
                c = substr(s, i, 1)
                if (c == "\\" && substr(s, i + 1, 1) == "|") { out = out "\001"; i++; continue }
                if (c == "`") span = !span
                if (c == "|" && span) { out = out "\001"; continue }
                out = out c
            }
            return out
        }
        function finish() {
            if (!want) return
            if (rows == 0) print "the Retirement search line is followed by no table"
            else if (col && rows < 3) print "the Retirement search table has no rows"
            want = 0
        }
        BEGIN { n = split(phases, p, " "); for (i = 1; i <= n; i++) known[p[i]] = 1 }
        isfence($0) { f = infence; next }
        f { next }
        /^#/ { finish() }
        /^Retirement search/ { finish(); want = 1; rows = 0; col = 0; next }
        want && /^\|/ {
            $0 = protect($0); rows++
            if (rows == 1) {
                for (i = 2; i < NF; i++) if (trim($i) == "Disposition") col = i
                if (!col) { print "the Retirement search table has no Disposition column"; want = 0 }
                next
            }
            if (rows == 2) next
            d = trim($col); gsub(/`/, "", d)
            if (d == "this phase" || d ~ /^not a statement: *[^ ]/) next
            if (d ~ /^[0-9][0-9]$/) { if (!(d in known)) print "row " rows - 2 " names phase " d ", which has no document"; next }
            print "row " rows - 2 " has the disposition \"" d "\"; want a phase number, this phase, or not a statement: with the reason"
            next
        }
        want && rows > 0 { finish() }
        END { finish() }' "$path")
    if [ -n "$hits" ]; then
        while IFS= read -r line; do
            fail retirement-hits "$file" "$line"
        done <<ENDHITS
$hits
ENDHITS
    fi
done

# touched-code: every phase after 00 has the section "Code weaknesses in touched code", holding the word
# none or a table with the columns Location, Weakness, Known from, Fix size and Disposition, whose
# every Disposition cell is "defer to code scan" or "fix in this phase". Whether none is true is for
# the plan review.
for file in $phase_files; do
    base=${file##*/}
    [ "${base%%-*}" != 00 ] || continue
    path="$dir/$file"
    if ! h2 "$path" | grep -qx 'Code weaknesses in touched code'; then
        fail touched-code "$file" 'the phase has no "## Code weaknesses in touched code" section'
        continue
    fi
    hits=$(body "$path" 'Code weaknesses in touched code' | awk -F'|' "$FENCE_AWK"'
        function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
        function protect(s,   out, i, c, n, span) {
            out = ""; n = length(s)
            for (i = 1; i <= n; i++) {
                c = substr(s, i, 1)
                if (c == "\\" && substr(s, i + 1, 1) == "|") { out = out "\001"; i++; continue }
                if (c == "`") span = !span
                if (c == "|" && span) { out = out "\001"; continue }
                out = out c
            }
            return out
        }
        isfence($0) { f = infence; next }
        f { next }
        /^[ \t]*\|/ {
            $0 = protect($0); rows++
            if (rows == 1) {
                last = trim($NF) == "" ? NF - 1 : NF
                for (i = 2; i <= last; i++) { h = trim($i); gsub(/`/, "", h); col[h] = i }
                n = split("Location|Weakness|Known from|Fix size|Disposition", want, "|")
                for (i = 1; i <= n; i++) if (!(want[i] in col)) print "the table has no " want[i] " column"
                disp = col["Disposition"]
                next
            }
            if (rows == 2 || !disp) next
            d = trim($disp); gsub(/`/, "", d)
            if (d != "defer to code scan" && d != "fix in this phase") print "row " rows - 2 " has the disposition \"" d "\"; want defer to code scan or fix in this phase"
            next
        }
        { t = trim($0); gsub(/`/, "", t) }
        t == "none" { none = 1 }
        END {
            if (!none && !rows) print "the section holds neither none nor a table"
            else if (rows && rows < 3) print "the table has no rows; write none instead"
        }')
    if [ -n "$hits" ]; then
        while IFS= read -r line; do
            fail touched-code "$file" "$line"
        done <<ENDHITS
$hits
ENDHITS
    fi
done

exit "$status"
