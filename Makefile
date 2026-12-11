.PHONY: build test test-compose

build:
	@go build ./...

test: test-compose

test-compose:
	@go run ./cmd/testrunner $(FILES)
