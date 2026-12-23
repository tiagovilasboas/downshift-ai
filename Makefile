.PHONY: build test lint vet check check-full check-fast check-changed test-changed test-staged vet-staged staticcheck-staged test-mods hooks hooks-uninstall install build-all clean report e2e bench bench-baseline bench-proof bench-h2h panel-web panel-web-check

BINARY=downshift
# DEVCHECK is the gate binary behind check-full and check-fast. Built, not go run, so a
# failure prints no extra "exit status 1" line; dist/ is git-ignored.
DEVCHECK=dist/devcheck$(shell go env GOEXE)
# GOFMT is the gofmt of the toolchain go.mod selects, the one CI runs. A gofmt
# from an older Go on PATH formats some files differently.
GOFMT := $(shell go env GOROOT)/bin/gofmt$(shell go env GOEXE)

# Version stamp, same main.build* variables as .goreleaser.yml. Falls back to
# "dev" outside a git checkout. Untagged repos get a "main-" prefix.
VERSION := $(shell git describe --tags --dirty 2>/dev/null || (d=$$(git describe --always --dirty 2>/dev/null) && echo main-$$d) || echo dev)
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-ldflags "-s -w -X main.buildVersion=$(VERSION) -X main.buildCommit=$(COMMIT) -X main.buildDate=$(DATE)"

## build: compile the downshift binary
build:
	go build $(LDFLAGS) -o $(BINARY) ./cmd/downshift

## panel-web: rebuild the pane bundled for the app tab and `panel --web` from mods/ (needs bun)
panel-web:
	bun web/panel/build.ts

## panel-web-check: fail when the committed bundle differs from a fresh build (needs bun)
panel-web-check:
	bun web/panel/build.ts --check

## test: run tests with race detector and coverage
test:
	go test -race -cover ./...

## vet: run go vet
vet:
	go vet ./...

## check-fast: gofmt and go vet for host, windows and linux, run concurrently by cmd/devcheck (no tests; quick loop, also run by the pre-push hook)
check-fast:
	@go build -o $(DEVCHECK) ./cmd/devcheck && $(DEVCHECK) -fast

## check: local gate for the files you changed: gofmt, vet (host, windows, linux), go test (cached) on the packages changed since origin/main plus dependents (./... when unsure), all at once; instant when the tree is unchanged since the last green run; CI runs the authoritative full selection
check:
	@go build -o $(DEVCHECK) ./cmd/devcheck && $(DEVCHECK) -changed

## check-full: the whole repository: cmd/devcheck runs the check-fast stages, then go test -count=1 ./... (no cache); slow, run on request
check-full:
	@go build -o $(DEVCHECK) ./cmd/devcheck && $(DEVCHECK)

# Packages a change needs, the same selection CI uses (scripts/ci-test-packages.sh):
# changed packages and their dependents, ./... when unsure, empty when no Go test applies.
CHANGED_PKGS = base=$$(git merge-base origin/main HEAD 2>/dev/null); \
	pkgs=$$(GITHUB_EVENT_NAME=pull_request GITHUB_BASE_SHA=$$base bash scripts/ci-test-packages.sh) || exit 1
STAGED_PKGS = pkgs=$$(bash scripts/staged-packages.sh) || exit 1
STATICCHECK = GOTOOLCHAIN="$$(go env GOVERSION)" go run honnef.co/go/tools/cmd/staticcheck@2026.2.2
ACTIONLINT = GOTOOLCHAIN="$$(go env GOVERSION)" go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
# Subprocess deadlines in tests stretch by this factor (internal/testenv); the hooks
# run while other worktrees load the machine. DOWNSHIFT_EXEC_DEPTH is dropped: a run
# under `downshift compact` would test with it set (CI never does) and, as the tests
# read it, keep a test cache apart from a direct run. cmd/devcheck drops it too.
HOOK_ENV = env -u DOWNSHIFT_EXEC_DEPTH DOWNSHIFT_TEST_TIMEOUT_SCALE=$${DOWNSHIFT_TEST_TIMEOUT_SCALE:-4}
# At most 4 test binaries at once per hook run, so parallel worktrees share the CPUs.
# Through the Go test cache: a package whose inputs (code, env it reads, files it opens)
# did not change keeps its last result. CI and make check-full still run uncached.
HOOK_TEST = $(HOOK_ENV) go test -p $${DOWNSHIFT_HOOK_TEST_P:-4}

## check-changed: gofmt, then go vet (host, windows, linux) on the changed packages and their dependents; manual (the pre-push hook runs make check)
check-changed:
	@echo "[1/2] gofmt -l ."
	@out=$$("$(GOFMT)" -l .); if [ -n "$$out" ]; then echo "$$out"; echo "gofmt: format the files above (gofmt -w <file>)"; exit 1; fi
	@$(CHANGED_PKGS); \
	if [ -z "$$pkgs" ]; then echo "[2/2] go vet: no Go packages changed"; exit 0; fi; \
	echo "[2/2] go vet (host, GOOS=windows, GOOS=linux) $$(echo $$pkgs)"; \
	go vet $$pkgs && GOOS=windows GOARCH=amd64 go vet $$pkgs && GOOS=linux GOARCH=amd64 go vet $$pkgs

