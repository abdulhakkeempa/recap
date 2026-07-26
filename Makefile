.PHONY: test build hooks snapshot

test:
	go test -race -count=1 ./...

build:
	go build ./cmd/recap

## Install the pre-commit hook so tests run before every commit.
hooks:
	chmod +x .githooks/pre-commit
	git config core.hooksPath .githooks
	@echo "pre-commit hook installed."

## Build release snapshot locally (requires goreleaser).
snapshot:
	goreleaser release --snapshot --clean
