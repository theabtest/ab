.PHONY: build test run clean fmt lint vet
VERSION ?= dev
COMMIT := $(shell git rev-parse --short HEAD)
DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

LDFLAGS := \
	-X github.com/theabtest/ab/internal/commands/version.Version=$(VERSION) \
	-X github.com/theabtest/ab/internal/commands/version.Commit=$(COMMIT) \
	-X github.com/theabtest/ab/internal/commands/version.Date=$(DATE)

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/ab ./cmd/ab

test:
	go test ./...

run: build
	./bin/ab

clean:
	rm -rf bin/

fmt:
	go fmt ./...
	prettier . -w

lint:
	golangci-lint run ./...

vet:
	go vet ./...
