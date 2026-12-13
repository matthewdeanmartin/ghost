#!/bin/sh
# Verify copies against the test binary without installing user units.
set -eu
dir=$(mktemp -d)
for f in deploy/linux/ghost-*.service deploy/linux/ghost-*.timer; do
  sed -e "s|%h/.local/lib/ghost/ghost|$1|g" -e "s|%h/.local/lib/ghost|$dir|g" "$f" > "$dir/${f##*/}"
done
systemd-analyze verify "$dir"/*.service "$dir"/*.timer
