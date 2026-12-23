#!/bin/sh
# Runs every check of the site, in about a minute:
#   1. gofmt and go vet;
#   2. go test ./... (the guides' groups, every link and anchor, search,
#      the code samples against the pinned Pannier, every page, headers,
#      cookies, redirects, the seed);
#   3. the built site in Chromium (scripts/browser.mjs: axe in light and
#      dark at 390 and 1440, keyboard, weight, no JavaScript), on a
#      throwaway database and port 8490, when PLAYWRIGHT_MODULES names a
#      node_modules with @playwright/test and @axe-core/playwright.
#      SHOTS=<dir> saves screenshots too.
set -eu
cd "$(dirname "$0")/.."
start=$(date +%s)

echo "== gofmt, go vet"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then echo "Not formatted: $unformatted"; exit 1; fi
go vet ./...

echo "== go test"
go test ./...

if [ -z "${PLAYWRIGHT_MODULES:-}" ]; then
    echo "== browser checks skipped: set PLAYWRIGHT_MODULES to run them"
else
    echo "== browser checks"
    tmp=$(mktemp -d)
    port=${CHECK_PORT:-8490}
    go build -o "$tmp/site" .
    key="base64:$(head -c 32 /dev/urandom | base64)"
    export APP_ENV=local APP_DEBUG=false APP_KEY="$key" APP_BASE_PATH="$tmp" \
        DATABASE_URL="sqlite://$tmp/site.sqlite" APP_URL="http://localhost:$port" SERVER_PORT="$port" \
        SESSION_DRIVER=cookie CACHE_STORE=memory QUEUE_CONNECTION=sync LOG_LEVEL=warn OTEL_SDK_DISABLED=true
    mkdir -p "$tmp/storage/app/public"
    "$tmp/site" migrate --force >/dev/null 2>&1
    "$tmp/site" pannier:migrate -n >/dev/null 2>&1
    "$tmp/site" pannier:seed site --force >/dev/null 2>&1
    "$tmp/site" >"$tmp/server.log" 2>&1 &
    pid=$!
    trap 'kill $pid 2>/dev/null; rm -rf "$tmp"' EXIT
    i=0
    until curl -sf -o /dev/null "http://localhost:$port/up"; do
        i=$((i + 1)); [ $i -gt 50 ] && { cat "$tmp/server.log"; exit 1; }; sleep 0.2
    done
    SITE="http://localhost:$port" node scripts/browser.mjs ${SHOTS:+--shots "$SHOTS"}
fi
echo "== all checks passed in $(( $(date +%s) - start ))s"
