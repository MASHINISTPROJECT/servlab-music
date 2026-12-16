.DEFAULT_GOAL := build

GO ?= go
NPM ?= npm
WAILS_VERSION ?= v2.12.0
WAILS ?= $(shell if command -v wails >/dev/null 2>&1; then command -v wails; else printf '%s/bin/wails' "$$($(GO) env GOPATH)"; fi)

CLIENT_DIR := client
FRONTEND_DIR := $(CLIENT_DIR)/frontend
CLIENT_PLATFORM ?= windows/amd64
SERVER_OUT := bin/servlab-music-server

.PHONY: all build frontend backend wails server dev dev-frontend test vet clean help

all: build

build: backend server

frontend:
	$(NPM) --prefix $(FRONTEND_DIR) ci
	$(NPM) --prefix $(FRONTEND_DIR) run build

backend: frontend wails
	cd $(CLIENT_DIR) && $(WAILS) build -platform $(CLIENT_PLATFORM) -s -trimpath

wails:
	@current_version=''; \
	if command -v "$(WAILS)" >/dev/null 2>&1 || [ -x "$(WAILS)" ]; then \
		current_version="$$("$(WAILS)" version 2>/dev/null | grep -m 1 -o 'v[0-9][0-9.]*')"; \
	fi; \
	if [ "$$current_version" != '$(WAILS_VERSION)' ]; then \
		printf 'Installing Wails CLI %s...\n' '$(WAILS_VERSION)'; \
		$(GO) install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION); \
	fi
	@current_version="$$("$(WAILS)" version 2>/dev/null | grep -m 1 -o 'v[0-9][0-9.]*')"; \
	if [ "$$current_version" != '$(WAILS_VERSION)' ]; then \
		printf 'Wails CLI %s is required, but %s was found at %s.\n' '$(WAILS_VERSION)' "$${current_version:-nothing}" '$(WAILS)' >&2; \
		printf 'Check Go/GOPATH or run make with WAILS=/path/to/wails.\n' >&2; \
		exit 1; \
	fi

server:
	mkdir -p $(dir $(SERVER_OUT))
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w" -o $(SERVER_OUT) ./cmd/servlab-music-server

dev: wails
	cd $(CLIENT_DIR) && $(WAILS) dev

dev-frontend:
	$(NPM) --prefix $(FRONTEND_DIR) run dev

test:
	$(GO) test ./...
	cd $(CLIENT_DIR) && $(GO) test ./...

vet:
	$(GO) vet ./...
	cd $(CLIENT_DIR) && $(GO) vet ./...

clean:
	$(RM) -r $(FRONTEND_DIR)/dist $(CLIENT_DIR)/build/bin
	$(RM) $(SERVER_OUT) $(CLIENT_DIR)/servlab-music-client

help:
	@printf '%s\n' \
	  'make build         Build Windows x64 client and music server' \
	  'make frontend      Install npm dependencies and build Vue' \
	  'make backend       Build Windows x64 client (frontend is built first)' \
	  'make wails         Install or upgrade Wails CLI' \
	  'make server        Build ServLab Music Server' \
	  'make all           Build everything (alias for build)' \
	  'make dev           Run Wails development mode' \
	  'make dev-frontend  Run Vite development server' \
	  'make test          Run server and client Go tests' \
	  'make vet           Run Go vet for both modules' \
	  'make clean         Remove generated binaries and frontend build'
