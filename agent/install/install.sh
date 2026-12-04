#!/bin/sh
set -eu
export LC_ALL=C
unset CDPATH
umask 022

fail() { printf '%s\n' "$2" >&2; exit "$1"; }
usage() {
    fail 2 'Usage: install.sh --target DIR [--detected | --harness ID[,ID…] | --skills-dir DIR]
       [--pointer-dir DIR|none]… [--dry-run] [--yes] [--force PATH]…
       install.sh --target DIR --verify
       install.sh --target DIR --uninstall [--dry-run] [--yes]'
}
lines() { printf '%s\n' "$@" | awk 'NF && !seen[$0]++'; }
has() { printf '%s\n' "$2" | grep -Fqx -e "$1"; }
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
        safe_dirs "$(dirname "$path")" || exit 1
        [ -L "$path" ] || break
        hops="$((hops + 1))"
        [ "$hops" -le 20 ] || exit 1
        link="$(readlink "$path" && printf '.')" || exit 1
        link="${link%"$(printf '\n.')"}"
        case "$link" in
            /*) link="$(relative "$link")" || exit 1 ;;
            *)
                base="$(dirname "$path")"
                while [ "${link#../}" != "$link" ]; do
                    [ "$base" != . ] || exit 1
                    base="$(dirname "$base")"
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
    awk '{gsub(/[^a-zA-Z0-9_.\/-]+/," "); for (i=1;i<=NF;i++) {
        sub(/[.]+$/,"",$i); if ($i ~ /(^|[\/-])skills\/?$/ && $i !~ /^\//) print $i }}' "$1" |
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
            if [ ! -L "$(dirname "$skill")" ] && [ ! -L "$skill" ] && [ -f "$skill" ]; then
                count="$((count + 1))"
            fi
        done
        if [ "$count" -gt 0 ]; then
            printf 'Skills in %s: %s\n' "$dir" "$count"
            found="$(lines "$found" "$real")"
        fi
    done <<PATHS
$(lines "$names" "$folders" "$(cut -d'|' -f4 "$script/harnesses.conf")")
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
    printf 'Primary proposal: %s\nCandidates:\n%s\n' "${proposed:-choose a folder}" "$candidates"
}

# Write paths are validated before checking existence or opening a file.
safe_file() {
    safe_dirs "$(dirname "$1")" && [ ! -L "$1" ] && { [ ! -e "$1" ] || [ -f "$1" ]; } ||
        fail 1 "Unsafe file path: $1"
}
writable_parent() {
    while [ ! -d "$1" ]; do set -- "$(dirname "$1")"; done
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
render() {
    case "$1" in
        skill|docs|config|ignore) cat "$assets/$3" ;;
        pointer)
            awk 'NR==1 && $0!="---" {exit 1} NR>1 && $0=="---" {print; closed=1; exit}
                {print} END {if (!closed) exit 1}' "$assets/$3" || return 1
            sed -e "s|@PRIMARY@|$primary|g" -e "s|@SKILL@|${3#skills/}|g" "$script/pointer-SKILL.md.in" ;;
        readme)
            sed -e "s|@PRIMARY@|$primary|g" -e "s|@POINTERS@|$(printf '%s\n' "$pointer_dirs" | paste -sd, -)|g" \
                -e "s|@LINKED@|$(printf '%s\n' "$linked" | paste -sd, -)|g" -e "s|@VERSION@|$version|g" \
                -e "s|@COMMIT@|$commit|g" "$script/zazzles-README.md.in" ;;
    esac
}
plan_file() {
    hash="$(file_state "$2")" || exit 1
    content="$(render "$1" "$2" "$3" && printf '.')" || fail 1 "Cannot render: $2"
    content="${content%.}"
    next="$(printf '%s' "$content" | sha)" || exit 1
    next="${next%% *}"
    action=write
    if [ "$hash" = "$next" ]; then
        action=adopt
    elif [ "$hash" != missing ] && ! has "$2" "$forced"; then
        fail 1 "Conflict at $2. To replace it, pass --force $2."
    fi
    if [ "$action" = write ]; then writable_parent "$(dirname "$2")"; fi
    printf '%s %s\n' "$action" "$2"
    plan="$plan
$2|$1|$next|$action|$3|$hash"
}
json_array() {
    printf '%s\n' "$1" | awk 'BEGIN {printf "["} NF {printf "%s\"%s\"", sep, $0; sep=", "}
        END {print "]"}'
}
write_manifest() {
    printf '{\n  "schema": "zazzles.agent.manifest/v1",\n  "version": "%s",\n' "$version"
    printf '  "source_commit": "%s",\n  "installed_at": "%s",\n  "primary": "%s",\n' \
        "$commit" "$(date -u +'%Y-%m-%dT%H:%M:%SZ')" "$primary"
    printf '  "pointer_dirs": %s,\n  "linked_dirs": %s,\n  "skills": %s,\n  "harnesses": %s,\n' \
        "$(json_array "$pointer_dirs")" "$(json_array "$linked")" "$(json_array "$skills")" "$(json_array "$selected")"
    printf '  "files": [\n'
    printf '%s\n' "$plan" | sort | awk -F'|' 'NF {
        kind=$2; if (kind=="readme" || kind=="ignore") kind="zazzles"
        printf "%s    {\"path\": \"%s\", \"sha256\": \"%s\", \"kind\": \"%s\"}", sep, $1, $3, kind
        sep=",\n" } END {print "\n  ]\n}"}'
}
prepare_install() {
    paths="$(asset_files skills)" || fail 1 'Invalid skill asset path.'
    skills=
    while IFS= read -r source; do
        case "$source" in skills/*/SKILL.md)
            name="${source#skills/}"; name="${name%/SKILL.md}"
            case "$name" in */*) continue ;; esac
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
    commit="$(git -C "$script" rev-parse --verify HEAD 2>/dev/null || printf unknown)"
    while IFS= read -r source; do
        name="${source#skills/}"; name="${name%%/*}"
        has "$name" "$skills" || fail 1 "Missing skill header: $name"
        plan_file skill "$primary/${source#skills/}" "$source"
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
    plan_file readme .zazzles/README.md ''
    safe_file .zazzles/config.json
    if [ ! -f .zazzles/config.json ]; then
        plan_file config .zazzles/config.json zazzles/config.json
    fi
    plan_file ignore .zazzles/runs/.gitignore zazzles/runs.gitignore
    if [ -d "$assets/zazzles/docs" ]; then
        docs="$(asset_files zazzles/docs)" || fail 1 'Invalid documentation asset path.'
        while IFS= read -r source; do
            [ -z "$source" ] || plan_file docs ".$source" "$source"
        done <<DOCS
$docs
DOCS
    fi
}

target= mode=install choice= flags= pointers_flag= forced= dry= yes=
script="$(cd -P "$(dirname "$0")" && pwd)"
assets="$script/../assets"
while [ "$#" -gt 0 ]; do
    case "$1" in
        --target|--from|--harness|--skills-dir|--pointer-dir|--force)
            [ "$#" -ge 2 ] && [ -n "$2" ] || usage ;;
    esac
    case "$1" in
        --target) target="$2"; shift ;;
        --from) assets="$2"; shift ;;
        --detected|--harness|--skills-dir)
            [ -z "$choice" ] || usage
            choice="$1"
            if [ "$1" != --detected ]; then flags="$2"; shift; fi ;;
        --pointer-dir) pointers_flag="$(lines "$pointers_flag" "$2")"; shift ;;
        --force) forced="$(lines "$forced" "$2")"; shift ;;
        --verify|--uninstall) [ "$mode" = install ] || usage; mode="${1#--}" ;;
        --dry-run) dry=1 ;;
        --yes) yes=1 ;;
        *) usage ;;
    esac
    shift
done
[ -n "$target" ] || usage
assets="$(cd -P "$assets" && pwd)" || fail 2 'Asset folder is unavailable.'
case "$target" in /*) ;; *) target="./$target" ;; esac
cd -P "$target" || fail 2 'Target must be an existing directory.'
root="$(pwd -P)"
tty=
if [ -t 0 ] || [ "${ZAZZLES_INSTALL_ASSUME_TTY:-0}" = 1 ]; then tty=1; fi
if [ "$mode" = install ]; then
    inspect
    selected="$detected"
    pointers="$(lines "$found" "$defaults")"
    primary=
    case "$choice" in
        --detected) primary="$proposed" ;;
        --harness) choose_harnesses "$flags" ;;
        --skills-dir) primary="$flags"; pointers= ;;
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
    manifest_before="$(file_state .zazzles/manifest.json)" || exit 1
    if [ "$manifest_before" != missing ]; then fail 1 'Existing manifest requires update.'; fi
    plan=
    prepare_install
    printf 'write .zazzles/manifest.json\n'
fi
if [ -n "$dry" ]; then exit 0; fi
if [ -z "$yes" ]; then
    [ -n "$tty" ] || fail 2 'Confirm the plan with --yes.'
    printf 'Apply this plan? [y/N] '
    IFS= read -r answer || exit 2
    case "$answer" in y|Y|yes|YES) ;; *) exit 2 ;; esac
fi

[ "$mode" = install ] || fail 2 'Expected install mode.'
safe_dirs .zazzles || fail 1 'Unsafe staging directory.'
mkdir -p .zazzles
stage=.zazzles/.install-lock
mkdir "$stage" || fail 1 'Another installation is active.'
trap 'rm -rf "$stage"' 0
trap 'exit 1' HUP INT TERM
[ "$(file_state .zazzles/manifest.json)" = "$manifest_before" ] || fail 1 'Manifest changed since planning.'
while IFS='|' read -r path kind expected action source previous; do
    [ -n "$path" ] || continue
    [ "$(file_state "$path")" = "$previous" ] || fail 1 "Target changed: $path"
    [ "$action" = write ] || continue
    mkdir -p "$stage/${path%/*}"
    render "$kind" "$path" "$source" > "$stage/$path"
    hash="$(sha < "$stage/$path")"
    [ "${hash%% *}" = "$expected" ] || fail 1 "Assets changed: $path"
done <<PLAN
$plan
PLAN
write_manifest > "$stage/manifest.json"
while IFS='|' read -r path kind expected action source previous; do
    [ "$action" = write ] || continue
    [ "$(file_state "$path")" = "$previous" ] || fail 1 "Target changed: $path"
    mkdir -p "${path%/*}"
    mv -f "$stage/$path" "$path"
done <<PLAN
$plan
PLAN
safe_file .zazzles/manifest.json
mv -f "$stage/manifest.json" .zazzles/manifest.json
