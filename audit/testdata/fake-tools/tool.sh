#!/bin/sh
tool=${0##*/}
printf '%s\t%s\t%s\t%s\t%s\n' "$tool" "$PWD" "$*" "$COREPACK_ENABLE_NETWORK" "$COREPACK_ENABLE_DOWNLOAD_PROMPT" >> "$FAKE_LOG"

case "$*" in
  '--version')
    case "$tool" in
      npm) printf '%s\n' "${FAKE_NPM_VERSION:-12.2.0}" ;;
      pnpm)
        if [ -n "$FAKE_COREPACK" ] && [ -f package.json ]; then
          if /usr/bin/grep -q 'pnpm@99.0.0' package.json; then exit 1; fi
          if /usr/bin/grep -q 'pnpm@11.25.0' package.json; then printf '%s\n' '11.25.0'; exit 0; fi
        fi
        printf '%s\n' "${FAKE_PNPM_VERSION:-11.25.0}" ;;
    esac
    exit 0 ;;
  'audit --help')
    if [ "$FAKE_NO_FLAGS" = "$tool" ]; then printf '%s\n' 'audit'; exit 0; fi
    case "$tool" in npm) printf '%s\n' '--json --include --omit' ;; pnpm) printf '%s\n' '--json --prod' ;; esac
    exit 0 ;;
  'audit --json --include=dev'|'audit --json') pass=all ;;
  'audit --json --omit=dev'|'audit --json --prod') pass=prod ;;
  'install --package-lock-only --ignore-scripts')
    if [ "$FAKE_GENERATE_CODE" = 0 ]; then exit 0; fi
    if [ -n "$FAKE_GENERATE_CODE" ]; then exit "$FAKE_GENERATE_CODE"; fi
    /bin/cp "$FAKE_NPM_LOCK" package-lock.json
    exit $? ;;
  'install --lockfile-only --ignore-scripts --ignore-pnpmfile')
    if [ "$FAKE_GENERATE_CODE" = 0 ]; then exit 0; fi
    if [ -n "$FAKE_GENERATE_CODE" ]; then exit "$FAKE_GENERATE_CODE"; fi
    /bin/cp "$FAKE_PNPM_LOCK" pnpm-lock.yaml
    exit $? ;;
  *) exit 98 ;;
esac
if [ "$FAKE_SLEEP_DIR" = "${PWD##*/}" ]; then
  printf '%s\n' ready > "$FAKE_READY"
  /bin/sleep 30
fi
if [ -n "$FAKE_DIAG" ]; then printf '%b\n' "$FAKE_DIAG" >&2; fi
if [ "$FAKE_SIGNAL" = 1 ]; then kill -TERM "$$"; fi
if [ -f "${FAKE_REPORT_DIR:-.}/$pass.exit" ]; then
  code=$(/bin/cat "${FAKE_REPORT_DIR:-.}/$pass.exit")
else
  code=${FAKE_AUDIT_CODE:-1}
fi
/bin/cat "${FAKE_REPORT_DIR:-.}/$pass.json" || exit 99
exit "$code"
