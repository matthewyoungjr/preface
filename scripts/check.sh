#!/bin/sh
# Runs every check that must pass before a commit.
set -eu
cd "$(dirname "$0")/.."

[ -d frontend/node_modules ] || (cd frontend && npm install)
# The Go build embeds frontend/dist, so vet fails without it.
[ -d frontend/dist ] || (cd frontend && npm run build)

(cd frontend && npm run check) & types=$!
(cd frontend && npm test --silent) & units=$!
go vet ./... & vet=$!
go test ./... & tests=$!

status=0
wait "$types" || status=1
wait "$units" || status=1
wait "$vet" || status=1
wait "$tests" || status=1
exit "$status"
