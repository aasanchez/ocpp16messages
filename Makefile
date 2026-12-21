# This Makefile is shared by ocpp16types, ocpp16messages, ocpp16j,
# ocpp201types, ocpp21types and ocpp21messages. Keep the copies the same: the
# module path comes from go.mod.

MODULE := $(shell go list -m)
NAME := $(notdir $(MODULE))
DATE := $(shell date +%Y)
FUZZ_TIME ?= 5s
FUZZPROCS ?= 4
BENCH_TIME ?= 1s
# Bash with pipefail, so a test run piped to tee still fails the target.
SHELL := /bin/bash
.SHELLFLAGS := -o pipefail -c
# Coverage floors of docs/testing.md section 8, per package, all levels.
COVER_FLOOR ?= 90
COVER_FLOOR_CMD ?= 50
# Packages held to no floor: test helpers, scripts and generated code.
COVER_SKIP ?= /internal/testutil(/|$$)|/scripts(/|$$)|/gen(/|$$)
# Test tooling from github.com/evcorehq/testkit, at one version.
TESTKIT_VERSION ?= latest
COVERFLOOR ?= go run github.com/evcorehq/testkit/cmd/coverfloor@$(TESTKIT_VERSION)
TESTLEVELS ?= go run github.com/evcorehq/testkit/cmd/testlevels@$(TESTKIT_VERSION)
# markdownlint-cli version for lint-md, the same as in CI.
MARKDOWNLINT_VERSION ?= 0.45.0

##@ Helpers
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34m$(NAME)\033[0m\tCopyright (c) ${DATE} Alexis Sanchez\n \n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Testing (docs/testing.md)
test: test-coverage test-fuzz ## Every level but bench and e2e: the coverage run, then the fuzzers.

check: lint test-unit test-functional test-integration ## Lint, unit, functional and integration tests, and build: what CI checks.
	@go build ./...

test-unit: ## Unit tests only (*_test.go, -tags=unit). No Docker.
	@echo -e "\n--- \033[1;32mUnit tests\033[0m ---"
	@go test -mod=readonly -count=1 -tags=unit ./...

test-functional: ## Functional tests only (*_functional_test.go, -tags=functional). No Docker.
	@echo -e "\n--- \033[1;32mFunctional tests\033[0m ---"
	@go test -mod=readonly -count=1 -tags=functional ./...

test-integration: ## Integration tests only (*_integration_test.go, -tags=integration). Needs Docker.
	@echo -e "\n--- \033[1;32mIntegration tests\033[0m ---"
	@TESTDB_REQUIRE_DOCKER=1 go test -mod=readonly -count=1 -tags=integration ./...

test-race: ## Every level under the race detector. Integration tests skip without Docker.
	@echo -e "\n--- \033[1;32mRace detector\033[0m ---"
	@go test -mod=readonly -race -count=1 ./...

test-coverage: ## Every level once, under -race, each package held to COVER_FLOOR (cmd/* to COVER_FLOOR_CMD). Needs Docker.
	@echo -e "\n--- \033[1;32mCoverage\033[0m ---"
	@mkdir -p reports
	@TESTDB_REQUIRE_DOCKER=1 go test -mod=readonly -race -count=1 -covermode=atomic \
		-coverprofile=reports/coverage.out ./... | tee reports/test.txt
	@$(COVERFLOOR) -floor $(COVER_FLOOR) -cmd-floor $(COVER_FLOOR_CMD) -skip '$(COVER_SKIP)' reports/test.txt

test-coverage-html: test-coverage ## Write the coverage report to reports/coverage.html.
	@go tool cover -html=reports/coverage.out -o reports/coverage.html
	@echo "Coverage report: reports/coverage.html"

test-example: ## Run the runnable examples (Example functions) only.
	@echo -e "\n--- \033[1;32mExamples\033[0m ---"
	@go test -mod=readonly -count=1 -run '^Example' ./...

test-fuzz: ## Run each fuzz target for FUZZ_TIME (default 5s), one at a time.
	@echo -e "\n--- \033[1;32mFuzz\033[0m ---"
	@for pkg in $$(go list ./...); do \
		for target in $$(go test -list '^Fuzz' "$$pkg" | grep '^Fuzz'); do \
			echo ">>> $$pkg $$target"; \
			GOMAXPROCS=$(FUZZPROCS) go test -run '^$$' -fuzz="^$$target\$$" -fuzztime=$(FUZZ_TIME) -parallel=2 "$$pkg" || exit $$?; \
		done; \
	done

test-bench: ## Run the benchmarks for BENCH_TIME (default 1s) into reports/bench.txt. Never part of test.
	@echo -e "\n--- \033[1;32mBenchmarks\033[0m ---"
	@mkdir -p reports
	@go test -mod=readonly -run '^$$' -bench=. -benchtime=$(BENCH_TIME) -benchmem ./... | tee reports/bench.txt

test-scripts: ## Run the bats tests of the shell scripts (scripts/*.bats). Needs bats.
	@echo -e "\n--- \033[1;32mScript tests\033[0m ---"
	@bats scripts

##@ API changes
API_BASE ?= origin/main
APIDIFF ?= go run golang.org/x/exp/cmd/apidiff@latest
GORELEASE ?= go run golang.org/x/exp/cmd/gorelease@latest

api-diff: ## List exported API changes compared with API_BASE (a git ref, default origin/main). Reports only.
	@mkdir -p reports
	@git worktree remove --force reports/api-base >/dev/null 2>&1 || true
	@git worktree add --quiet --detach reports/api-base $(API_BASE)
	@(cd reports/api-base && $(APIDIFF) -m -w ../api-base.export $$(go list -m)); \
	status=$$?; \
	if [ $$status -eq 0 ]; then $(APIDIFF) -m reports/api-base.export $(MODULE); status=$$?; fi; \
	git worktree remove --force reports/api-base; \
	exit $$status

release-check: ## List exported API changes since the latest release and suggest the next version. Reports only.
	@$(GORELEASE)

##@ Code Style and Static Analysis
lint: ## Run golangci-lint (it includes staticcheck), go vet and the test-levels check. Fails on any finding.
	@mkdir -p reports
	@golangci-lint --config golangci.yml run ./...; \
	status=$$?; cat reports/golangci-lint.txt; exit $$status
	@go vet ./...
	@GOOS=linux GOARCH=386 go vet ./...
	@$(TESTLEVELS) .

lint-levels: ## Check that each test file belongs to one test level (docs/testing.md section 4).
	@$(TESTLEVELS) .

lint-md: ## Run markdownlint (MARKDOWNLINT_VERSION, needs npx) on every Markdown file. Fails on any finding.
	@npx --yes markdownlint-cli@$(MARKDOWNLINT_VERSION) --config .markdownlint.json --ignore node_modules --ignore reports '**/*.md'

format: ## Format Go code to maintain consistent styling across the codebase.
	@rg --files -g '*.go' | xargs gci write
	@rg --files -g '*.go' | xargs gofumpt -l -w
	@rg --files -g '*.go' | xargs golines -w
	@gofmt -w .

##@ Documentation
pkgsite: ## Start a local pkgsite server to browse Go documentation interactively.
	@echo "Stopping any running pkgsite processes..."
	@pkill pkgsite || true
	@echo "Launching pkgsite in the background..."
	@nohup pkgsite -http=:8080 . > /dev/null 2>&1 &
	@echo "pkgsite server started. Open http://localhost:8080/$(MODULE)"

.PHONY: help test check test-unit test-functional test-integration test-race test-coverage test-coverage-html test-example test-fuzz test-bench test-scripts api-diff release-check lint lint-levels lint-md format pkgsite
