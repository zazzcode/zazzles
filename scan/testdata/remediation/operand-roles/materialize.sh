#!/bin/sh
set -eu

if [ "$#" -ne 2 ] || { [ "$1" != before ] && [ "$1" != after ]; }; then
    echo "Usage: sh materialize.sh before|after NEW_REPO_DIRECTORY" >&2
    exit 2
fi

phase=$1
fixture=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd -P)
mkdir -m 700 -- "$2"
root=$(CDPATH= cd -- "$2" && pwd -P)

fixture_git() {
    env -i PATH="$PATH" HOME="$(dirname -- "$root")" LC_ALL=C \
        GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_OPTIONAL_LOCKS=0 \
        GIT_AUTHOR_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.invalid \
        GIT_COMMITTER_NAME=Fixture GIT_COMMITTER_EMAIL=fixture@example.invalid \
        GIT_AUTHOR_DATE=2000-01-01T00:00:00Z GIT_COMMITTER_DATE=2000-01-01T00:00:00Z \
        git -C "$root" "$@"
}

commit_snapshot() {
    for name in app.js package.json; do
        cp -- "$fixture/$1/$name" "$root/$name"
        chmod 644 "$root/$name"
    done
    fixture_git add -- app.js package.json
    fixture_git -c commit.gpgsign=false commit --quiet -m "Synthetic operand roles $1"
}

fixture_git init --quiet --template= --object-format=sha1 --initial-branch=fixture
commit_snapshot before
if [ "$phase" = after ]; then
    commit_snapshot after
fi
test -z "$(fixture_git status --porcelain --ignored)"
fixture_git rev-parse HEAD 'HEAD^{tree}'
