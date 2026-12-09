# webui

`dist/` is the built Angular UI (`../../../../ui`), embedded into `ghost.exe`
by `spa.go`. It is not committed: `make ui` builds it here, and `make build`
runs `make ui` first.

Without it, the site serves a placeholder at `/` that says so, and the classic
pages keep working at `/classic/`.
