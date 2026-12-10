# =============================================================================
# NexusOrchestrator — Makefile
# =============================================================================
# Usage:
#   make                 show this overview (same as make help)
#   make build           native CLI + daemon (current OS/arch)
#   make build-all       cross-compile CLI + daemon for all platforms
#   make test            run all tests
#   make vet             go vet
#   make clean           remove build/ output subdirectories
#   make help            list targets
#
# Cross-compilation notes:
#   go-sqlite3 requires CGO.  For non-native targets this Makefile uses the
#   zig C compiler (https://ziglang.org) as a zero-install cross-toolchain.
#   Install once:  brew install zig   (macOS)  |  apt install zig  (Debian/Ubuntu)
#
#   The desktop GUI (main.go) requires Wails and can only be compiled natively.
#   Run:  wails build   or   go run main.go
# =============================================================================

BINARY_CLI    := nexus-cli
BINARY_DAEMON := nexus-daemon
BINARY_SUBMIT := nexus-submit
BINARY_BRAIN  := nexus-brain
BINARY_ROUTER := nexus-router
BINARY_RUNNER := nexus-runner
BINARY_MODEL  := nexus-model
DIST          := build
DIST_DESKTOP  := $(DIST)/desktop
DIST_VSCODE   := $(DIST)/vscode
MODULE        := nexus-orchestrator
IMAGE         := ghcr.io/el-j/nexus-orchestrator

# ---------------------------------------------------------------------------
# Version stamping — computed from git at build time
# ---------------------------------------------------------------------------
GIT_TAG    := $(shell git describe --tags --match 'v[0-9]*' --abbrev=0 2>/dev/null || echo "v0.0.0")
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GIT_DIRTY  := $(shell git diff --quiet 2>/dev/null || echo "-dirty")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
VERSION    := $(shell echo "$(GIT_TAG)" | sed 's/^v//')$(GIT_DIRTY)
VSIX_VERSION := $(shell echo "$(GIT_TAG)" | sed 's/^v//')

VERSION_FLAGS := -X 'main.version=$(VERSION)' \
                 -X 'main.commit=$(GIT_COMMIT)' \
                 -X 'main.buildDate=$(BUILD_DATE)'

# Run golangci-lint via the same Go toolchain as go.mod to avoid version skew.
GO_TOOLCHAIN_VERSION := go1.27.0
GOLANGCI_LINT := GOTOOLCHAIN=$(GO_TOOLCHAIN_VERSION) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest

# Build tags that enable the mattn/go-sqlite3 driver
BUILD_FLAGS := -trimpath
LDFLAGS     := -s -w $(VERSION_FLAGS)
# Windows GUI binary requires -H windowsgui to suppress the console window.
LDFLAGS_WIN_GUI := -s -w -H windowsgui $(VERSION_FLAGS)

# zig 0.15.x musl: pure-Go net/user avoids musl libc symbol issues; -static links sqlite3 statically
LINUX_BUILD_FLAGS := -trimpath -tags netgo,osusergo
LINUX_LDFLAGS     := -s -w -extldflags='-static' $(VERSION_FLAGS)

# The knowledge repository needs SQLite FTS5; without this flag the daemon builds but dies at
# start-up with "no such module: fts5". Exported so every go/wails build below picks it up.
FTS5_CFLAGS := -DSQLITE_ENABLE_FTS5
# zig cc enables UBSan by default, which leaves __ubsan_* symbols unresolved when linking sqlite3.
ZIG_CFLAGS := $(FTS5_CFLAGS) -fno-sanitize=undefined -Wno-unused-command-line-argument
export CGO_CFLAGS := $(FTS5_CFLAGS)

# Detect host OS for zig target triple selection
UNAME_S := $(shell uname -s 2>/dev/null || echo Windows)
ifeq ($(UNAME_S),Darwin)
export CGO_LDFLAGS := -Wl,-no_warn_duplicate_libraries
export MACOSX_DEPLOYMENT_TARGET := 13.0
endif

.DEFAULT_GOAL := help

