# Ghost on a Raspberry Pi

A Pi 3B+ has 1 GB of memory, too little for the local model. Go measures, and a
hosted model, GPT-6 Luna through OpenRouter, does the thinking. It is off until
you turn it on, limited to production, and counted against the yearly limit
($5 by default).

With `machine.full` the Pi gets the same waking as a laptop, and a job. Nobody
sits at it, so the ghost watches the house:

- **All day** the site process asks the router, the internet, DNS and your own
  `watch` list for an answer every 20 minutes, and remembers outages.
  A miss is checked again a minute later.
- **Every six hours** Go reads the system log, SSH logins, failed services,
  waiting updates, devices on the home network, storage, memory and heat. Go's
  rules decide what is a warning.
- **Once a day** the ghost makes a round. It picks one of those to look at
  closely, writes a case note, and says what to check next time.
- **The caretaker**, if you hire one, reads all of it and decides on a letter.

What is sent includes log lines, device names and local addresses, and login
names. Hardware addresses are cut to two bytes. Keys and passwords Go recognizes
are removed. Nothing here can repair or install anything.

Without `machine.full` Linux takes four readings and keeps a diary.

## Build

Cross-compile on a larger machine. Build the UI on Linux or in a container: a
Windows build embeds that computer's hardware in the site.

```sh
(cd ui && npm ci && npm run build)
(cd src && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../ghost-arm64 ./cmd/ghost)
```

`make pi-deploy HOST=<ssh name>` does both from the last commit, with the UI built
in Docker when it runs on Windows. It installs the binary, restarts the site and
puts the old binary back if the site does not answer. Use it for every update after
the first install.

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
~/.local/lib/ghost/ghost caretaker hire
systemctl --user daemon-reload
systemctl --user enable --now pi-site.service pi-observe.timer
systemctl --user start pi-observe.service
```

`ghost cloud off --prod` stops hosted calls from the next one on.
`ghost cloud status --prod` shows the spending.

## Read the site

### From the home network

Ghost stays on loopback. Traefik takes HTTPS on 443, on IPv4 and from private
addresses only, and sends each host name to its own site, so the Pi can hold
several. `traefik.yml`, `traefik.service` and `mdns-name@.service` are here.

1. Run Traefik as a user of its own, with a certificate for the `.local` name.
   [mkcert](https://github.com/FiloSottile/mkcert) makes one your devices trust
   once its root is installed on them. Keep the root's key off the Pi.
2. Route ``Host(`name.local`)`` to `http://127.0.0.1:8787`.
3. `systemctl enable --now mdns-name@name` answers for the name.
4. Set `site` in `config.local.json`, then run `ghost site password --prod`. It
   prints the password once and keeps a hash. Restart `pi-site.service`.

Ghost checks that password itself. Without one it will not start behind a proxy.

### Over SSH

Without a proxy, tunnel to it:

```sh
ssh -N -L 8790:127.0.0.1:8787 <user>@<pi>
```

Then open <http://127.0.0.1:8790/>.
