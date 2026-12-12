#!/bin/sh
set -eu

deny() {
  printf '%s\n' "@TOOL@ launcher: $*" >&2
  exit 1
}

# Resolve each installed directory without accepting a symlink at the two
# managed levels. Trust the checkout and the installed launcher itself.
case $0 in
  */*) dir=${0%/*} ;;
  *) deny "invoke the tool at its target-local path" ;;
esac
[ ! -L "$0" ] && [ ! -L "$dir" ] || deny "unexpected symlink"
parent=${dir%/*}
[ "$parent" != "$dir" ] && [ ! -L "$parent" ] || deny "unexpected bundle path"
dir=$(CDPATH='' cd -P -- "$dir" && pwd -P) || deny "missing private directory"
pending=$dir/../install-state/pending.json
[ ! -e "$pending" ] && [ ! -L "$pending" ] || deny "installation transaction needs recovery"

stat_format() {
  # GNU and BSD stat use different options.
  /usr/bin/stat -c "$1" "$3" 2>/dev/null ||
    /usr/bin/stat -f "$2" "$3" 2>/dev/null
}

uid=$(/usr/bin/id -u) || deny "cannot determine current user"
payload=$dir/.@TOOL@
[ "$(stat_format '%A:%u' '%Sp:%u' "$dir")" = "drwx------:$uid" ] ||
  deny "unsafe private directory ownership or mode"
[ -f "$payload" ] && [ ! -L "$payload" ] &&
  [ "$(stat_format '%A:%u:%h' '%Sp:%u:%l' "$payload")" = "-rwx------:$uid:1" ] ||
  deny "missing or unsafe executable"

umask 077
scratch=$(/usr/bin/mktemp -d /tmp/zazzles-bin.XXXXXXXXXX) || deny "cannot stage executable"
trap '/bin/rm -rf -- "$scratch"' 0
trap 'exit 1' HUP INT TERM
repository=$(CDPATH='' cd -P -- "$dir/../.." && pwd -P) || deny "cannot resolve repository"
physical_scratch=$(CDPATH='' cd -P -- "$scratch" && pwd -P) || deny "cannot resolve temporary directory"
case "$physical_scratch/" in
  "${repository%/}/"*) deny "temporary executable must be outside the target" ;;
esac
copy=$scratch/@TOOL@
/bin/cp -- "$payload" "$copy" && /bin/chmod 700 "$copy" ||
  deny "cannot copy executable outside the target"
if [ -x /usr/bin/sha256sum ]; then
  record=$(/usr/bin/sha256sum < "$copy") || deny "checksum failed"
else
  record=$(PATH=/usr/bin:/bin /usr/bin/shasum -a 256 < "$copy") || deny "checksum failed"
fi
[ "${record%% *}" = "@SHA256@" ] || deny "executable checksum mismatch"
[ ! -e "$pending" ] && [ ! -L "$pending" ] || deny "installation transaction needs recovery"
"$copy" "$@"
