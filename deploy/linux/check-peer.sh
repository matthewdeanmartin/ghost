#!/bin/sh
# Inside the network-disabled dev container. No account or host changes.
set -eu
export GHOST_PROFILE=go-only GHOST_REALM=canary
dir=$(mktemp -d)
export GHOST_STATE="$dir/ghost"
"$1" serve --canary &
server=$!
trap 'kill "$server"' EXIT
url=http://127.0.0.1:8788/api/v1/overview
curl --retry 5 --retry-connrefused -fsS "$url" -o /dev/null
test "$(setpriv --reuid=65534 --regid=65534 --clear-groups curl -sS -o /dev/null -w '%{http_code}' "$url")" = 403
echo 'Owner accepted and second UID refused.'
