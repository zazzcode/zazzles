#!/bin/sh
set -eu
export LC_ALL=C
unset CDPATH
umask 022

fail() { printf '%s\n' "$2" >&2; exit "$1"; }
usage() {
    fail 2 'Usage: install.sh --target DIR [--detected | --harness ID[,ID…] | --skills-dir DIR]
       [--pointer-dir DIR|none]… [--workflow-preview] [--dry-run] [--yes] [--force PATH]…
       [--source-commit HEX]   (7-40 lowercase hex digits; otherwise the script'"'"'s Git
                                checkout, then agent/SOURCE_COMMIT, then "unknown")
       install.sh --target DIR --verify
       install.sh --target DIR --uninstall [--dry-run] [--yes]'
}
valid_commit() {
    case "$1" in ''|*[!0-9a-f]*) return 1 ;; esac
    [ "${#1}" -ge 7 ] && [ "${#1}" -le 40 ]
}
source_commit() {
    if [ -n "$source_flag" ]; then printf '%s\n' "$source_flag"; return; fi
    if value="$(GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$script" rev-parse --verify HEAD 2>/dev/null)" &&
        valid_commit "$value"; then
        printf '%s\n' "$value"; return
    fi
    if [ ! -L "$script/../SOURCE_COMMIT" ] && [ -f "$script/../SOURCE_COMMIT" ]; then
        value="$(sed -n '1p' "$script/../SOURCE_COMMIT" | tr -d '\r')"
        valid_commit "$value" || fail 1 'Invalid agent/SOURCE_COMMIT.'
        printf '%s\n' "$value"; return
    fi
    printf 'unknown\n'
}
lines() { printf '%s\n' "$@" | awk 'NF && !seen[$0]++'; }
has() { printf '%s\n' "$2" | grep -Fqx -e "$1"; }
parent_dir() {
    case "$1" in */*) printf '%s\n' "${1%/*}" ;; *) printf '.\n' ;; esac
}
normalize() {
    printf '%s\n' "$1" | awk -F/ '
        NR != 1 || /[^a-zA-Z0-9_.\/-]/ { invalid=1; next }
        { for (i=1; i<=NF; i++) {
            if ($i == "" || $i == ".") continue
            if ($i == "..") { if (!n) invalid=1; else n--; continue }
            parts[++n]=$i
        }}
        END { if (invalid || !n) exit 1
              for (i=1; i<=n; i++) printf "%s%s", (i==1 ? "" : "/"), parts[i]
              print "" }'
}
relative() {
    case "$1" in
        "$root/"*) printf '%s\n' "${1#"$root/"}" ;;
        /*) return 1 ;;
        *) printf '%s\n' "$1" ;;
    esac
}
skill_path() {
    top="$(printf '%s' "${1%%/*}" | tr '[:upper:]' '[:lower:]')"
    case "$top" in ''|.git|.zazz|.zazzles|agents.md|claude.md|contributing.md|.cursorrules) return 1 ;; esac
}
safe_dirs() {
    [ "$1" = . ] && return 0
    if [ "${1%/*}" != "$1" ]; then safe_dirs "${1%/*}" || return 1; fi
    [ ! -L "$1" ] && { [ ! -e "$1" ] || [ -d "$1" ]; }
}
resolve_dir() (
    path="$1"
    hops=0
    while :; do
        safe_dirs "$(parent_dir "$path")" || exit 1
        [ -L "$path" ] || break
        hops="$((hops + 1))"
        [ "$hops" -le 20 ] || exit 1
        link="$(readlink "$path" && printf '.')" || exit 1
        link="${link%"$(printf '\n.')"}"
        case "$link" in
            /*) link="$(relative "$link")" || exit 1 ;;
            *)
                base="$(parent_dir "$path")"
                while [ "${link#../}" != "$link" ]; do
                    [ "$base" != . ] || exit 1
                    base="$(parent_dir "$base")"
                    link="${link#../}"
                done
                link="$base/$link" ;;
        esac
        case "$link/" in */../*) exit 1 ;; esac
        path="$(normalize "$link")" && skill_path "$path" || exit 1
    done
    safe_dirs "$path" || exit 1
    if [ "$1" != "$path" ]; then [ -d "$path" ] || exit 1; fi
    printf '%s\n' "$path"
)
rule_paths() {
    [ ! -L "$1" ] && [ -f "$1" ] || return 0
    awk '{gsub(/`skills`/," skills/ "); gsub(/[^a-zA-Z0-9_.\/-]+/," "); for (i=1;i<=NF;i++) {
        sub(/[.]+$/,"",$i); if (($i=="skills/" || $i ~ /[\/-]skills\/?$/) && $i !~ /^\//) print $i }}' "$1" |
    while IFS= read -r name; do
        normalize "$name" || :
    done | sort -u
}
harness_dir() { awk -F'|' -v id="$1" '$1==id { print $4 }' "$script/harnesses.conf"; }
choose_harnesses() {
    ids="$1"
    selected=
    pointers=
    while [ -n "$ids" ]; do
        id="${ids%%,*}"
        case "$id" in ''|[!a-z]*|*[!a-z0-9-]*) fail 2 "Invalid harness ID: $id" ;; esac
        folder="$(harness_dir "$id")"
        [ -n "$folder" ] || fail 2 "Unknown harness: $id"
        selected="$(lines "$selected" "$id")"
        pointers="$(lines "$pointers" "$folder")"
        [ "$ids" != "$id" ] || break
        ids="${ids#*,}"
        [ -n "$ids" ] || fail 2 'Expected a harness after comma.'
    done
    primary="$(printf '%s\n' "$pointers" | sed -n '1p')"
    if has .agents/skills "$pointers"; then primary=.agents/skills; fi
}
register_dir() {
    dir="$(relative "$1")" && dir="$(normalize "$dir")" && skill_path "$dir" || fail 2 "Invalid skill folder: $1"
    real="$(resolve_dir "$dir")" || fail 1 "Unsafe skill folder: $dir"
    if [ "$real" != "$dir" ]; then aliases="$(lines "$aliases" "$dir|$real")"; fi
}
inspect() {
    found= named= detected= defaults= aliases=
    while IFS='|' read -r id label markers folder status; do
        [ -n "$id" ] || continue
        first="${markers%%,*}"
        second="${markers#*,}"
        if { [ ! -L "$first" ] && [ -d "$first" ]; } ||
            { [ "$first" != "$second" ] && [ ! -L "$second" ] && [ -f "$second" ]; }; then
            printf 'Detected %s (%s)\n' "$id" "$markers"
            detected="$(lines "$detected" "$id")"
            defaults="$(lines "$defaults" "$folder")"
        fi
    done < "$script/harnesses.conf"
    names="$(lines "$(rule_paths AGENTS.md)" "$(rule_paths CLAUDE.md)")"
    folders="$(find . \( -name .git -o -name .zazzles -o -name node_modules -o -name vendor \
        -o -name .venv -o -name venv -o -path './*/*/*/*' \) -prune \
        -o -name skills \( -type d -o -type l \) -print | sed 's|^./||' | sort)"
    while IFS= read -r candidate; do
        [ -n "$candidate" ] || continue
        register_dir "$candidate"
        if has "$dir" "$names" && [ -d "$real" ]; then
            printf 'Named in repository rules: %s\n' "$dir"
            named="$(lines "$named" "$real")"
        fi
        count=0
        for skill in "$real"/*/SKILL.md; do
            if [ ! -L "$(parent_dir "$skill")" ] && [ ! -L "$skill" ] && [ -f "$skill" ]; then
                count="$((count + 1))"
            fi
        done
        if [ "$count" -gt 0 ]; then
            printf 'Skills in %s: %s\n' "$dir" "$count"
            found="$(lines "$found" "$real")"
        fi
    done <<PATHS
$(lines "$names" "$folders" "$(cut -d'|' -f4 "$script/harnesses.conf")" "$(manifest_values linked_dirs)")
PATHS
    candidates="$(lines "$found" "$named" "$defaults")"
    proposed=
    case "$found" in
        '') proposed="${named:-$(printf '%s\n' "$defaults" | sed -n '1p')}" ;;
        *'
