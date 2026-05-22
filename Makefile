.PHONY: build run test test-models test-hal lint clean tidy version

VERSION ?= $(shell date +%Y.%m.%d)
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.GitCommit=$(GIT_COMMIT) -X main.BuildDate=$(BUILD_DATE)"

build:
	go build $(LDFLAGS) -o devicescanner ./cmd/devicescanner/

run:
	go run $(LDFLAGS) ./cmd/devicescanner/

test:
	go test ./internal/... -v

test-models:
	go test ./internal/model/... -v

test-hal:
	go test ./internal/hal/... -v

lint:
	golangci-lint run ./...

clean:
	rm -f devicescanner

tidy:
	go mod tidy