.PHONY: contract bench check-node web web-auto help start start-bg stop dogfood status connect init-project build build-model build-gui build-gui-windows-amd64 build-all test vet lint clean help \
        build-linux-amd64 build-linux-arm64 \
        build-darwin-amd64 build-darwin-arm64 \
        build-windows-amd64 \
        mutation build-frontend build-vscode build-dev dev dev-daemon check-air \
        version version-sync release-alpha release-beta release-rc release \
        docker-build docker-build-headless docker-push docker-run \
        nice nice-go nice-frontend

# ---------------------------------------------------------------------------
# Default: native build (CLI + submit + daemon)
# ---------------------------------------------------------------------------
build: vet
	@mkdir -p $(DIST)/native
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_CLI) ./cmd/nexus-cli/...
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_SUBMIT) ./cmd/nexus-submit/...
	CGO_ENABLED=1 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_BRAIN) ./cmd/nexus-brain/...
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_ROUTER) ./cmd/nexus-router/...
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_RUNNER) ./cmd/nexus-runner/...
	CGO_ENABLED=1 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_DAEMON) ./cmd/nexus-daemon/...
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_MODEL) ./cmd/nexus-model/...
	@echo "Built → $(DIST)/native/"

build-model:
	@mkdir -p $(DIST)/native
	CGO_ENABLED=0 go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/native/$(BINARY_MODEL) ./cmd/nexus-model/...

# ---------------------------------------------------------------------------
# Use the orchestrator (one daemon for all your projects)
# ---------------------------------------------------------------------------
WAILS_GOMOD  := $(shell go list -m -f '{{.Version}}' github.com/wailsapp/wails/v2 2>/dev/null)
NEXUS_HOME    ?= $(HOME)/.nexus
NEXUS_API     ?= http://localhost:63987
NEXUS_MCP     ?= http://localhost:63988/mcp

# Build and run the daemon in the foreground with ONE database for every project.
# (Without NEXUS_DB_PATH the daemon writes nexus.db into the current directory, so
# starting it from different folders would give you different, empty queues.)
start: web-auto build
	@mkdir -p $(NEXUS_HOME)
	@echo "nexus-daemon → API $(NEXUS_API)  MCP $(NEXUS_MCP)  DB $(NEXUS_HOME)/nexus.db"
	@if [ -f $(WEBUI_DIR)/index.html ]; then echo "full UI      → $(NEXUS_API)/app/   (light dashboard: $(NEXUS_API)/ui)"; else echo "dashboard    → $(NEXUS_API)/ui   (the full UI needs Node >= 22: nvm use; make start)"; fi
	NEXUS_DB_PATH=$(NEXUS_HOME)/nexus.db $(DIST)/native/$(BINARY_DAEMON)

# Same daemon, detached: log to $(NEXUS_HOME)/daemon.log (moved to daemon.log.1 above 10 MB), pid in $(NEXUS_HOME)/daemon.pid.
start-bg: web-auto build
	@mkdir -p $(NEXUS_HOME)
	@if curl -fsS $(NEXUS_API)/api/health >/dev/null 2>&1; then echo "daemon already running at $(NEXUS_API)"; exit 0; fi; \
	if [ -f $(NEXUS_HOME)/daemon.log ] && [ "$$(wc -c < $(NEXUS_HOME)/daemon.log)" -gt 10485760 ]; then mv -f $(NEXUS_HOME)/daemon.log $(NEXUS_HOME)/daemon.log.1; fi; \
	NEXUS_DB_PATH=$(NEXUS_HOME)/nexus.db nohup $(DIST)/native/$(BINARY_DAEMON) >> $(NEXUS_HOME)/daemon.log 2>&1 & echo $$! > $(NEXUS_HOME)/daemon.pid; \
	for i in $$(seq 1 30); do curl -fsS $(NEXUS_API)/api/health >/dev/null 2>&1 && { echo "daemon started (pid $$(cat $(NEXUS_HOME)/daemon.pid)), log $(NEXUS_HOME)/daemon.log"; exit 0; }; sleep 1; done; \
	echo "daemon did not become healthy; see $(NEXUS_HOME)/daemon.log"; exit 1

# Stop the daemon started by start-bg.
stop:
	@if [ -f $(NEXUS_HOME)/daemon.pid ] && kill -0 $$(cat $(NEXUS_HOME)/daemon.pid) 2>/dev/null; then \
		kill $$(cat $(NEXUS_HOME)/daemon.pid) && rm -f $(NEXUS_HOME)/daemon.pid && echo "daemon stopped"; \
	else \
		echo "no daemon started by 'make start-bg' is running (a foreground 'make start' stops with Ctrl-C)"; \
	fi

