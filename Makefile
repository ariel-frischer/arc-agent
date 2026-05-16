
.PHONY: help install i deps test test-v test-coverage lint lint-go format clean build bin install-global go-install run benchmark uninstall check-release-version check-public-main release patch minor major prep-release

MODULE_PATH=github.com/ariel-frischer/arc-agent
PRIVATE_MAIN_PATHS=AGENTS.md CLAUDE.md .agents .beads .autospec .claude docs/internal specs graphify-out
VERSION?=$(shell git tag --sort=-v:refname 2>/dev/null | head -1)
ifeq ($(VERSION),)
  VERSION=dev
endif
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-ldflags="-X ${MODULE_PATH}/internal/version.Version=${VERSION} \
                   -X ${MODULE_PATH}/internal/version.Commit=${COMMIT} \
                   -X ${MODULE_PATH}/internal/version.BuildDate=${BUILD_DATE} \
                   -s -w"

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: deps ## Download dependencies

deps: ## Download dependencies
	go mod download

i: install ## Alias for install

install-global: go-install ## Install arc-agent globally to GOPATH/bin

go-install: ## Install arc-agent globally to GOPATH/bin
	go install ${LDFLAGS} ./cmd/arc-agent/

test: ## Run tests
	go test ./...

test-v: ## Run tests (verbose)
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -race -coverprofile=coverage.out ./...

lint: lint-go ## Run all linters

lint-go: ## Run Go linters
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, running go vet"; \
		go vet ./...; \
	fi

format: ## Format code
	go fmt ./...

clean: ## Clean build artifacts
	go clean
	rm -rf bin/ coverage.out

build: ## Build binary with version info
	go build ${LDFLAGS} -o bin/arc-agent ./cmd/arc-agent/

bin: build ## Alias for build; writes bin/arc-agent

run: ## Run main package
	go run ${LDFLAGS} ./cmd/arc-agent/

benchmark: ## Experimental fixed-output scorecard for maintainers
	go run -tags dev ${LDFLAGS} ./cmd/arc-agent/ benchmark evaluate --no-mermaid

uninstall: ## Uninstall arc-agent
	@./uninstall.sh

##@ Release
check-release-version:
	@if [ "$(origin VERSION)" = "file" ] || [ -z "$(VERSION)" ]; then \
		echo "Error: VERSION is required (e.g., make prep-release VERSION=v0.1.0)"; \
		exit 1; \
	fi

prep-release: check-release-version ## Validate a release locally without tagging or publishing (usage: make prep-release VERSION=v0.1.0)
	@./scripts/release.sh $(VERSION)

check-public-main: ## Fail if private agent/workflow files are present on GitHub main
	@failed=0; \
	for path in $(PRIVATE_MAIN_PATHS); do \
		if git ls-files --error-unmatch "$$path" >/dev/null 2>&1; then \
			echo "Private workflow path must not be tracked on GitHub main: $$path"; \
			failed=1; \
		fi; \
	done; \
	if [ "$$failed" -ne 0 ]; then \
		exit 1; \
	fi

release: prep-release ## Validate, create, and push a release tag for CI publishing (usage: make release VERSION=v1.0.0)
	git tag -a $(VERSION) -m "Release $(VERSION)"
	git push origin $(VERSION)
	@if git remote get-url github >/dev/null 2>&1; then \
		git push github HEAD:main; \
		git push github $(VERSION); \
	fi

patch: ## Bump patch version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.%d.%d", $$1, $$2, $$3+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)

minor: ## Bump minor version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.%d.0", $$1, $$2+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)

major: ## Bump major version and release
	$(eval CURRENT=$(shell git tag --sort=-v:refname | head -1 | sed 's/^v//'))
	$(eval NEXT=v$(shell echo $(CURRENT) | awk -F. '{printf "%d.0.0", $$1+1}'))
	@echo "Bumping $(CURRENT) -> $(NEXT)"
	$(MAKE) release VERSION=$(NEXT)
