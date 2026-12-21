# orbit — native macOS storage and system tools.
#
#   make            build the Go executable
#   make run        build and launch a permission-identifiable .app bundle
#   make run-raw    launch a temporary executable for bridge debugging
#   make test       run the unit test suite
#   make vet        run the Go static checker
#   make dev        run the MyGo dev server (live reload)
#   make app        package the .app bundle and a .dmg into build/
#   make check      vet + test, the quick local gate
#   make ci         run the full GitHub CI gate locally before release
#   make clean      remove build products
#
# Override the toolchain when needed, e.g. in a restricted sandbox:
#   make build GO=/path/to/go MYGO=/path/to/mygo
#
## Go environment — sandbox / toolchain setup, explained at the top of this file
#
# A sandboxed shell often gets a read-only module cache and build cache, and
# then `go build`/`go test` fail with "permission denied" on $HOME/go/pkg/mod.
# Point all three at a writable directory before running anything:
#
#   export GOPATH=/tmp/gopath GOMODCACHE=/tmp/gopath/pkg/mod GOCACHE=/tmp/gocache
#
# MyGo targets use the CLI on PATH, or run the pinned v0.6.4 through Go when
# it is absent. To preinstall the CLI:
#
#   go install github.com/egoist/mygo/cmd/mygo@v0.6.4
#   export PATH="$(go env GOPATH)/bin:$PATH"   # or: /tmp/gopath/bin
#
# `make doctor` checks MyGo and the rest of the toolchain.
#
# `make app` writes into $(OUT_DIR)/<goos>-<goarch>/ — on Apple silicon that is
# build/darwin-arm64/orbit.app plus a .dmg beside it. The per-platform
# subdirectory comes from MyGo, so do not expect build/orbit.app.

APP_NAME := orbit
BIN      := mole-studio
OUT_DIR  := build
GO       ?= go
MYGO     ?= $(if $(shell command -v mygo 2>/dev/null),mygo,$(GO) run github.com/egoist/mygo/cmd/mygo@v0.6.4)
NODE     ?= node

.PHONY: all build run run-raw test test-ui-webkit vet dev app app-nodmg generate set-version doctor check ci clean help mole-sync

all: build

## Build the Go executable at ./mole-studio. On its own it shows MyGo's
## "No frontend" page, because nothing is embedded: run it as
## MYGO_FRONTEND_DIST=Resources/src-ui ./mole-studio, or use `make run`.
build:
	$(GO) build -v -o $(BIN) .

## Build and launch a stable macOS app bundle so permission ownership is explicit.
run:
	GO="$(GO)" MYGO="$(MYGO)" OUT_DIR="$(OUT_DIR)" bash scripts/run-app.sh

## Temporary plain executable for bridge debugging; permissions belong to its launcher.
run-raw:
	MYGO_FRONTEND_DIST=Resources/src-ui $(GO) run .

## Run the unit test suite.
test:
	$(GO) test ./... -count=1
	$(NODE) scripts/test-ui.cjs
	$(NODE) scripts/test-run.cjs
	$(NODE) scripts/test-i18n.cjs
	$(NODE) scripts/test-i18n-go.cjs

## Render and verify isolated UI fixtures in macOS WebKit (requires the Xcode command-line tools).
test-ui-webkit:
	$(NODE) scripts/webkit-fixtures.cjs .review/webkit
	xcrun swiftc scripts/test-webkit.swift -o .review/webkit/test-webkit
	.review/webkit/test-webkit Resources/src-ui/index.html .review/webkit

## List upstream tw93/Mole changes to the rules orbit ported (see scripts/mole-sync.sh).
mole-sync:
	scripts/mole-sync.sh $(MOLE_TAG)

## Run the Go static checker.
vet:
	$(GO) vet ./...

## Run the MyGo dev server with live reload.
dev:
	$(MYGO) dev

## Package the app bundle and a .dmg (build/darwin-arm64/orbit.app).
app:
	$(MYGO) build

## Package the app bundle only, no .dmg.
app-nodmg:
	$(MYGO) build --skip-dmg

## Regenerate the typed TypeScript client (mygo.ts) from the bound services.
generate:
	$(MYGO) generate

## Write a version into mygo.json — the one place the version lives locally.
## Releases take their version from the Git tag instead; see README "Releases".
set-version:
	@test -n "$(VERSION)" || { echo "usage: make set-version VERSION=x.y.z" >&2; exit 2; }
	scripts/set-version.sh "$(VERSION)"

## Check the toolchain MyGo needs (Go, the CLI, packaging dependencies).
doctor:
	$(MYGO) doctor

## Vet and test — quick local gate.
check: vet test

## Mirror .github/workflows/ci.yml locally (gofmt, vet, generate, test, race, WebKit, bundle).
ci:
	GO="$(GO)" NODE="$(NODE)" bash scripts/check-ci.sh

## Remove build products.
clean:
	rm -rf $(BIN) $(OUT_DIR) .mygo

help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## /  /'