## test-changed: go test (cached) on the packages changed since origin/main and their dependents, the CI selection (./... when unsure); manual (the pre-push hook runs make check)
test-changed:
	@$(CHANGED_PKGS); \
	if [ -z "$$pkgs" ]; then echo "[test-changed] no Go packages to test"; exit 0; fi; \
	echo "[test-changed] $$(echo $$pkgs)"; \
	$(HOOK_TEST) $$pkgs

## test-mods: the Claude Code mod's own tests (claude plugin test), only when mods/ changed since origin/main; manual (the pre-push hook runs make check)
test-mods:
	@base=$$(git merge-base origin/main HEAD 2>/dev/null); \
	if [ -n "$$base" ] && git diff --quiet "$$base" HEAD -- mods/; then echo "[test-mods] mods/ unchanged"; exit 0; fi; \
	if ! command -v claude >/dev/null 2>&1; then echo "[test-mods] claude CLI not on PATH; skipped"; exit 0; fi; \
	claude plugin test mods/downshift-agents

## test-staged: go test (cached) on the packages of the staged .go files only (fast); manual (the pre-push hook runs make check)
test-staged:
	@$(STAGED_PKGS); \
	if [ -z "$$pkgs" ]; then echo "[test-staged] no staged Go packages"; exit 0; fi; \
	echo "[test-staged] $$(echo $$pkgs)"; \
	$(HOOK_TEST) $$pkgs

## vet-staged: go vet on the packages of the staged .go files; run by the pre-commit hook
vet-staged:
	@$(STAGED_PKGS); [ -z "$$pkgs" ] || go vet $$pkgs

## staticcheck-staged: staticcheck on the packages of the staged .go files; run by the pre-commit hook
staticcheck-staged:
	@$(STAGED_PKGS); [ -z "$$pkgs" ] || $(STATICCHECK) $$pkgs

## lint-workflows-staged: actionlint on staged GitHub Actions workflows; run by the pre-commit hook
lint-workflows-staged:
	@files=$$(git diff --cached --name-only --diff-filter=ACMR -- '.github/workflows/*.yml' '.github/workflows/*.yaml'); \
	[ -z "$$files" ] || $(ACTIONLINT) $$files

## hooks: install the lefthook git hooks (lefthook.yml); lefthook is pinned as a go.mod tool, so no global install
hooks:
	@git config --local --unset core.hooksPath 2>/dev/null || true
	go tool lefthook install
	@echo "git hooks installed (pre-commit, pre-push). Skip once: LEFTHOOK=0 git commit / git push"

## hooks-uninstall: remove the lefthook git hooks
hooks-uninstall:
	go tool lefthook uninstall

## install: install downshift into GOBIN
install:
	go install $(LDFLAGS) ./cmd/downshift

## build-all: cross-compile for macOS, Linux, Windows
build-all:
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY)-darwin-arm64  ./cmd/downshift
	GOOS=darwin  GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-darwin-amd64  ./cmd/downshift
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-linux-amd64   ./cmd/downshift
	GOOS=linux   GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY)-linux-arm64   ./cmd/downshift
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-windows-amd64.exe ./cmd/downshift

## report: print eval-outcome block (maintainer: full suite in downshift-labs; update docs/benchmark/report.md for public)
report:
	go run ./cmd/downshift eval-outcome --report

## bench: token-savings benchmark over the compressor corpus; rewrites docs/reference/bench.md
bench:
	@DOWNSHIFT_BENCH_WRITE=1 go test -count=1 -run TestBenchReport -v ./internal/compressor

## bench-baseline: rewrite internal/compressor/testdata/bench/baseline.tsv, the floor TestBenchGuard enforces
bench-baseline:
	@DOWNSHIFT_BENCH_BASELINE=1 go test -count=1 -run TestBenchBaselineWrite ./internal/compressor

## clean: remove build artifacts
clean:
	rm -f $(BINARY)
	rm -rf dist/

## help: list targets
help:
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

## e2e: build, then run the end-to-end battery against ./downshift in a temp state dir
e2e: build
	DOWNSHIFT_BIN=./$(BINARY) python3 -I scripts/e2e/battery.py

## bench-proof: run the 1-command offline proof benchmark (compaction, signal retention, anti-loop, cache-safety)
bench-proof: build
	DOWNSHIFT_BIN=./$(BINARY) python3 -I scripts/bench-proof/run.py

## bench-h2h: head-to-head compaction benchmark against the tools found on PATH (rtk); writes dist/bench-h2h.md
bench-h2h: build
	DOWNSHIFT_BIN=./$(BINARY) python3 -I scripts/bench-proof/head_to_head.py