# Use nexusOrchestrator on this repository itself: daemon up + this project's knowledge loaded.
dogfood: start-bg
	@$(MAKE) --no-print-directory init-project PROJECT="$(CURDIR)"
	@echo ""
	@echo "Agents in this repo now find the orchestrator through .mcp.json; see CLAUDE.md."

# Is the daemon up, and which LLM providers does it see?
status:
	@curl -fsS $(NEXUS_API)/api/health >/dev/null 2>&1 \
		&& echo "daemon: running at $(NEXUS_API)" \
		|| { echo "daemon: NOT running — start it with: make start"; exit 1; }
	@$(DIST)/native/$(BINARY_CLI) providers 2>/dev/null || true

# Print the commands that register the MCP server once for every project/agent.
connect: build
	@echo "Agents on this machine and whether they can call Nexus (nothing is changed):"
	@$(DIST)/native/$(BINARY_CLI) connect
	@echo ""
	@echo "Connect them:  $(DIST)/native/$(BINARY_CLI) connect --write   (merges the nexus server into each agent's MCP config)"
	@echo "VS Code / Antigravity: install the extension (make build-vscode); it connects the editor's own agent (command: Nexus: Connect This Editor's Agent)."
	@echo "Guide: docs/using-nexus.md"

# Teach the orchestrator about a project once: make init-project PROJECT=/path/to/repo
init-project: build
	@test -n "$(PROJECT)" || { echo "usage: make init-project PROJECT=/absolute/path/to/repo"; exit 2; }
	$(DIST)/native/$(BINARY_CLI) brain init --project "$(PROJECT)"

# ---------------------------------------------------------------------------
# Frontend GUI assets (Vite → build/frontend/) and VS Code extension
# ---------------------------------------------------------------------------

# Node 22 is required by the frontend/docs/extension toolchains (see .nvmrc); older Node fails
# deep inside Vite/husky with confusing errors, so say so up front.
check-node:
	@node -e 'process.exit(+process.versions.node.split(".")[0] >= 22 ? 0 : 1)' || { echo "Node >= 22 required (found $$(node -v 2>/dev/null || echo none)); run: nvm use  (see .nvmrc)"; exit 1; }

# The full UI inside the daemon: build the Vite frontend and copy it where the daemon embeds it
# (internal/adapters/inbound/webui/dist), so "make start" serves it at /app/ and the root goes there.
WEBUI_DIR := internal/adapters/inbound/webui/dist
web: build-frontend
	@rm -rf $(WEBUI_DIR) && mkdir -p $(WEBUI_DIR)
	@cp -R build/frontend/. $(WEBUI_DIR)/ && touch $(WEBUI_DIR)/.gitkeep
	@echo "Embedded UI → $(WEBUI_DIR)"

# Rebuild the embedded UI when the frontend changed; skip it (with a note) without Node >= 22.
web-auto:
	@if node -e 'process.exit(+process.versions.node.split(".")[0] >= 22 ? 0 : 1)' 2>/dev/null; then \
		if [ ! -f $(WEBUI_DIR)/index.html ] || [ -n "$$(find frontend/src frontend/index.html frontend/package.json -type f -newer $(WEBUI_DIR)/index.html 2>/dev/null | head -1)" ]; then \
			$(MAKE) --no-print-directory web; \
		else echo "embedded UI is up to date"; fi; \
	else echo "note: Node >= 22 not found, so the daemon will serve only the light dashboard at /ui (nvm use, then make web, for the full UI)"; fi

# Build the Vite frontend into build/frontend/  (embedded by Wails at build time)
build-frontend: check-node
	@echo "Building Vite frontend…"
	cd frontend && npm install --prefer-offline --silent && npm run build
	@echo "Built → build/frontend/"

