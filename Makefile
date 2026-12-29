# The ghost's chores. Run from Git Bash in the repo root: `make help`.
#
# GnuWin32 make 3.81 is what this laptop has; nothing here needs newer.
# MSYS_NO_PATHCONV stops Git Bash turning `/Run` into `C:/Program Files/Git/Run`.

export MSYS_NO_PATHCONV=1

SITE  := "Ghost admin site"
MODEL := "Ghost model server"
CANARY_SITE := "Ghost canary site"
RUN   := "Ghost"
CANARY_DIR := $$HOME/.ghost-canary

.PHONY: help build check light-go light-ui heavy-go heavy-ui ui-guards ui-colours vet test fmt ui ui-deps ui-test ui-dev types types-check site-start site-stop site-restart \
	model-start tasks-install tasks-status tasks-remove tasks-xml tls doctor \
	open run-canary run-prod canary-site canary-reset

help:
	@echo "build          stop the site, rebuild ghost.exe, start the site"
	@echo "light-go       vet and test selected Go packages: make light-go PKG=./internal/store"
	@echo "light-ui       run Angular unit tests; SPEC=src/app/pages/help.spec.ts selects one spec"
	@echo "heavy-go       vet, fresh full Go tests, build and generated API contract"
	@echo "heavy-ui       Angular tests, colour check, Pages build and browser smoke"
	@echo "check          choose gates explicitly, e.g. make check GATES='heavy-go heavy-ui'"
	@echo "ui             build the Angular UI (make build does this first)"
	@echo "ui-test        the Angular unit tests"
	@echo "ui-dev         live-reloading UI on http://127.0.0.1:4200/ against the running site"
	@echo "types          regenerate ui/src/app/api/types.ts from the Go API structs"
	@echo "site-restart   restart the admin site task (https://ghost.local/)"
	@echo "site-start / site-stop"
	@echo "model-start    start the model server task (no-op if one is already up)"
	@echo "tasks-install  register the three tasks (wake-up, site, model)"
	@echo "tasks-status / tasks-remove / tasks-xml"
	@echo "tls            certificate status and how to renew it"
	@echo "doctor         check everything a run depends on"
	@echo "open           open the admin site in the browser"
	@echo "run-canary     one wake-up as the CANARY (safe: production untouched)"
	@echo "run-prod       one wake-up as PRODUCTION (real record, real mail)"
	@echo "canary-site    serve the canary in this console (the "Ghost canary site" task serves it always)"
	@echo "hub-deploy     publish the hub: make hub-deploy ENV=staging (or production)"
	@echo "hub-check      type check and test the hub"
	@echo "pi-deploy      build for a Raspberry Pi and install it: make pi-deploy HOST=name"
	@echo "canary-reset   delete the canary's state; it reseeds on the next canary run"

# Stops the SITE only, never `taskkill /IM ghost.exe`: that would also kill a
# production run in flight. If a run is in progress the build fails on the
# locked exe -- wait for it and try again.
build: ui restore-tool site-stop
	cd src && go build -o ../ghost.exe ./cmd/ghost
	schtasks /Run /TN $(SITE)
	-schtasks /Run /TN $(CANARY_SITE)

.PHONY: restore-tool
restore-tool:
	cd src && go build -o ../ghost-restore.exe ./cmd/ghost-restore

ifeq ($(strip $(GATES)),)
check:
	@echo "Select light-go, light-ui, heavy-go or heavy-ui. See AGENTS.md or make help."
	@exit 2
else
ifneq ($(filter-out light-go light-ui heavy-go heavy-ui fmt vet test types-check ui-colours ui-guards ui-test,$(GATES)),)
$(error Unknown quality gate in GATES="$(GATES)"; see make help)
endif
check: $(GATES)
endif

light-go heavy-go test: export GHOST_TEST_RESIDENT = 0
light-go heavy-go test: export GHOST_TEST_FILING = 0
light-go heavy-go test: export GHOST_TEST_GPU_CAPTURE = 0

light-go:
	@test -n "$(strip $(PKG))" || { echo "Set PKG to the affected Go package(s), relative to src/."; exit 2; }
	cd src && go vet $(PKG) && go test -count=1 $(PKG)

light-ui: ui-deps
	cd ui && npx ng test --watch=false $(if $(SPEC),--include="$(SPEC)")

heavy-go: vet types-check
	cd src && go test -count=1 ./... && go build ./...

ui-guards:
	cd src && go test -count=1 ui_rules_test.go

heavy-ui: ui-test ui-colours ui-guards
	cd ui && npm run build:pages && node scripts/test-pages.mjs

# ---- the Angular UI (S16). Built into src/internal/web/webui/dist, which
# ghost.exe embeds. node_modules is installed from the lock file only.
export NG_CLI_ANALYTICS=false

ui-deps:
	cd ui && if [ ! -d node_modules ] || [ package-lock.json -nt node_modules ]; then npm ci --no-audit --no-fund; fi

ui: types-check ui-deps
	cd ui && npm run build

# THEMES. A colour is a token from ui/src/app/design/tokens.css, overridden per
# theme in appearances.css; nowhere else may write one, or a theme breaks
# (CONTRIBUTING.md, "Themes"). Spec files may use literal colours as data.
ui-colours:
	@out=$$(grep -rnE '#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?\b|rgba?\(|hsla?\(' ui/src --include=*.ts --include=*.html --include=*.css \
	  | grep -v 'ui/src/app/design/' | grep -v '\.spec\.ts:' | grep -v 'ui/src/app/api/types.ts'); \
	  if [ -n "$$out" ]; then echo "hard-coded colour outside ui/src/app/design (use a token):"; echo "$$out"; exit 1; fi

ui-test: ui-deps
	cd ui && npx ng test --watch=false

# Live-reloading UI on http://127.0.0.1:4200/, its /api proxied to the site.
ui-dev: ui-deps
	cd ui && npx ng serve

# The UI's TypeScript types are generated from the Go API structs (S16).
types:
	cd src && go run ./cmd/tsgen

types-check:
	cd src && go run ./cmd/tsgen -check

fmt:
	@cd src && out=$$(gofmt -l .) && if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	cd src && go vet ./...

test:
	cd src && go test ./...

site-start:
	schtasks /Run /TN $(SITE)
	-schtasks /Run /TN $(CANARY_SITE)

site-stop:
	-schtasks /End /TN $(SITE)
	-schtasks /End /TN $(CANARY_SITE)
	@sleep 2

site-restart: site-stop site-start

# There is no model-stop on purpose: ending the task kills its console host,
# not llama-server (the orphan problem, S13). Stop the server itself if you
# need the GPU for a bench run.
model-start:
	schtasks /Run /TN $(MODEL)

tasks-install:
	./ghost.exe schedule install

tasks-status:
	./ghost.exe schedule status

tasks-remove:
	./ghost.exe schedule remove

tasks-xml:
	./ghost.exe schedule xml

tls:
	./ghost.exe tls

doctor:
	./ghost.exe doctor

open:
	cmd //c start https://ghost.local/

run-canary:
	./ghost.exe run --once

run-prod:
	./ghost.exe run --once --prod

canary-site:
	./ghost.exe serve --canary

canary-reset:
	rm -rf "$(CANARY_DIR)"
	@echo "canary state removed"

.PHONY: hub-deps hub-check hub-deploy pi-deploy
hub-deps:
	cd hub && npm ci --no-audit --no-fund

hub-check: hub-deps
	cd hub && npm run check

hub-deploy: hub-check
	node hub/scripts/hub.mjs deploy $(ENV)

pi-deploy:
	bash deploy/linux/pi/deploy.sh $(HOST)
