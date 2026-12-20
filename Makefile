# This Makefile is shared by ocpp16types, ocpp16messages, ocpp16j,
# ocpp201types, ocpp21types and ocpp21messages. Keep the copies the same: the
# module path comes from go.mod.

MODULE := $(shell go list -m)
NAME := $(notdir $(MODULE))
DATE := $(shell date +%Y)
FUZZTIME ?= 5s
FUZZPROCS ?= 4
BENCHTIME ?= 1s
# Packages left out of the coverage profile: test suites and test helpers.
COVERPKG = $$(go list ./... | grep -v -e /scripts -e /tests -e tests_ -e /internal/testutil | tr '\n' ',' | sed 's/,$$//')
# Build tags of the opt-in suites. 386 has no race detector, so its go vet
# leaves the race tag out. The 32-bit go vet sets GOOS=linux, because Go has
# no darwin/386 port: go vet only type-checks, so it runs on macOS too.
TAGS := race,fuzz,bench
TAGS_386 := fuzz,bench
# markdownlint-cli version for lint-md, the same as in CI.
MARKDOWNLINT_VERSION ?= 0.45.0

##@ Helpers
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34m$(NAME)\033[0m\tCopyright (c) ${DATE} Alexis Sanchez\n \n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Testing
test: ## Run all tests starting with "Test" and collect coverage.
	@echo "\n--- \033[1;32mExecute Unit Test\033[0m ---"
	@rm -rf reports && mkdir -p reports
	@go test -mod=readonly -count=1 \
		-coverpkg=$(COVERPKG) \
		-coverprofile=reports/coverage.out \
		-v ./... >reports/test.txt
	@echo "\n--- \033[32mCoverage Percentage\033[0m:"
	@go tool cover -func=reports/coverage.out | tail -1 | awk -F" " '{print $$NF}'

test-coverage: test ## Generate a detailed HTML coverage report in reports/coverage.html.
	@go tool cover -html=reports/coverage.out -o reports/coverage.html
	@echo "Coverage report: reports/coverage.html"

test-example: ## Run documentation-based example tests to verify correctness of usage examples.
	@echo "\n--- \033[1;32mTest Examples\033[0m ---"
	@go test -mod=readonly -v -run '^Example' ./...

test-all: lint test test-example test-fuzz test-bench test-race ## Run lint and every test suite, as before a release.

test-fuzz: ## Run each fuzzer in ./tests_fuzz for FUZZTIME (fuzz build tag).
	@echo "\n--- \033[1;32mRun fuzzers\033[0m ---"
	@LIST=$$(go test -tags=fuzz -list Fuzz ./tests_fuzz) || { echo "$$LIST"; exit 1; }; \
	FUZZES=$$(echo "$$LIST" | grep '^Fuzz'); \
	if [ -z "$$FUZZES" ]; then \
		echo "No fuzz tests found"; \
	else \
		for fuzz in $$FUZZES; do \
			echo "\n>>> Fuzzing $$fuzz"; \
			GOMAXPROCS=$(FUZZPROCS) go test -tags=fuzz -run=^$$ -fuzz=^$$fuzz$$ -fuzztime=$(FUZZTIME) ./tests_fuzz || exit $$?; \
		done; \
	fi

test-race: ## Run the full test suite with the race detector (and the race build tag).
	@echo "\n--- \033[1;32mRun race detector\033[0m ---"
	@go test -race -tags=race ./...

test-bench: ## Run benchmarks (./tests_benchmark, bench build tag) and save results to reports/bench.txt.
	@echo "\n--- \033[1;32mRun benchmarks\033[0m ---"
	@mkdir -p reports
	@go test -tags=bench -run=^$$ -bench=. -benchmem -benchtime=$(BENCHTIME) ./tests_benchmark >reports/bench.txt; \
	status=$$?; cat reports/bench.txt; exit $$status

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
lint: ## Run golangci-lint (it includes staticcheck) and go vet, on every suite. Fails on any finding.
	@mkdir -p reports
	@golangci-lint --config golangci.yml run --build-tags=$(TAGS) ./...; \
	status=$$?; cat reports/golangci-lint.txt; exit $$status
	@go vet -tags=$(TAGS) ./...
	@GOOS=linux GOARCH=386 go vet -tags=$(TAGS_386) ./...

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

.PHONY: help test test-coverage test-example test-all test-fuzz test-race test-bench api-diff release-check lint lint-md format pkgsite