# Compile the VS Code extension bundle and package it as a .vsix
build-vscode: check-node
	@echo "Building VS Code extension…"
	@mkdir -p $(DIST_VSCODE)
	cd vscode-extension && npm install --prefer-offline --silent && \
		node -e "const fs=require('fs'),p='package.json',pkg=JSON.parse(fs.readFileSync(p,'utf8'));pkg.version='$(VSIX_VERSION)';fs.writeFileSync(p,JSON.stringify(pkg,null,2)+'\n');" && \
		npm run build && \
		npx @vscode/vsce package --no-dependencies --out ../$(DIST_VSCODE)/nexus-orchestrator.vsix
	@echo "Built → $(DIST_VSCODE)/nexus-orchestrator.vsix"

# Convenience target: build frontend + VS Code extension (quick pre-release check)
build-dev: build-frontend build-vscode
	@echo ""
	@echo "┌─────────────────────────────────────────┐"
	@echo "│  build-dev complete                     │"
	@echo "│  build/frontend/  — Vite GUI assets     │"
	@echo "│  build/vscode/    — .vsix ready to test │"
	@echo "└─────────────────────────────────────────┘"

# ---------------------------------------------------------------------------
# Hot-reload dev mode — daemon (air) + Vite frontend (HMR) in parallel
# ---------------------------------------------------------------------------

# Ensure air is installed; install it automatically if missing.
check-air:
	@command -v air >/dev/null 2>&1 || { \
		echo "→ Installing air (Go hot-reload watcher)…"; \
		go install github.com/air-verse/air@latest; \
	}

# Start daemon with hot-reload + Vite HMR frontend in parallel.
# Press Ctrl+C once to stop both.
#
#   Daemon   → http://127.0.0.1:63987  (air rebuilds on *.go changes)
#   MCP      → http://127.0.0.1:63988  (JSON-RPC 2.0)
#   Frontend → http://127.0.0.1:63989  (Vite HMR, proxies /api → :63987, /mcp → :63988)
dev: check-air
	@cd frontend && npm install --prefer-offline --silent 2>/dev/null
	@echo ""
	@echo "┌──────────────────────────────────────────────────────────┐"
	@echo "│  nexusOrchestrator — dev mode                            │"
	@echo "│                                                          │"
	@echo "│  Starting daemon via air (hot-reload)…                   │"
	@echo "└──────────────────────────────────────────────────────────┘"
	@echo ""
	@trap 'kill 0' INT; \
	  air & \
	  AIR_PID=$$!; \
	  echo "⏳ Waiting for daemon to become healthy…"; \
	  for i in $$(seq 1 30); do \
	    if curl -sf http://127.0.0.1:63987/api/health >/dev/null 2>&1; then \
	      echo "✓ Daemon healthy on :63987"; \
	      break; \
	    fi; \
	    if [ "$$i" = "30" ]; then \
	      echo "⚠  Daemon did not become healthy after 30s — starting frontend anyway"; \
	    fi; \
	    sleep 1; \
	  done; \
	  echo ""; \
	  echo "┌──────────────────────────────────────────────────────────┐"; \
	  echo "│  All services starting                                   │"; \
	  echo "│                                                          │"; \
	  echo "│  Daemon   → http://127.0.0.1:63987  (HTTP API)           │"; \
	  echo "│  MCP      → http://127.0.0.1:63988  (JSON-RPC 2.0)      │"; \
	  echo "│  Frontend → http://127.0.0.1:63989  (Vite HMR)          │"; \
	  echo "│  Discovery→ http://127.0.0.1:63987/.well-known/nexus.json│"; \
	  echo "│  How-to   → http://127.0.0.1:63987/api/howto             │"; \
	  echo "│                                                          │"; \
	  echo "│  Ctrl+C to stop all                                      │"; \
	  echo "└──────────────────────────────────────────────────────────┘"; \
	  echo ""; \
	  (cd frontend && npm run dev) & \
	  wait

# Backend only — daemon hot-reload without the frontend.
dev-daemon: check-air
	air

