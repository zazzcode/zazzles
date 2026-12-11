#!/bin/sh
set -eu

if [ "$#" -ne 2 ]; then
    printf 'Usage: sh build.sh PROVISIONED_ARTIFACTS NEW_OUTPUT_DIR\n' >&2
    exit 2
fi

recipes=$(cd "$(dirname "$0")" && pwd -P)
repo=$(cd "$recipes/../../.." && pwd -P)
artifacts=$(cd "$1" && pwd -P)
umask 077
mkdir "$2"
out=$(cd "$2" && pwd -P)

for family in node python composer; do
    base=$(awk 'NR == 1 {print $2}' "$recipes/$family/Dockerfile")
    platform=$(docker image inspect --format '{{.Os}}/{{.Architecture}}' "$base") || exit 1
    if [ "$platform" != linux/arm64 ]; then
        printf 'Expected a locally provisioned linux/arm64 base for %s\n' "$family" >&2
        exit 1
    fi
done

(
    cd "$repo"
    export GOPROXY=off GOTOOLCHAIN=local
    go build -o "$out/audit" ./audit/cmd/audit
    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$out/audit-linux" ./audit/cmd/audit
)

for family in node python composer; do
    context="$out/$family"
    mkdir "$context"
    cp "$out/audit-linux" "$recipes/$family/Dockerfile" "$context/"
    python3 "$recipes/$family/make-fixture.py" "$context/fixture"
    case "$family" in
        node)
            cp "$recipes/node/registry.mjs" "$recipes/node/qualify.mjs" "$context/fixture/"
            cp "$recipes/node/SHA256SUMS" "$context/"
            for archive in node-v24.21.0-linux-arm64.tar.gz npm-12.2.0.tgz pnpm-12.23.0.tgz pnpm-linux-arm64-12.23.0.tgz; do
                cp "$artifacts/node/$archive" "$context/"
            done
            ;;
        python)
            cp "$recipes/python/fixture-server.py" "$recipes/python/qualify.py" "$context/fixture/"
            cp -R "$artifacts/python/wheels" "$context/"
            cp "$recipes/python/tools.txt" "$context/"
            mkdir "$context/tls"
            openssl req -x509 -nodes -newkey rsa:2048 -days 14 \
                -config "$recipes/python/openssl.cnf" -keyout "$context/tls/key.pem" -out "$context/tls/cert.pem"
            ;;
        composer)
            cp "$recipes/composer/qualify.php" "$context/fixture/"
            cp "$recipes/composer/composer-wrapper" "$artifacts/php/composer.phar" "$context/"
            ;;
    esac
    find "$context/fixture" -type d -exec chmod 755 {} +
    find "$context/fixture" -type f -exec chmod 644 {} +
    docker build --platform linux/arm64 --pull=false --network=none \
        --iidfile "$out/$family-image-id" "$context"
done

mkdir "$out/npm-capsule"
cp -R "$out/node/fixture/npm-v3" "$out/npm-capsule/target"
target="$out/npm-capsule/target"
(
    export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
    git -C "$target" init -q --template=
    sh "$repo/agent/install/install.sh" --target "$target" --from "$repo/agent/assets" --harness agents --yes
    sh "$repo/agent/install/install.sh" --target "$target" --verify
    git -C "$target" add -- .
    git -C "$target" -c user.name='Synthetic fixture' -c user.email='fixture@example.invalid' \
        commit -qm 'Seal the npm v3 lock fixture'
)
parent=$(git -C "$target" rev-parse HEAD)
docker run --rm --pull=never --network=none --read-only --user 65532:65532 \
    --cap-drop=ALL --security-opt=no-new-privileges --cpus=2 --pids-limit=128 --memory=1g \
    --tmpfs /trial:rw,noexec,nosuid,nodev,size=64m,mode=1777 \
    --env "ZAZZLES_NATIVE_FIXTURE_PARENT=$parent" --entrypoint node \
    "$(cat "$out/node-image-id")" /opt/fixture/qualify.mjs > "$out/npm-capsule/capture.tar"
tar -xf "$out/npm-capsule/capture.tar" -C "$out/npm-capsule"
