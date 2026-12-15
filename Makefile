.DEFAULT_GOAL := build

GO ?= go
NPM ?= npm
WAILS_VERSION ?= v2.6.0
WAILS ?= $(shell if command -v wails >/dev/null 2>&1; then command -v wails; else printf '%s/bin/wails' "$$($(GO) env GOPATH)"; fi)

CLIENT_DIR := client
FRONTEND_DIR := $(CLIENT_DIR)/frontend
SERVER_OUT := bin/servlab-music-server

.PHONY: all build frontend backend wails server dev dev-frontend test vet help

all: build server

build: backend

frontend:
	$(NPM) --prefix $(FRONTEND_DIR) ci
	$(NPM) --prefix $(FRONTEND_DIR) run build

backend: frontend wails
	cd $(CLIENT_DIR) && $(WAILS) build -s -trimpath

wails:
	@if ! command -v "$(WAILS)" >/dev/null 2>&1 && [ ! -x "$(WAILS)" ]; then \
		printf 'Wails CLI not found; installing %s...\n' '$(WAILS_VERSION)'; \
		$(GO) install github.com/wailsapp/wails/v2/cmd/wails@$(WAILS_VERSION); \
	fi
	@if ! command -v "$(WAILS)" >/dev/null 2>&1 && [ ! -x "$(WAILS)" ]; then \
		printf 'Wails CLI is still unavailable at %s after installation.\n' '$(WAILS)' >&2; \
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

help:
	@printf '%s\n' \
	  'make build         Build Vue frontend and Wails client' \
	  'make frontend      Install npm dependencies and build Vue' \
	  'make backend       Build Wails client (frontend is built first)' \
	  'make wails         Install Wails CLI if it is missing' \
	  'make server        Build ServLab Music Server' \
	  'make all           Build client and server' \
	  'make dev           Run Wails development mode' \
	  'make dev-frontend  Run Vite development server' \
	  'make test          Run server and client Go tests' \
	  'make vet           Run Go vet for both modules'
