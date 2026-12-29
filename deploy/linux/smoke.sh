#!/bin/sh
set -eu
ghost=$1
GHOST_STATE="$(mktemp -d)/ghost"
export GHOST_STATE
export GHOST_PROFILE=go-only GHOST_REALM=canary
"$ghost" doctor
"$ghost" run --once --canary
"$ghost" pulse
"$ghost" run --canary --opportunity
"$ghost" run --canary --opportunity | grep 'already sampled'
test -s "$GHOST_STATE-canary/ghost.db"
test ! -e "$GHOST_STATE/ghost.db"
if "$ghost" run --prod; then exit 1; fi
