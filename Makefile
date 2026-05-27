.PHONY: build test run clean

build:
	go build -o cmd/ab/main.go ./cmd/ab

test:
	go test ./...

run: build
	./bin/investment

clean:
	rm -rf bin/

fmt:
	go fmt ./...
	prettier . -w

lint:
	golangci-lint run ./...

vet:
	go vet ./...
