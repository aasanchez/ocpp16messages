DATE := $(shell date +%Y)
FUZZTIME ?= 5s
FUZZPROCS ?= 4

##@ Helpers
help: ## Display this help message, listing all available targets and their descriptions.
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1;34m${DOCKER_NAMESPACE}\033[0m\tCopyright (c) ${DATE} Alexis Sanchez\n \n\033[1;32mUsage:\033[0m\n  make \033[1;34m<target>\033[0m\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  \033[1;34m%-18s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1;33m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Testing
test: ## Run all tests starting with "Test" and collect coverage.
	@echo "\n--- \033[1;32mExecute Unit Test\033[0m ---"
	@rm -rf reports && mkdir -p reports
	@go clean -cache -testcache -modcache
	@go test -mod=readonly \
		-coverpkg=$$(go list ./... | grep -v -e /scripts -e /tests -e tests_ -e /internal/testutil | tr '\n' ',' | sed 's/,$$//') \
		-coverprofile=reports/coverage.out \
		-v ./... >reports/test.txt
	@echo "\n--- \033[32mCoverage Percentage\033[0m:"
	@go tool cover -func=reports/coverage.out | tail -1 | awk -F" " '{print $$NF}'

test-coverage: test ## Generate and open a detailed HTML coverage report in the default browser.
	@go tool cover -html=reports/coverage.out -o reports/coverage.html
	@open -a "Google Chrome" reports/coverage.html

test-example: ## Run documentation-based example tests to verify correctness of usage examples.
	@echo "\n--- \033[1;32mTest Examples\033[0m ---"
	@go test -mod=readonly -v -run '^Example' ./...

test-all: lint test test-example test-fuzz test-bench test-race

test-fuzz: ## Run fuzzers (requires Go 1.20+); uses fuzz build tag.
	@echo "\n--- \033[1;32mRun fuzzers\033[0m ---"
	@FUZZES=$$(go test -tags=fuzz -list Fuzz ./tests_fuzz | grep '^Fuzz'); \
	if [ -z "$$FUZZES" ]; then \
		echo "No fuzz tests found"; \
	else \
		for fuzz in $$FUZZES; do \
			echo "\n>>> Fuzzing $$fuzz"; \
			GOMAXPROCS=$(FUZZPROCS) go test -tags=fuzz -run=^$$ -fuzz=^$$fuzz$$ -fuzztime=$(FUZZTIME) ./tests_fuzz || exit $$?; \
		done; \
	fi

test-bench: ## Run benchmarks in ./tests_benchmark with the bench build tag.
	@echo "\n--- \033[1;32mRun benchmarks\033[0m ---"
	@go test -tags=bench -run=^$$ -bench=. ./tests_benchmark

test-race: ## Run full test suite with the race detector enabled (race tag optional).
	@echo "\n--- \033[1;32mRun race detector\033[0m ---"
	@go test -race -tags=race ./...

##@ Code Style and Static Analysis
lint: ## Run static analysis, vetting, and linting using golangci-lint and other tools.
	@golangci-lint cache clean || true
	@golangci-lint --config golangci.yml run --build-tags=race,fuzz,bench ./...; \
	status=$$?; cat reports/golangci-lint.txt; exit $$status
	@go vet -tags=race,fuzz,bench ./... > reports/govet.json
	@GOARCH=386 go vet -tags=fuzz,bench ./... >> reports/govet.json

format: ## Format Go code to maintain consistent styling across the codebase.
	@rg --files -g '*.go' | xargs gci write
	@rg --files -g '*.go' | xargs gofumpt -l -w
	@rg --files -g '*.go' | xargs golines -w
	@gofmt -w .

##@ Documentation
pkgsite: ## Start a local pkgsite server to browse Go documentation interactively.
	@echo "Stopping any running pkgsite processes..."
	@pkill pkgsite || true
	@echo "Tidying up Go modules..."
	@go mod tidy
	@echo "Launching pkgsite in the background..."
	@nohup pkgsite -http=:8080 . > /dev/null 2>&1 &
	@echo "pkgsite server started. You can view the documentation at http://localhost:8080/github.com/aasanchez/ocpp16messages"
	@open -a "Google Chrome" http://localhost:8080/github.com/aasanchez/ocpp16messages