# ---------------------------------------------------------------------------
# Desktop GUI (Wails — native only, requires wails CLI)
# ---------------------------------------------------------------------------
build-gui: build-frontend
	@echo "Building Wails desktop application..."
	@mkdir -p $(DIST_DESKTOP)
	@if command -v wails >/dev/null 2>&1; then \
		set -e; \
		cli=$$(wails version 2>/dev/null | grep -Eo 'v[0-9]+\.[0-9]+\.[0-9]+' | head -1); \
		if [ -n "$(WAILS_GOMOD)" ] && [ "$$cli" != "$(WAILS_GOMOD)" ]; then \
			echo "wails CLI $$cli does not match go.mod $(WAILS_GOMOD): go install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_GOMOD)"; exit 1; fi; \
		wails build -clean -ldflags "-s -w -X 'main.version=$(VERSION)' -X 'main.commit=$(GIT_COMMIT)' -X 'main.buildDate=$(BUILD_DATE)'"; \
		test -d build/bin || { echo "wails produced no build/bin (CLI $$(wails version 2>/dev/null | tail -1) vs go.mod $(WAILS_GOMOD))"; exit 1; }; \
		cp -r build/bin/* $(DIST_DESKTOP)/; \
		echo "  → $(DIST_DESKTOP)/"; \
	else \
		echo "  ⚠  wails not installed, skipping GUI build"; \
	fi
# NOTE: build/bin/ is used by Wails for its raw output; build/desktop/ is the
# final packaged artifact for distribution.

# Windows GUI build — uses -H windowsgui to suppress the console window.
# Requires wails CLI and a Windows-capable cross-compilation environment.
build-gui-windows-amd64:
	GOOS=windows GOARCH=amd64 \
		wails build -platform windows/amd64 \
		-ldflags "-s -w -H windowsgui -X 'main.version=$(VERSION)' -X 'main.commit=$(GIT_COMMIT)' -X 'main.buildDate=$(BUILD_DATE)'"
	@echo "Built → build/bin/"

# ---------------------------------------------------------------------------
# Cross-compile all platforms (CLI + daemon only; GUI is native-only)
# ---------------------------------------------------------------------------
build-all: build-linux-amd64 build-linux-arm64 build-darwin-amd64 build-darwin-arm64 build-windows-amd64 build-frontend build-vscode build-gui
	@echo "All cross-platform builds complete → $(DIST)/"

build-linux-amd64:
	@mkdir -p $(DIST)/linux_amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_CLI) ./cmd/nexus-cli/...
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_SUBMIT) ./cmd/nexus-submit/...
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_ROUTER) ./cmd/nexus-router/...
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_RUNNER) ./cmd/nexus-runner/...
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target x86_64-linux-musl" \
		CXX="zig c++ -target x86_64-linux-musl" \
		go build $(LINUX_BUILD_FLAGS) -ldflags "$(LINUX_LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_DAEMON) ./cmd/nexus-daemon/...
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target x86_64-linux-musl" \
		CXX="zig c++ -target x86_64-linux-musl" \
		go build $(LINUX_BUILD_FLAGS) -ldflags "$(LINUX_LDFLAGS)" \
		-o $(DIST)/linux_amd64/$(BINARY_BRAIN) ./cmd/nexus-brain/...
	@echo "Built → $(DIST)/linux_amd64/"

build-linux-arm64:
	@mkdir -p $(DIST)/linux_arm64
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_CLI) ./cmd/nexus-cli/...
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_SUBMIT) ./cmd/nexus-submit/...
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_ROUTER) ./cmd/nexus-router/...
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_RUNNER) ./cmd/nexus-runner/...
	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target aarch64-linux-musl" \
		CXX="zig c++ -target aarch64-linux-musl" \
		go build $(LINUX_BUILD_FLAGS) -ldflags "$(LINUX_LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_DAEMON) ./cmd/nexus-daemon/...
	CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target aarch64-linux-musl" \
		CXX="zig c++ -target aarch64-linux-musl" \
		go build $(LINUX_BUILD_FLAGS) -ldflags "$(LINUX_LDFLAGS)" \
		-o $(DIST)/linux_arm64/$(BINARY_BRAIN) ./cmd/nexus-brain/...
	@echo "Built → $(DIST)/linux_arm64/"

build-darwin-amd64:
	@mkdir -p $(DIST)/darwin_amd64
	# macOS cross-arch: pass -arch x86_64 to the native clang via CGO_CFLAGS/CGO_LDFLAGS.
	# Requires Xcode Command Line Tools (xcrun sdk present). Skips gracefully if SDK absent.
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_CLI) ./cmd/nexus-cli/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_SUBMIT) ./cmd/nexus-submit/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_ROUTER) ./cmd/nexus-router/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_RUNNER) ./cmd/nexus-runner/...
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
		CGO_CFLAGS="-arch x86_64 $(FTS5_CFLAGS)" \
		CGO_LDFLAGS="-arch x86_64" \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_DAEMON) ./cmd/nexus-daemon/... || \
		(echo "NOTE: build-darwin-amd64 requires Xcode SDK with x86_64 support — skipped."; exit 0)
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 \
		CGO_CFLAGS="-arch x86_64 $(FTS5_CFLAGS)" \
		CGO_LDFLAGS="-arch x86_64" \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_amd64/$(BINARY_BRAIN) ./cmd/nexus-brain/... || \
		(echo "NOTE: build-darwin-amd64 requires Xcode SDK with x86_64 support — skipped."; exit 0)
	@echo "Built → $(DIST)/darwin_amd64/"

build-darwin-arm64:
	@mkdir -p $(DIST)/darwin_arm64
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_CLI) ./cmd/nexus-cli/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_SUBMIT) ./cmd/nexus-submit/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_ROUTER) ./cmd/nexus-router/...
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_RUNNER) ./cmd/nexus-runner/...
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_DAEMON) ./cmd/nexus-daemon/...
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/darwin_arm64/$(BINARY_BRAIN) ./cmd/nexus-brain/...
	@echo "Built → $(DIST)/darwin_arm64/"

build-windows-amd64:
	@mkdir -p $(DIST)/windows_amd64
	# NOTE: for the GUI binary (main.go), use LDFLAGS_WIN_GUI (-H windowsgui) to suppress the console window.
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_CLI).exe ./cmd/nexus-cli/...
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_SUBMIT).exe ./cmd/nexus-submit/...
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_ROUTER).exe ./cmd/nexus-router/...
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_RUNNER).exe ./cmd/nexus-runner/...
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target x86_64-windows-gnu" \
		CXX="zig c++ -target x86_64-windows-gnu" \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_DAEMON).exe ./cmd/nexus-daemon/...
	CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
		CGO_CFLAGS="$(ZIG_CFLAGS)" \
		CC="zig cc -target x86_64-windows-gnu" \
		CXX="zig c++ -target x86_64-windows-gnu" \
		go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/windows_amd64/$(BINARY_BRAIN).exe ./cmd/nexus-brain/...
	@echo "Built → $(DIST)/windows_amd64/"

# ---------------------------------------------------------------------------
# Test & quality
# ---------------------------------------------------------------------------
test:
	CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./...

test-unit:
	CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 ./internal/core/...

test-cover:
	CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go test -race -count=1 -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report → coverage.html"

# Local-only (never in CI: too many workflow minutes). See docs/mutation-testing.md.
mutation:
	./scripts/mutation.sh

# Local performance check against scripts/bench-baseline.txt (`./scripts/bench.sh --record` rewrites it).
# Regenerate docs/contract/ from the code. A test fails when the committed files differ (CI runs it).
contract:
	CGO_CFLAGS="$(CGO_CFLAGS)" go run ./cmd/nexus-contract

bench:
	./scripts/bench.sh

vet:
	go vet ./...

lint:
	$(GOLANGCI_LINT) run ./...

# ---------------------------------------------------------------------------
# Code quality — format, fix, lint everything in one go
# ---------------------------------------------------------------------------

# Go: auto-format + vet + lint with auto-fix (only tracked Go dirs; never node_modules)
nice-go:
	@echo "── Go: formatting ──"
	@gofmt -w main.go app.go *_test.go cmd internal
	@echo "── Go: vet ──"
	@CGO_ENABLED=1 CGO_CFLAGS="-DSQLITE_ENABLE_FTS5" go vet ./...
	@echo "── Go: lint + auto-fix ──"
	@$(GOLANGCI_LINT) run --fix ./...
	@echo "── Go: clean ✓ ──"

# Frontend + docs: real type-check (tsconfig.app.json), TSDoc gate, prettier on sources
nice-frontend: check-node
	@test -d node_modules || npm install --prefer-offline --silent
	@test -d frontend/node_modules || (cd frontend && npm install --prefer-offline --silent)
	@test -d docs/node_modules || (cd docs && npm install --prefer-offline --silent)
	@echo "── Frontend: type-check ──"
	@cd frontend && npm run --silent typecheck
	@echo "── Frontend: TSDoc ──"
	@cd frontend && npm run --silent check:docs
	@echo "── Frontend: duplicated blocks ──"
	@node scripts/check-ts-duplicates.mjs 10
	@echo "── Frontend: unused exports ──"
	@node scripts/check-ts-unused-exports.mjs
	@echo "── Docs site: type-check ──"
	@cd docs && npm run --silent type-check
	@echo "── Prettier ──"
	@npx --no-install prettier --write "frontend/src/**/*.{ts,vue,css}" "docs/src/**/*.{ts,vue,css}" >/dev/null
	@echo "── Frontend: clean ✓ ──"

