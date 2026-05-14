.PHONY: build run test test-models test-hal lint clean tidy

build:
	go build -o devicescanner ./cmd/devicescanner/

run:
	go run ./cmd/devicescanner/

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