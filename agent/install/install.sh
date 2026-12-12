#!/bin/sh
set -eu

source_checkout=$(CDPATH='' cd -P -- "$(dirname -- "$0")/../.." && pwd -P)
caller_directory=$(pwd -P)

unset GOOS GOARCH
CGO_ENABLED=0 GOWORK=off GOFLAGS='' ZAZZLES_INSTALL_SOURCE=$source_checkout ZAZZLES_INSTALL_CALLER=$caller_directory \
  exec go -C "$source_checkout" run ./agent/install "$@"