'*) proposed="$(printf '%s\n' "$found" | while IFS= read -r folder; do
            if has "$folder" "$named"; then printf '%s\n' "$folder"; fi
        done)" ;;
        *) proposed="$found" ;;
    esac
    case "$proposed" in *'
'*) proposed= ;; esac
    if [ -n "$installed_primary" ]; then proposed="$installed_primary"; fi
    # An explicit folder choice settles the primary before any detection.
    note=
    case "$choice" in
        --harness) proposed="$(choose_harnesses "$flags" >/dev/null && printf '%s\n' "$primary")" || exit 2
            note=" (from --harness $flags)" ;;
        --skills-dir) proposed="$flags"; note=' (from --skills-dir)' ;;
    esac
    printf 'Primary proposal: %s%s\nCandidates:\n%s\n' "${proposed:-choose a folder}" "$note" "$candidates"
}

# Write paths are validated before checking existence or opening a file.
safe_file() {
    safe_dirs "$(parent_dir "$1")" && [ ! -L "$1" ] && { [ ! -e "$1" ] || [ -f "$1" ]; } ||
        fail 1 "Unsafe file path: $1"
}
writable_parent() {
    while [ ! -d "$1" ]; do set -- "$(parent_dir "$1")"; done
    [ -w "$1" ] && [ -x "$1" ] || fail 1 "Unwritable directory: $1"
}
sha() {
    if command -v sha256sum >/dev/null 2>&1; then sha256sum; return; fi
    command -v shasum >/dev/null 2>&1 || fail 1 'Install sha256sum or shasum to calculate file hashes.'
    shasum -a 256
}
file_state() {
    safe_file "$1"
    if [ ! -f "$1" ]; then printf 'missing\n'; return; fi
    result="$(sha < "$1")" || return 1
    printf '%s\n' "${result%% *}"
}
asset_files() (
    cd "$assets"
    find "$@" -exec sh -c '
        for path do
            case "$path" in *[!a-zA-Z0-9_./-]*) exit 1 ;; esac
            [ ! -L "$path" ] && { [ -f "$path" ] || [ -d "$path" ]; } || exit 1
            if [ -f "$path" ]; then printf "%s\n" "$path"; fi
        done' sh {} +
)
# Use literal substitution so Markdown, paths and multiline values are data.
template() {
    awk '{
        out=""
        while (match($0, /@[A-Z_]+@/)) {
            key=substr($0,RSTART+1,RLENGTH-2)
            out=out substr($0,1,RSTART-1) ENVIRON[key]
            $0=substr($0,RSTART+RLENGTH)
        }
        print out $0
    }' "$@"
}
format_folders() {
    printf '%s\n' "$1" | awk 'NF {printf "%s`%s`", sep, $0; sep=", "} END {print ""}'
}
active_harnesses() {
    if [ -n "$selected" ]; then return; fi
    while IFS='|' read -r id label markers folder status; do
        if [ "$id" = codex ] && has agents "$selected"; then continue; fi
        if has "$folder" "$visible_folders"; then selected="$(lines "$selected" "$id")"; fi
    done < "$script/harnesses.conf"
    selected="${selected:-agents}"
}
section_has_folders() {
    # The folder list holds newlines, which BSD awk rejects in an -v assignment, so pass it by environment.
    printf '%s\n' "$1" | FOLDERS="$visible_folders" awk '
        BEGIN {split(ENVIRON["FOLDERS"], expected, "\n"); for (i in expected) needed[expected[i]]=1}
        {gsub(/[^a-zA-Z0-9_.\/-]+/," "); for (i=1;i<=NF;i++) {
            sub(/[.]+$/,"",$i); sub(/\/$/,"",$i)
            delete needed[$i]
        }}
        END {for (folder in needed) exit 1}'
}
squash() { printf '%s\n' "$1" | tr -s ' \t\n' '   ' | sed 's/^ //; s/ $//'; }
config_note() {
    # A kept config is the team's. List default keys it lacks; never edit it.
    [ -f .zazzles/config.json ] && [ ! -L .zazzles/config.json ] && [ -f "$assets/zazzles/config.json" ] || return 0
    missing_keys="$(awk '/^ *"[a-z_0-9]+": *[{]/ {
            top=$1; gsub(/[":]/, "", top); rest=$0; sub(/^[^{]*[{]/, "", rest); n=split(rest, parts, ",")
            for (i=1; i<=n; i++) if (match(parts[i], /"[a-z_0-9]+":/)) print top "." substr(parts[i], RSTART+1, RLENGTH-3)}' "$assets/zazzles/config.json" |
        while IFS= read -r key; do
            if [ "$key" = checkpoints.scope ] && grep -Fq '"c1_scope"' .zazzles/config.json; then
                continue
            elif [ "$key" = checkpoints.plan_grouping ] && grep -Fq '"c2_grouping"' .zazzles/config.json; then
                continue
            fi
            grep -Fq "\"${key#*.}\"" .zazzles/config.json || printf '%s ' "$key"
        done)"
    if [ -n "$missing_keys" ]; then
        printf 'Note: the kept .zazzles/config.json lacks these default keys: %s. An absent key means its default.\n' "${missing_keys% }"
    fi
}
rule_item() {
    # An existing non-regular rule path supplies no readable rules. The
    # installer leaves it alone, and a recommendation never follows it.
    [ ! -L "$1" ] || return 0
    if [ -z "$2" ] && [ ! -f "$1" ]; then return 0; fi
    status=recommended
    detail='Add the section below.'
    section=
    if [ -f "$1" ]; then
        section="$(awk '/^## Dependency remediation \(Zazzles\)$/ {show=1; print; next}
            show && /^#{1,2} / {exit} show {print}' "$1")"
    else
        detail='Create the file with the section below.'
    fi
    if [ -n "$section" ]; then
        if printf '%s\n' "$section" | grep -Fq "Get the committer's answer at the skill's checkpoints before changing a dependency"; then
            status=update; detail='Replace the older checkpoint wording with the section below.'
        elif section_has_folders "$section"; then
            if [ "$(squash "$section")" = "$(squash "$rule_section")" ]; then
                status=done; detail='The section already lists the installed folders.'
            else
                status=update; detail='Replace the existing Zazzles section with the section below: its wording is from an earlier revision.'
            fi
        else
            status=update; detail='Replace the existing Zazzles section with the section below.'
        fi
    elif [ "$1" = CLAUDE.md ] && [ -f "$1" ] && [ -n "$agents_status" ] &&
        [ "$(awk '{$1=$1; if (NF) print}' "$1")" = @AGENTS.md ]; then
        return
    else
        stale=
        while IFS= read -r folder; do
            if [ -n "$folder" ] && ! has "$folder" "$visible_folders"; then stale="$(lines "$stale" "$folder")"; fi
        done <<RULE_PATHS
$(rule_paths "$1")
RULE_PATHS
        if [ -n "$stale" ]; then
            status=required
            detail="The rules list $(format_folders "$stale"). Add the section below to identify the Zazzles folders too."
        elif [ -n "$2" ]; then
            while IFS= read -r folder; do
                if ! has "$folder" "$visible_folders"; then
                    status=required
                    detail='Add the section below so the coding agent can find the skills.'
                fi
            done <<HARNESS_PATHS
$2
HARNESS_PATHS
        fi
        if [ "$status" = recommended ] && [ "$1" = CLAUDE.md ] && [ ! -f "$1" ] && [ -n "$agents_status" ]; then
            detail='Create the file with this import on its own line: `@AGENTS.md`.'
        fi
    fi
    if [ "$1" = AGENTS.md ]; then agents_status="$status"; fi
    recommendations="$(lines "$recommendations" "- \`$1\` — **$status**. $detail")"
    # The plan has no section to point at, so name the file that carries it.
    printf '%s — %s. %s\n' "$1" "$status" \
        "$(printf '%s\n' "$detail" | sed 's|the section below|the Zazzles section shown in .zazzles/agent-rules.md|')"
    case "$status" in required|recommended) rule_files="$(lines "$rule_files" "$1")" ;; esac
    case "$status" in required) required_rules=1 ;; recommended) recommended_rules=1 ;; esac
}
prepare_guides() {
    visible_folders="$(lines "$primary" "$pointer_dirs" "$linked")"
    active_harnesses
    folder_names="$(format_folders "$visible_folders")"
    rule_section="$(FOLDERS="$folder_names" template "$script/rules-section.md.in")"
    agents_native= claude_native= agents_status= recommendations= required_rules= recommended_rules=
    checks= skill_list= rule_files=
    while IFS= read -r id; do
        folder="$(harness_dir "$id")"
        label="$(awk -F'|' -v id="$id" '$1==id {print $2}' "$script/harnesses.conf")"
        example=
        case "$id" in
            claude) claude_native="$folder" ;;
            *)
                agents_native="$(lines "$agents_native" "$folder")"
                if [ "$id" = agents ]; then example=' (for example, Codex)'; fi ;;
        esac
        checks="$checks
For **$label**$example, open a new session at the repository root and paste:

\`\`\`text
List the available skill names that start with zazzles-.
\`\`\`
"
    done <<HARNESSES
$selected
HARNESSES
    if ! has .claude/skills "$visible_folders"; then
        checks="$checks
Claude Code finds project skills only in \`.claude/skills/\`, which this install does not use. To
use the skills with Claude Code, rerun the installer with \`--pointer-dir .claude/skills\` added.
Repeat \`--pointer-dir\` for each other pointer folder you want to keep.
"
    fi
    rule_item AGENTS.md "$agents_native"
    rule_item CLAUDE.md "$claude_native"
    # A project with a nonstandard primary has at least one actionable item.
    recommendations="${recommendations:-No changes to the repository rules are needed.}"
    while IFS= read -r skill; do skill_list="$(lines "$skill_list" "- \`$skill\`")"; done <<SKILLS
$skills
SKILLS
    rule_early= rule_late=
    if [ -n "$required_rules" ]; then
        rule_early="$(rule_step 'This step is required before checking skill discovery.')"
    elif [ -n "$recommended_rules" ]; then
        rule_late="$(rule_step 'This step is recommended to help your agent find the right skill.')"
    fi
}
rule_step() {
    staging="$(printf '%s\n' "$rule_files" | awk 'NF {printf "%s```sh\ngit add -- %s\n```\n", sep, $0; sep="\n"}')"
    sed -n '/^@RULE_STEP@$/,$p' "$script/SETUP.md.in" | sed '1d' |
        RULE_NOTICE="$1" RULE_STAGING="$staging" template
}
asset_path() {
    case "$1" in
        skills/zazzles-remediation-workflow-preview/*)
            if [ -n "$preview" ]; then
                printf '%s/%s\n' "$assets/workflow-preview" "$1"
                return
            fi ;;
    esac
    printf '%s/%s\n' "$assets" "$1"
}
render() {
    local_asset="$(asset_path "$3")"
    case "$1" in
        runtime) cat "$runtime/$3" ;;
        skill|docs|config|ignore)
            [ ! -L "$local_asset" ] && [ -f "$local_asset" ] && cat "$local_asset" ;;
        pointer)
            awk 'NR==1 && $0!="---" {exit 1} NR>1 && $0=="---" {print; closed=1; exit}
                {print} END {if (!closed) exit 1}' "$local_asset" || return 1
            sed -e "s|@PRIMARY@|$primary|g" -e "s|@SKILL@|${3#skills/}|g" "$script/pointer-SKILL.md.in" ;;
        rules)
            RECOMMENDATIONS="$recommendations" RULE_SECTION="$rule_section" template "$script/agent-rules.md.in" ;;
        setup)
            # Drop blank lines left at the end of the file by the template.
            sed '/^@RULE_STEP@$/,$d' "$script/SETUP.md.in" | awk 'NF {for (; blank > 0; blank--) print ""; print; next} {blank++}' |
                ADD_PATHS="$(printf '%s\n' "$visible_folders" .zazzles | paste -sd' ' -)" \
                PREVIEW_NOTE="$preview_note" REQUIRED_RULES="$rule_early" RECOMMENDED_RULES="$rule_late" SKILL_CHECKS="$checks" \
                SKILL_COUNT="$(printf '%s\n' "$skills" | awk 'END {print NR}')" SKILL_LIST="$skill_list" template ;;
        readme)
            sed -e "s|@PREVIEW_UPDATE@|$preview_update|g" -e "s|@PRIMARY@|$primary|g" -e "s|@POINTERS@|$(printf '%s\n' "$pointer_dirs" | paste -sd, -)|g" \
                -e "s|@LINKED@|$(printf '%s\n' "$linked" | paste -sd, -)|g" -e "s|@VERSION@|$version|g" \
                -e "s|@COMMIT@|$commit|g" "$script/zazzles-README.md.in" | sed -e 's/[[:space:]]*$//' -e '/^- [A-Za-z][A-Za-z ]*:$/d' ;;
    esac
}
private_runtime() {
    [ -x "$1" ] && [ "$(find "./$1" -type f -user "$(id -u)" -perm 0700 -print)" = "./$1" ]
}
plan_file() {
    hash="$(file_state "$2")" || exit 1
    recorded="$(old_hash "$2")"
    if [ "$hash" != missing ] && [ -n "$recorded" ] && { [ "$hash" != "$recorded" ] || [ "$1" = config ]; }; then
        if { [ "$1" = runtime ] || [ "$2" = .zazzles/bin/.gitignore ]; } && [ "$hash" != "$recorded" ]; then
            fail 1 "Modified runtime file. Preserve local changes and restore the installed tool: $2"
        fi
        action=keep
        if [ "$hash" != "$recorded" ]; then action='keep locally modified'; fi
        add_plan "$2" "$1" "$recorded" "$action" "$3" "$hash"
        return
    fi
    if [ "$1" = runtime ]; then
        next="$(sha < "$runtime/$3")" || exit 1
    else
        content="$(render "$1" "$2" "$3" && printf '.')" || fail 1 "Cannot render: $2"
        content="${content%.}"
        next="$(printf '%s' "$content" | sha)" || exit 1
    fi
    next="${next%% *}"
    action=write
    if [ "$hash" = "$next" ] && { [ "$1" != runtime ] || private_runtime "$2"; }; then
        action=adopt
    elif [ "$hash" != missing ] && [ -z "$recorded" ] && ! has "$2" "$forced"; then
        fail 1 "Conflict at $2. To replace it, pass --force $2."
    fi
    add_plan "$2" "$1" "$next" "$action" "$3" "$hash"
}
add_plan() {
    case "$4" in write|remove) writable_parent "$(parent_dir "$1")" ;; esac
    printf '%s %s\n' "$4" "$1"
    plan="$plan
$1|$2|$3|$4|$5|$6"
}
old_hash() { printf '%s\n' "$old_files" | awk -F'|' -v path="$1" '$1==path {print $2}'; }
manifest_values() { printf '%s\n' "$manifest_data" | awk -F'|' -v key="$1" '$1==key {print $2}'; }
read_manifest() {
    # The manifest schema uses ASCII strings, arrays, and file records. Tokenize
    # that subset of JSON without evaluating any data or accepting escaped paths.
    awk '
        function bad() {exit 1}
        function space() {sub(/^[[:space:]]+/, "", data)}
        function take(c) {space(); if (substr(data,1,1)!=c) bad(); data=substr(data,2)}
        function str(  s) {
            space()
            if (!match(data,/^"[a-zA-Z0-9_.\/+: -]*"/)) bad()
            s=substr(data,2,RLENGTH-2); data=substr(data,RLENGTH+1)
            if (s ~ / /) bad()
            return s
        }
        function extra(end) {
            space()
            if (substr(data,1,1)==end) {take(end); return 0}
            take(","); return 1
        }
        function path_ok(p) {
            return p ~ /^[a-zA-Z0-9_.\/-]+$/ && p !~ /(^|\/)\.{1,2}(\/|$)|^\/|\/$|\/\//
        }
        function skill_root(p,  a) {
            split(tolower(p),a,"/")
            return path_ok(p) && a[1] !~ /^(\.git|\.zazz|\.zazzles|agents\.md|claude\.md|contributing\.md|\.cursorrules)$/
        }
        function file_ok(path,kind,  folder,p,s) {
            if (!path_ok(path)) return 0
            if (kind=="config") return path==".zazzles/config.json"
            if (kind=="runtime") return preview && path ~ /^\.zazzles\/bin\/(audit|native-candidate|native-candidate\.bin)$/
            if (kind=="docs") return index(path,".zazzles/docs/")==1
            if (kind=="zazzles" && path==".zazzles/bin/.gitignore") return preview
            if (kind=="zazzles") return path ~ /^\.zazzles\/(README\.md|SETUP\.md|agent-rules\.md|runs\/\.gitignore|ephemeral\/\.gitignore)$/
            for (folder in folders) {
                if (folders[folder]!=kind || index(path,folder "/")!=1) continue
                p=substr(path,length(folder)+2); split(p,s,"/")
                if ((s[1] in skills) && p!=s[1] && (kind=="skill" || p==s[1] "/SKILL.md")) return 1
            }
            return 0
        }
        function record(  key,fields) {
            take("{")
            do {
                key=str(); take(":")
                if (key !~ /^(path|sha256|kind)$/ || key in fields) bad()
                fields[key]=str()
            } while (extra("}"))
            if (length(fields["sha256"])!=64 || fields["sha256"] ~ /[^a-f0-9]/ ||
                fields["path"] in hashes) bad()
            hashes[fields["path"]]=fields["sha256"]; kinds[fields["path"]]=fields["kind"]
        }
        function array(key,  s) {
            take("["); space()
            if (substr(data,1,1)=="]") {take("]"); return}
            do {
                if (key=="files") {record(); continue}
                s=str()
                if ((key SUBSEP s) in values) bad()
                values[key,s]=1
                print key "|" s
            } while (extra("]"))
        }
        {data=data $0 "\n"}
        END {
            take("{")
            do {
                key=str(); take(":")
                if (key in seen) bad()
                seen[key]=1
                if (key ~ /^(pointer_dirs|linked_dirs|skills|harnesses|created_dirs|files)$/) array(key)
                else if (key ~ /^(schema|version|source_commit|installed_at|primary)$/) meta[key]=str()
                else bad()
            } while (extra("}"))
            space()
            preview=(meta["schema"]=="zazzles.agent.manifest/v2")
            if (preview && (kinds[".zazzles/bin/audit"]!="runtime" || kinds[".zazzles/bin/native-candidate"]!="runtime" ||
                kinds[".zazzles/bin/native-candidate.bin"]!="runtime" || kinds[".zazzles/bin/.gitignore"]!="zazzles")) bad()
            if (length(data) || (!preview && meta["schema"]!="zazzles.agent.manifest/v1") || !skill_root(meta["primary"]) ||
                !meta["version"] || !meta["source_commit"] || !meta["installed_at"] || !seen["files"]) bad()
            print "primary|" meta["primary"]
            print "version|" meta["version"]
            print "source_commit|" meta["source_commit"]
            folders[meta["primary"]]="skill"
            for (v in values) {
                split(v,a,SUBSEP)
                if (a[1]=="pointer_dirs" || a[1]=="linked_dirs") {
                    if (!skill_root(a[2]) || a[2] in folders) bad()
                    if (a[1]=="pointer_dirs") folders[a[2]]="pointer"
                }
                if (a[1]=="skills") {
                    if (a[2] !~ /^[a-z0-9]+(-[a-z0-9]+)*$/) bad()
                    skills[a[2]]=1
                }
                if (a[1]=="harnesses" && a[2] !~ /^[a-z][a-z0-9-]*$/) bad()
                if (a[1]=="created_dirs" && !path_ok(a[2])) bad()
            }
            for (path in hashes) {
                if (!file_ok(path,kinds[path])) bad()
                print "file|" path "|" hashes[path] "|" kinds[path]
                while (sub(/\/[^\/]+$/, "", path)) parents[path]=1
            }
            for (v in values) {
                split(v,a,SUBSEP)
                if (a[1]=="created_dirs" && !(a[2] in parents) && a[2]!=".zazzles") bad()
            }
        }' "$1"
}
json_array() {
    printf '%s\n' "$1" | awk 'BEGIN {printf "["} NF {printf "%s\"%s\"", sep, $0; sep=", "}
        END {print "]"}'
}
write_manifest() {
    schema=v1
    if [ -n "$preview" ]; then schema=v2; fi
    printf '{\n  "schema": "zazzles.agent.manifest/%s",\n  "version": "%s",\n' "$schema" "$version"
    printf '  "source_commit": "%s",\n  "installed_at": "%s",\n  "primary": "%s",\n' \
        "$commit" "$(date -u +'%Y-%m-%dT%H:%M:%SZ')" "$primary"
    printf '  "pointer_dirs": %s,\n  "linked_dirs": %s,\n  "skills": %s,\n  "harnesses": %s,\n' \
        "$(json_array "$pointer_dirs")" "$(json_array "$linked")" "$(json_array "$skills")" "$(json_array "$selected")"
    printf '  "created_dirs": %s,\n  "files": [\n' "$(json_array "$owned_dirs")"
    printf '%s\n' "$plan" | sort | awk -F'|' 'NF && $4!="remove" {
        kind=$2; if (kind=="readme" || kind=="ignore" || kind=="setup" || kind=="rules") kind="zazzles"
        printf "%s    {\"path\": \"%s\", \"sha256\": \"%s\", \"kind\": \"%s\"}", sep, $1, $3, kind
        sep=",\n" } END {print "\n  ]\n}"}'
}
prepare_runtime() {
    # Build only from the installer checkout, before writing any target files.
    runtime="$(mktemp -d "${TMPDIR:-/tmp}/zazzles-build.XXXXXXXX")"
    trap 'rm -rf "$runtime"' 0
    runtime="$(cd -P "$runtime" && pwd)"
    (cd "$script/../.." && go build -mod=readonly -buildvcs=false -o "$runtime/" ./agent/cmd/native-candidate ./audit/cmd/audit) ||
        fail 1 'Cannot build preview tools. Check Go and the dependencies of this Zazzles revision.'
    mv "$runtime/native-candidate" "$runtime/native-candidate.bin"
    helper_hash="$(sha < "$runtime/native-candidate.bin")"
    audit_hash="$(sha < "$runtime/audit")"
    HELPER_SHA="${helper_hash%% *}" AUDIT_SHA="${audit_hash%% *}" template "$script/native-launcher.sh.in" > "$runtime/native-candidate"
    printf 'Trusted launcher SHA-256: %s\n' "$(sha < "$runtime/native-candidate" | cut -d' ' -f1)"
    plan_file ignore .zazzles/bin/.gitignore zazzles/ephemeral.gitignore
    for binary in audit native-candidate.bin native-candidate; do
        plan_file runtime ".zazzles/bin/$binary" "$binary"
    done
}
prepare_install() {
    paths="$(asset_files skills)" || fail 1 'Invalid skill asset path.'
    if [ -n "$preview" ]; then
        preview_paths="$(assets="$assets/workflow-preview" asset_files skills/zazzles-remediation-workflow-preview)" ||
            fail 1 'Invalid workflow preview assets.'
        paths="$(lines "$paths" "$preview_paths")"
    fi
    skills=
    while IFS= read -r source; do
        case "$source" in skills/*/SKILL.md)
            name="${source#skills/}"; name="${name%/SKILL.md}"
            case "$name" in */*) continue ;; esac
            printf '%s\n' "$name" | grep -Eq '^[a-z0-9]+(-[a-z0-9]+)*$' || fail 1 "Invalid skill name: $name"
            skills="$(lines "$skills" "$name")" ;; esac
    done <<PATHS
$paths
PATHS
    [ -n "$skills" ] || fail 1 'No skills in the asset tree.'
    linked=
    while IFS='|' read -r alias real; do
        if [ "$real" = "$primary" ]; then linked="$(lines "$linked" "$alias")"; fi
    done <<ALIASES
$aliases
ALIASES
    version="$(cat "$script/../VERSION")"
    case "$version" in ''|*[!a-zA-Z0-9_.-]*) fail 1 'Invalid installer version.' ;; esac
    commit="$(source_commit)" || exit 1
    while IFS= read -r source; do
        name="${source#skills/}"; name="${name%%/*}"
        has "$name" "$skills" || fail 1 "Missing skill header: $name"
        plan_file skill "$primary/${source#skills/}" "$source"
        if [ -n "$preview" ] && [ "$name" = zazzles-remediation-workflow-preview ]; then
            plan_file docs ".zazzles/docs/remediation/${source#skills/*/}" "$source"
        fi
    done <<PATHS
$paths
PATHS
    while IFS= read -r pointer; do
        [ -n "$pointer" ] || continue
        while IFS= read -r name; do
            plan_file pointer "$pointer/$name/SKILL.md" "skills/$name/SKILL.md"
        done <<SKILLS
$skills
SKILLS
    done <<POINTERS
$pointer_dirs
POINTERS
    [ ! -L "$assets/zazzles" ] || fail 1 'Unsafe asset directory.'
    preview_note= preview_update=
    if [ -n "$preview" ]; then
        prepare_runtime
        preview_note='For the workflow preview, start with the [local automation guide](docs/remediation/automation.md) and [operator setup](docs/remediation/operator.md). The planning prompts below describe the default workflow.

'
        preview_update=' --workflow-preview'
    fi
    prepare_guides
    plan_file readme .zazzles/README.md ''
    plan_file setup .zazzles/SETUP.md ''
    plan_file rules .zazzles/agent-rules.md ''
    safe_file .zazzles/config.json
    if [ ! -f .zazzles/config.json ] || [ -n "$(old_hash .zazzles/config.json)" ]; then
        plan_file config .zazzles/config.json zazzles/config.json
    fi
    config_note
    plan_file ignore .zazzles/runs/.gitignore zazzles/runs.gitignore
    plan_file ignore .zazzles/ephemeral/.gitignore zazzles/ephemeral.gitignore
    [ ! -L "$assets/zazzles/docs" ] || fail 1 'Unsafe documentation asset directory.'
    if [ -d "$assets/zazzles/docs" ]; then
        docs="$(asset_files zazzles/docs)" || fail 1 'Invalid documentation asset path.'
        while IFS= read -r source; do
            [ -z "$source" ] || plan_file docs ".$source" "$source"
        done <<DOCS
$docs
DOCS
    fi
}

retain_runtime_ignore() {
    for runtime_name in audit native-candidate native-candidate.bin; do
        runtime_file=".zazzles/bin/$runtime_name"
        runtime_state="$(file_state "$runtime_file")" || exit 1
        if [ "$runtime_state" != missing ] && [ "$runtime_state" != "$(old_hash "$runtime_file")" ]; then return 0; fi
    done
    return 1
}
plan_removal() {
    while IFS='|' read -r path recorded kind; do
        [ -n "$path" ] || continue
        case "$path" in .zazzles/runs/*|.zazzles/ephemeral/*|.zazzles/specs/*) continue ;; esac
        if [ "$mode" = install ] && printf '%s\n' "$plan" | cut -d'|' -f1 | grep -Fxq -e "$path"; then continue; fi
        hash="$(file_state "$path")" || exit 1
        if [ "$path" = .zazzles/bin/.gitignore ] && retain_runtime_ignore; then
            printf 'keep ignore rules for retained runtime files %s\n' "$path"
            continue
        fi
        if [ "$hash" = "$recorded" ]; then
            add_plan "$path" "$kind" "$recorded" remove '' "$hash"
        elif [ "$hash" != missing ]; then
            printf 'keep locally modified %s\n' "$path"
        fi
    done <<OLD_FILES
$old_files
OLD_FILES
}
verify() {
    result=0
    printf 'Installed: %s from %s\n' "$(manifest_values version)" "$(manifest_values source_commit)"
    while IFS='|' read -r path recorded kind; do
        [ -n "$path" ] || continue
        hash="$(file_state "$path")" || exit 1
        if [ "$kind" = runtime ] && [ "$hash" != missing ] && ! private_runtime "$path"; then status=unsafe-mode
        elif [ "$hash" = "$recorded" ]; then status=match
        elif [ "$hash" = missing ]; then status=missing
        else status=modified; fi
        printf '%s %s\n' "$status" "$path"
        if [ "$status" != match ] && [ "$kind" != config ]; then result=1; fi
    done <<OLD_FILES
$old_files
OLD_FILES
    while IFS= read -r folder; do
        [ -n "$folder" ] || continue
        while IFS= read -r name; do
            [ -n "$name" ] || continue
            safe_dirs "$folder/$name" || fail 1 "Unsafe skill folder: $folder/$name"
            if [ ! -d "$folder/$name" ]; then continue; fi
            find "./$folder/$name" ! -type d -exec sh -c '
                known="$1"; shift
                for path do
                    if ! printf "%s\n" "$known" | grep -Fqx -e "${path#./}"; then
                        printf "unknown %s\n" "${path#./}"
                    fi
                done' sh "$known" {} +
        done <<SKILLS
$(manifest_values skills)
SKILLS
    done <<FOLDERS
$(lines "$installed_primary" "$installed_pointers")
FOLDERS
    return "$result"
}
plan_dirs() {
    new_dirs= owned_dirs= obsolete_dirs=
    while IFS='|' read -r path kind expected action source previous; do
        [ -n "$path" ] && [ "$action" != remove ] || continue
        dir="$(parent_dir "$path")"
        while [ "$dir" != . ]; do
            if [ ! -d "$dir" ] && [ "$action" = write ]; then new_dirs="$(lines "$new_dirs" "$dir")"; fi
            if has "$dir" "$prior_dirs" || has "$dir" "$new_dirs"; then owned_dirs="$(lines "$owned_dirs" "$dir")"; fi
            dir="$(parent_dir "$dir")"
        done
    done <<PLAN
$plan
PLAN
    while IFS= read -r dir; do
        case "$dir" in ''|.zazzles/runs|.zazzles/runs/*|.zazzles/ephemeral|.zazzles/ephemeral/*|.zazzles/specs|.zazzles/specs/*) continue ;; esac
        if ! has "$dir" "$owned_dirs"; then obsolete_dirs="$(lines "$obsolete_dirs" "$dir")"; fi
    done <<PRIOR
$prior_dirs
PRIOR
}
prune_dirs() {
    printf '%s\n' "$1" | sort -r | while IFS= read -r dir; do
        [ -n "$dir" ] && safe_dirs "$dir" || continue
        rmdir "./$dir" 2>/dev/null || :
    done
}
cleanup() {
    code="$?"
    trap - 0
    if [ -n "$runtime" ]; then rm -rf "$runtime"; fi
    if [ -z "$committed" ]; then
        while IFS='|' read -r path previous after; do
            [ -n "$path" ] || continue
            current="$(file_state "$path")" || current=unsafe
            [ "$current" != "$previous" ] || continue
            if [ "$current" != "$after" ]; then
                printf 'Changed during rollback: %s. Backups remain in %s.\n' "$path" "$stage" >&2
                exit 1
            elif [ "$previous" = missing ]; then
                rm -f "./$path" || code=1
            elif ! mv -f "$stage/before/$path" "./$path"; then
                printf 'Could not restore %s. Backups remain in %s.\n' "$path" "$stage" >&2
                exit 1
            fi
        done <<APPLIED
$applied
APPLIED
    fi
    if safe_dirs "$stage"; then rm -rf "$stage" || code=1; fi
    if [ -n "$committed" ]; then prune_dirs "$obsolete_dirs"; else prune_dirs "$new_dirs"; fi
    exit "$code"
}
apply_plan() {
    safe_dirs .zazzles || fail 1 'Unsafe staging directory.'
    mkdir -p .zazzles
    stage=.zazzles/.install-lock
    mkdir "$stage" || fail 1 'Another installation is active.'
    applied= committed=
    trap cleanup 0
    trap 'exit 1' HUP INT TERM
    [ "$(file_state .zazzles/manifest.json)" = "$manifest_before" ] || fail 1 'Manifest changed since planning.'
    while IFS='|' read -r path kind expected action source previous; do
        [ -n "$path" ] || continue
        [ "$(file_state "$path")" = "$previous" ] || fail 1 "Target changed: $path"
        # Mirror the whole plan here to catch file/dir and case collisions before writes.
        draft="$stage/next/$path"
        [ ! -e "$draft" ] || fail 1 "Overlapping install paths: $path"
        mkdir -p "$(parent_dir "$draft")"
        if [ "$action" = write ]; then
            render "$kind" "$path" "$source" > "$draft"
            hash="$(sha < "$draft")"
            [ "${hash%% *}" = "$expected" ] || fail 1 "Assets changed: $path"
            if [ "$kind" = runtime ]; then chmod 700 "$draft"; fi
            # A skill script keeps its executable bit; the manifest hashes content only.
            if [ "$kind" = skill ] && [ -x "$(asset_path "$source")" ]; then chmod +x "$draft"; fi
        else
            : > "$draft"
        fi
        case "$action" in write|remove)
            if [ "$previous" != missing ]; then
                mkdir -p "$stage/before/$(parent_dir "$path")"
                cp -p "./$path" "$stage/before/$path"
            fi ;;
        esac
    done <<PLAN
$plan
PLAN
    if [ "$mode" = install ]; then write_manifest > "$stage/manifest.json"; fi
    while IFS='|' read -r path kind expected action source previous; do
        case "$action" in write|remove) ;; *) continue ;; esac
        [ "$(file_state "$path")" = "$previous" ] || fail 1 "Target changed: $path"
        after="$expected"
        if [ "$action" = remove ]; then after=missing; fi
        applied="$path|$previous|$after
$applied"
        if [ "$action" = write ]; then
            mkdir -p "./$(parent_dir "$path")"
            mv -f "$stage/next/$path" "./$path"
        else
            rm "./$path"
        fi
    done <<PLAN
$plan
PLAN
    [ "$(file_state .zazzles/manifest.json)" = "$manifest_before" ] || fail 1 'Manifest changed since planning.'
    if [ "$mode" = install ]; then
        mv -f "$stage/manifest.json" .zazzles/manifest.json
    else
        rm .zazzles/manifest.json
    fi
    committed=1
}

runtime= target= mode=install choice= flags= pointers_flag= forced= dry= yes= source_flag= preview= from_flag=
script="$(cd -P "$(dirname "$0")" && pwd)"
assets="$script/../assets"
while [ "$#" -gt 0 ]; do
    case "$1" in
        --target|--from|--harness|--skills-dir|--pointer-dir|--force|--source-commit)
            [ "$#" -ge 2 ] && [ -n "$2" ] || usage ;;
    esac
    case "$1" in
        --target) target="$2"; shift ;;
        --from) assets="$2"; from_flag=1; shift ;;
        --workflow-preview) preview=1 ;;
        --detected|--harness|--skills-dir)
            [ -z "$choice" ] || usage
            choice="$1"
            if [ "$1" != --detected ]; then flags="$2"; shift; fi ;;
        --pointer-dir) pointers_flag="$(lines "$pointers_flag" "$2")"; shift ;;
        --source-commit) valid_commit "$2" || fail 2 "Invalid --source-commit: expected 7-40 lowercase hex digits."
            source_flag="$2"; shift ;;
        --force) forced="$(lines "$forced" "$2")"; shift ;;
        --verify|--uninstall) [ "$mode" = install ] || usage; mode="${1#--}" ;;
        --dry-run) dry=1 ;;
        --yes) yes=1 ;;
        *) usage ;;
    esac
    shift
done
[ -n "$target" ] || usage
if [ "$mode" = install ]; then
    [ -z "$preview" ] || [ -z "$from_flag" ] || usage
    case "$assets" in /*) ;; *) assets="./$assets" ;; esac
    assets="$(cd -P "$assets" && pwd)" || fail 2 'Asset folder is unavailable.'
elif [ -n "$choice$pointers_flag$forced$source_flag$preview" ] || { [ "$mode" = verify ] && [ -n "$dry$yes" ]; }; then
    usage
fi
case "$target" in /*) ;; *) target="./$target" ;; esac
cd -P "$target" || fail 2 'Target must be an existing directory.'
root="$(pwd -P)"
tty=
if [ -t 0 ] || [ "${ZAZZLES_INSTALL_ASSUME_TTY:-0}" = 1 ]; then tty=1; fi
manifest_before="$(file_state .zazzles/manifest.json)" || exit 1
manifest_data=
if [ "$manifest_before" != missing ]; then
    manifest_data="$(read_manifest .zazzles/manifest.json)" || fail 1 'Invalid installation manifest.'
elif [ "$mode" != install ]; then
    fail 1 'No installation manifest.'
fi
old_files="$(printf '%s\n' "$manifest_data" | sed -n 's/^file|//p' | sort)"
known="$(printf '%s\n' "$old_files" | cut -d'|' -f1)"
installed_primary="$(manifest_values primary)"
installed_pointers="$(manifest_values pointer_dirs)"
prior_dirs="$(manifest_values created_dirs)"
if [ "$mode" = verify ]; then verify; exit "$?"; fi

plan=
if [ "$mode" = install ]; then
    inspect
    if [ -n "$installed_primary" ]; then
        selected="$(manifest_values harnesses)"
        pointers="$installed_pointers"
    else
        selected="$detected"
        pointers="$(lines "$found" "$defaults")"
    fi
    primary=
    case "$choice" in
        --detected) primary="$proposed" ;;
        --harness) choose_harnesses "$flags" ;;
        --skills-dir) primary="$flags"; pointers="$installed_pointers" ;;
        *)
            [ -n "$tty" ] || usage
            if [ -z "$candidates" ]; then
                printf 'Available harnesses (agents recommended):\n'
                awk -F'|' '{printf "[ ] %s (%s)\n", $1, $2}' "$script/harnesses.conf"
                printf 'Enter comma-separated harness IDs, or press Enter to type a folder: '
                IFS= read -r answer || fail 2 'No harness choice confirmed.'
                if [ -n "$answer" ]; then choose_harnesses "$answer"; fi
            fi
            if [ -z "$primary" ]; then
                printf 'Primary skill folder [%s]: ' "${proposed:-choose a folder}"
                IFS= read -r answer || fail 2 'No folder confirmed.'
                primary="${answer:-$proposed}"
            fi
            [ -n "$primary" ] || usage
            printf 'Pointer folders (comma separated, or none) [%s]: ' "$(printf '%s\n' "$pointers" | paste -sd, -)"
            IFS= read -r answer || fail 2 'No pointer choice confirmed.'
            if [ -n "$answer" ]; then pointers_flag="$(printf '%s\n' "$answer" | tr ',' '\n')"; fi ;;
    esac
    [ -n "$primary" ] || usage
    register_dir "$primary"
    primary="$real"
    [ -z "$pointers_flag" ] || pointers="$pointers_flag"
    if [ "$pointers" = none ]; then pointers=; fi
    pointer_dirs=
    while IFS= read -r candidate; do
        [ -n "$candidate" ] || continue
        [ "$candidate" != none ] || usage
        register_dir "$candidate"
        if [ "$real" != "$primary" ]; then pointer_dirs="$(lines "$pointer_dirs" "$real")"; fi
    done <<PATHS
$pointers
PATHS
    printf 'Primary: %s\nPointer folders:\n%s\n' "$primary" "$pointer_dirs"
    if ! has .claude/skills "$(lines "$primary" "$pointer_dirs")" && ! has ".claude/skills|$primary" "$aliases"; then
        printf '%s\n' 'Note: Claude Code discovers project skills only in .claude/skills, which this plan does not write.' \
            '  To use the skills with Claude Code, add --pointer-dir .claude/skills (repeat --pointer-dir for each other pointer folder to keep).'
    fi
    prepare_install
fi
plan_removal
plan_dirs
printf '%s .zazzles/manifest.json\n' "$(if [ "$mode" = install ]; then printf write; else printf remove; fi)"
if [ -n "$dry" ]; then exit 0; fi
if [ -z "$yes" ]; then
    [ -n "$tty" ] || fail 2 'Confirm the plan with --yes.'
    printf 'Apply this plan? [y/N] '
    IFS= read -r answer || exit 2
    case "$answer" in y|Y|yes|YES) ;; *) exit 2 ;; esac
fi

apply_plan
