# Installation

Ghost runs under your Windows account. The reference machine is a Windows 11 Lenovo with a GeForce GTX 1050 Ti Max-Q, 4 GB of dedicated VRAM, and a Vulkan-capable driver. The model launch settings were measured on that card.

## Build the application

Install Git for Windows (including Git Bash), GNU Make, Go 1.22 or newer, Node.js 26, and npm 12. From Git Bash, build the UI first so the executable embeds it. The `ui` target installs JavaScript dependencies from the committed lockfile.

```bash
git clone https://github.com/matthewdeanmartin/ghost.git
cd ghost
make ui
(cd src && go build -o ../ghost.exe ./cmd/ghost)
./ghost.exe help
```

Keep the executable in the checkout alongside `config.json`, `spec/`, and `BUDDHA_NATURE.template.md`.

## Developer runbook for redeploying production and canary

Use this procedure when updating an existing installation. Both scheduled sites use the same executable.

1. In Git Bash at the checkout root, run `git status --short` and `git rev-parse --short HEAD` to identify the source you are deploying.
2. Run `make build`. It checks the generated API types, builds the Angular UI, stops both site tasks, builds the Go executable with the UI embedded, and starts both sites. If an active waking holds the executable open, let it finish and retry.
3. Run `go version -m ghost.exe` and check the embedded revision and modified flag against the checkout. Run `./ghost.exe schedule status` and verify both site tasks. From the owning Windows account, open the production and canary home pages and confirm each loads. With local TLS configured they use ports 443 and 8443 respectively. The HTTP defaults are 8787 and 8788.

## Configure the model and the laptop user

1. Download the Windows x64 Vulkan build of llama.cpp and extract the executable with its accompanying DLLs. For the default model, download `granite-4.1-3b-Q3_K_S.gguf`. [llama.cpp releases](https://github.com/ggml-org/llama.cpp/releases) · [Granite GGUF files](https://huggingface.co/bartowski/ibm-granite_granite-4.1-3b-GGUF/tree/main)
2. Open [start-model.sh](../start-model.sh). Set `S` to your `llama-server.exe` and the Granite branch’s `M` to your GGUF, using Git Bash paths. Run your server executable with `--list-devices` and set `DEVICE` to the NVIDIA entry. The launcher checks that selection before starting. The measured Granite profile uses 5,120 context tokens and an 8-bit KV cache.
3. Copy [config.example.json](../config.example.json) to `config.local.json`. Set `recipient` to the address you want to use for local mail. Set `display_name` to the name you use in letters. Leave `{{DISPLAY_NAME}}` in the charter to follow this setting. Review the machine-specific drive settings in [config.json](../config.json).
4. From the repo root, run `./start-model.sh` in its own Git Bash terminal. In a second terminal, run `curl -fsS http://127.0.0.1:18800/health`. A ready server returns an `ok` status. Startup diagnostics are in the state directory under `run/llama-server.log`.

## See a first wake-up

With the laptop on mains power, run these from the repo root in the second terminal.

```bash
./ghost.exe run --once
./ghost.exe serve --canary --http
```

Open **http://127.0.0.1:8788/** in a browser under the same Windows account. Start at Today, open a run under Workflows, then follow a waking to read its conversation. The canary seeds its own charter from the template and writes to a separate state directory (by default `%USERPROFILE%\.ghost-canary`). Ctrl-C stops the foreground site.

## Set up the resident Ghost

For the production instance, put a personalized copy of [the charter template](../BUDDHA_NATURE.template.md) at `buddha_nature.md` in the production state directory and fill in the machine placeholders. From the repo root, use `./ghost.exe schedule install` to register the wake-up, sites, and model launcher for your Windows account. Use `./ghost.exe schedule status` to inspect them and `./ghost.exe doctor` to check the installation. The production HTTP site uses port 8787. Run `./ghost.exe tls` for the local HTTPS setup.

### Docker Desktop and GobboNet at sign-in

In Docker Desktop, turn on **Start Docker Desktop when you sign in**. If the engine later stops, Ghost’s scheduled production waking can launch Desktop and record the result. An engine check on a later waking verifies recovery.

For a local GobboNet installation that shares Granite, configure a GobboNet profile with `server_exe = ""` and `llm_url = "http://127.0.0.1:18800"`, retaining the installation’s authentication settings. In Windows Task Scheduler, create an **At log on** task for the laptop user, running with ordinary privileges in that user’s session. Set the program to the installed `gobbonet.exe` and the arguments to `serve --host 127.0.0.1 --config "<path to profile>"`. The service can then accept local requests through the existing model server.

### Other integrations

Private backups and photo curation have separate setup. For Pictures, the import needs a running local Immich instance and an API key. The weekly caption job also needs the vision weights and matching projector. [Pictures setup and undo](../spec/sprints/PI2-S8-photo-curation.md#running-the-jobs)

For a local ebook library and weekly reading letters, install Calibre-Web from its published Docker image, connect Windows Documents\Books, and enable the books chore. [Calibre-Web installation and reading preferences](../spec/sprints/S52-calibre-web.md)

Existing mail settings continue to work. Each config file may still use the legacy
`owner` key. Within one file `recipient` takes precedence, including an empty
value. Environment overrides are `GHOST_RECIPIENT` (legacy `GHOST_OWNER`) and
`GHOST_DISPLAY_NAME`. POP3 accepts the configured address, `reader`, and the
old login. Existing messages, diary entries and waking transcripts retain
their original words. The site recognizes both generations of letter headings.

When updating an established installation, save a copy of the existing
charter and carry its personal additions into the new wording. The harness
renders the display name when reading a charter and checks amendment proposals
against the original file bytes. Private history stays in the state directory.
