#!/usr/bin/env bash
# Builds for the Pi and installs there. Run from a larger computer:
#   deploy/linux/pi/deploy.sh <ssh host>
# The old binary stays as ghost.prev. If the site does not come back, it is put
# back.
set -euo pipefail
host=${1:?usage: deploy.sh <ssh host>}
[[ $host =~ ^[A-Za-z0-9][A-Za-z0-9._@-]*$ ]] || { echo "odd host name" >&2; exit 2; }
cd "$(dirname "$0")/../../.."
unset MSYS_NO_PATHCONV # make sets it, and go and scp need Git Bash paths converted
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A copy of the committed files, so this neither ships loose edits nor replaces
# the UI already built here.
git archive HEAD | tar -x -C "$work"
commit=$(git rev-parse HEAD)
if [[ $(uname -s) == Linux ]]; then
	(cd "$work/ui" && npm ci --no-audit --no-fund && npm run build)
else
	# A Windows build would put this computer's hardware in the site. Files go in
	# and out as a stream, because a mounted Windows folder is very slow.
	git archive HEAD | MSYS_NO_PATHCONV=1 docker run --rm -i -v ghost-pi-npm:/root/.npm node:26 sh -c '
		set -e
		mkdir /w && cd /w && tar -x
		cd ui && { npm install -g npm@12 && npm ci --no-audit --no-fund && npm run build; } >&2
		cd ../src/internal/web/webui && tar -c dist' >"$work/dist.tar"
	rm -rf "$work/src/internal/web/webui/dist"
	tar -x -C "$work/src/internal/web/webui" -f "$work/dist.tar"
fi
[[ -s "$work/src/internal/web/webui/dist/index.html" ]] || { echo "The UI was not built." >&2; exit 1; }
(cd "$work/src" && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -buildvcs=false -trimpath -ldflags "-X github.com/matthewdeanmartin/ghost/internal/ghost.Commit=$commit" -o "$work/ghost-arm64" ./cmd/ghost)

scp -q "$work/ghost-arm64" "$host:.local/lib/ghost/ghost.next"
ssh "$host" 'bash -s' <<'REMOTE'
set -eu
export XDG_RUNTIME_DIR=${XDG_RUNTIME_DIR:-/run/user/$(id -u)}
cd ~/.local/lib/ghost
chmod 755 ghost.next
GHOST_REALM=prod GHOST_STATE="$HOME/.local/state/ghost" ./ghost.next hub status
# A wake-up in progress keeps the old file open and finishes on it.
cp -p ghost ghost.prev
mv ghost.next ghost
systemctl --user restart pi-site.service
for i in $(seq 1 30); do
	if curl -s -o /dev/null --max-time 5 http://127.0.0.1:8787/; then echo "The site answers."; exit 0; fi
	sleep 2
done
echo "The site did not come back. Restoring the old one." >&2
cp -p ghost.prev ghost.next && mv ghost.next ghost
systemctl --user restart pi-site.service
exit 1
REMOTE
