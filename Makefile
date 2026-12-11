SHELL := /bin/sh
.DEFAULT_GOAL := test

# Keep fixers and checks ordered, including when invoked with make -j.
.NOTPARALLEL:
.PHONY: all clean test lint-go fix-go test-go lint-md lint-makefile lint-yaml
.PHONY: check check-go check-fix check-md check-yaml
.PHONY: build test-e2e

# Hide successful output; show diagnostics and stop immediately on failure.
define run-check
	@printf '* %s ... ' '$(1)'; \
	if output=$$($(2) 2>&1); then \
		printf 'ok\n'; \
	else \
		exit_code=$$?; \
		printf 'FAIL (exit %s)\n' "$$exit_code"; \
		printf '%s\n' "$$output"; \
		exit "$$exit_code"; \
	fi
endef

all: test

# Fix-enabled checks may modify source and configuration files.
test: lint-go fix-go test-go lint-md lint-makefile lint-yaml

# Inspect the current state without rewriting source or configuration files.
check: check-go check-fix test-go check-md lint-makefile check-yaml

check-go:
	$(call run-check,golangci-lint,golangci-lint run --build-tags=e2e ./...)

check-fix:
	$(call run-check,go fix w/diff,go fix -diff ./...)

check-md:
	$(call run-check,markdownlint-cli2,markdownlint-cli2 '**/*.md' '#vendor/**')

check-yaml:
	$(call run-check,yamlfmt w/lint,yamlfmt -lint .)

lint-go:
	$(call run-check,golangci-lint w/fix,golangci-lint run --fix --build-tags=e2e ./...)

fix-go:
	$(call run-check,go fix,go fix ./...)

test-go:
	$(call run-check,go test w/race,go test -race ./...)

lint-md:
	$(call run-check,markdownlint-cli2 w/fix,markdownlint-cli2 --fix '**/*.md' '#vendor/**')

lint-makefile:
	$(call run-check,checkmake,checkmake Makefile)

lint-yaml:
	$(call run-check,yamlfmt,yamlfmt .)

# Always rebuild, then exercise the real executable with saved fixtures.
build:
	@mkdir -p bin
	$(call run-check,build bin/getskills,go build -o ./bin/getskills ./cmd/getskills)
	@chmod +x bin/getskills

test-e2e: build
	$(call run-check,command E2E,GETSKILLS_BIN="$(CURDIR)/bin/getskills" go test -tags=e2e -race -count=1 -run '^TestE2E' ./cmd/getskills)

clean:
	@rm -f bin/getskills
	go clean ./...
