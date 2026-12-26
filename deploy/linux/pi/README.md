# Ghost on a Raspberry Pi

A Pi 3B+ has 1 GB of memory, too little for the local model. Go measures the
Pi and a hosted model, GPT-6 Luna through OpenRouter, writes the diary.

Each waking sends the charter, recent diary, notes and the Pi's CPU, memory,
storage and temperature readings. The hosted model is off until you turn it on,
limited to production, and counted against the yearly limit ($5 by default).
There is no caretaker, mail, repair or filing on Linux.

## Build

Cross-compile on a larger machine. Build the UI on Linux or in a container: a
Windows build embeds that computer's hardware in the site.

```sh
(cd ui && npm ci && npm run build)
(cd src && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../ghost-arm64 ./cmd/ghost)
```

## Install

Copy the binary to `~/.local/lib/ghost/ghost`, with `config.json` and this
folder's example as `config.local.json` beside it. Copy the charter template to
`~/.local/state/ghost/buddha_nature.md` and the units to
`~/.config/systemd/user/`. Put the OpenRouter key alone in
`~/.config/ghost/openrouter.key`. Its mode must be 0600.

```sh
sudo loginctl enable-linger "$USER"
export GHOST_REALM=prod GHOST_STATE="$HOME/.local/state/ghost"
~/.local/lib/ghost/ghost cloud on --prod
systemctl --user daemon-reload
systemctl --user enable --now pi-site.service pi-observe.timer
systemctl --user start pi-observe.service
```

`ghost cloud off --prod` stops hosted calls from the next one on.
`ghost cloud status --prod` shows the spending.

## Read the site

It answers only on the Pi's loopback, for the user who runs it. Tunnel to it:

```sh
ssh -N -L 8790:127.0.0.1:8787 <user>@<pi>
```

Then open <http://127.0.0.1:8790/>.