# Everything: Go + Frontend
nice: nice-go nice-frontend
	@echo ""
	@echo "┌──────────────────────────────────┐"
	@echo "│  All nice — code is clean ✓      │"
	@echo "└──────────────────────────────────┘"

# ---------------------------------------------------------------------------
# Housekeeping
# ---------------------------------------------------------------------------
clean:
	# Remove generated build outputs — preserves build/darwin/ and build/windows/ (Wails resources)
	rm -rf build/bin build/native build/desktop build/vscode build/docs build/frontend
	rm -rf build/linux_amd64 build/linux_arm64
	rm -rf build/darwin_amd64 build/darwin_arm64
	rm -rf build/windows_amd64
	rm -f coverage.out coverage.html
	rm -f vscode-extension/*.vsix


# ---------------------------------------------------------------------------
# Upgrade all dependencies (Node + Go)
# ---------------------------------------------------------------------------

upgrade-latest:
	@echo "── Upgrading all Node.js packages (ncu) ──"
	@for pkg in package.json frontend/package.json github-action/package.json vscode-extension/package.json docs/package.json; do \
	  if [ -f "$$pkg" ]; then \
	    dir=$$(dirname "$$pkg"); \
	    echo "→ $$pkg"; \
	    (cd "$$dir" && npx -y npm-check-updates && npx -y npm-check-updates -u --doctor); \
	  fi; \
	done
	@echo "── Upgrading Go modules to latest 1.27+ ──"
	@if [ -f go.mod ]; then \
	  go get -u=patch ./...; \
	  go get -u ./...; \
	  go mod tidy; \
	  go mod verify; \
	  echo "✓ Go modules upgraded"; \
	fi
	@echo "── All dependencies checked for latest versions ──"

# ---------------------------------------------------------------------------
# Version display and package sync
# ---------------------------------------------------------------------------
version:
	@echo "$(VERSION) (commit: $(GIT_COMMIT), built: $(BUILD_DATE))"

version-sync:
	@bash scripts/version-sync.sh "$(VERSION)"

# ---------------------------------------------------------------------------
# Releases are made by release-please, not by hand (see docs/releasing.md)
# ---------------------------------------------------------------------------
release release-alpha release-beta release-rc:
	@echo "Releases are made by release-please: merge develop into main, then merge the"
	@echo "'chore(main): release X.Y.Z' pull request. See docs/releasing.md."
	@echo "Next beta from develop: v$$(bash scripts/next-version.sh)"
	@exit 1

# ---------------------------------------------------------------------------
# Docker — build image locally and push to ghcr.io
# ---------------------------------------------------------------------------
docker-build:
	docker build \
		--build-arg VERSION=$(VSIX_VERSION) \
		--build-arg COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(IMAGE):$(VSIX_VERSION) \
		-t $(IMAGE):latest \
		.
	@echo "Built → $(IMAGE):$(VSIX_VERSION)"

# Headless image: HTTP API, MCP and CLI without the web frontend (no Node build stage).
docker-build-headless:
	docker build --build-arg UI=none \
		--build-arg VERSION=$(VSIX_VERSION) \
		--build-arg COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_DATE=$(BUILD_DATE) \
		-t $(IMAGE):$(VSIX_VERSION)-headless \
		.
	@echo "Built → $(IMAGE):$(VSIX_VERSION)-headless"

docker-push:
	docker push $(IMAGE):$(VSIX_VERSION)
	docker push $(IMAGE):latest
	@echo "Pushed → $(IMAGE):$(VSIX_VERSION)"

# Quick local smoke-run: mounts ~/.nexus as /data, exposes both ports
docker-run:
	docker run --rm \
		-p 63987:63987 \
		-p 63988:63988 \
		-v "$(HOME)/.nexus:/data" \
		$(IMAGE):$(VSIX_VERSION)

help:
	@echo ""
	@echo "nexusOrchestrator — run 'make <target>'"
	@echo ""
	@echo "Use it (start here):"
	@echo "  make start                  Build + run the daemon with one shared DB (~/.nexus/nexus.db); full UI at /app/"
	@echo "  make web                    Rebuild the full UI that the daemon embeds (Node >= 22)"
	@echo "  make start-bg / make stop   Same daemon, detached (pid + log in ~/.nexus) / stop it"
	@echo "  make dogfood                Start the daemon and load THIS repo's CLAUDE.md into it"
	@echo "  make status                 Is the daemon running? Which providers does it see?"
	@echo "  make connect                Print how to register it with Claude Code / Desktop / VS Code"
	@echo "  make init-project PROJECT=/path   Teach it a project (ingests its CLAUDE.md)"
	@echo "  (full walkthrough: docs/using-nexus.md)"
	@echo ""
	@echo "Build:"
	@echo "  make build                  Native CLI + daemon (current OS/arch)"
	@echo "  make build-gui              Desktop GUI (Wails, native)"
	@echo "  make build-gui-windows-amd64 Desktop GUI (Wails, Windows AMD64)"
	@echo "  make build-frontend         Vite GUI assets → build/frontend/"
	@echo "  make build-vscode           VS Code extension bundle + VSIX (version-stamped)"
	@echo "  make build-dev              build-frontend + build-vscode"
	@echo "  make build-all              Cross-compile all platforms"
	@echo "  make build-linux-amd64      Linux x86-64 (static, musl)"
	@echo "  make build-linux-arm64      Linux ARM64  (static, musl)"
	@echo "  make build-darwin-amd64     macOS x86-64"
	@echo "  make build-darwin-arm64     macOS ARM64 (Apple Silicon)"
	@echo "  make build-windows-amd64    Windows x86-64"
	@echo ""
	@echo "Dev:"
	@echo "  make dev                    daemon (air, health-wait) + Vite HMR"
	@echo "  make dev-daemon             daemon hot-reload only"
	@echo ""
	@echo "Test & quality:"
	@echo "  make test                   All tests with -race"
	@echo "  make test-unit              Core service tests only"
	@echo "  make test-cover             Tests + HTML coverage report"
	@echo "  make contract               Regenerate the published service contract (docs/contract/) from the code"
	@echo "  make vet                    go vet ./..."
	@echo "  make lint                   golangci-lint run ./..."
	@echo "  make nice                   Fix + check everything (Go and frontend/docs)"
	@echo "  make nice-go                gofmt + go vet + golangci-lint --fix"
	@echo "  make nice-frontend          Type-check, TSDoc gate and prettier (frontend + docs)"
	@echo "  make mutation               Local-only mutation testing (never in CI)"
	@echo ""
	@echo "Versioning:"
	@echo "  make version                Show current version + commit + build date"
	@echo "  make version-sync           Stamp version into all package manifests"
	@echo "  make release               Explains the release flow (release-please)"
	@echo "  Betas: develop -> vX.(Y+1).0-beta.N; stable: release-please -> vX.Y.Z"
	@echo ""
	@echo "Docker (ghcr.io/el-j/nexus-orchestrator):"
	@echo "  make docker-build           Build image locally (nexus-daemon)"
	@echo "  make docker-build-headless  Build the image without the web frontend (HTTP, MCP, CLI)"
	@echo "  make docker-push            Push to ghcr.io"
	@echo "  make docker-run             Run locally on :63987/:63988 with ~/.nexus as /data"
	@echo "  (CI: .github/workflows/docker.yml auto-builds on every vX.Y.Z tag)"
	@echo ""
	@echo "Other:"
	@echo "  make upgrade-latest         Upgrade all Node.js and Go dependencies to latest"
	@echo "  make clean                  Remove build/ output subdirs"
	@echo "  wails dev                   Wails hot-reload dev mode"
	@echo "  wails build                 Production Wails binary"
	@echo ""
