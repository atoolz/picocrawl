.PHONY: build test lint
build:
	go build -ldflags "-s -w" -o bin/picocrawl ./cmd/picocrawl
test:
	go test ./...
lint:
	go vet ./...
