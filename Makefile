BINARY  := speck
VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-s -w -X github.com/fiskeben/speck/command.version=$(VERSION)"

GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: build test lint fmt vulncheck install clean

build:
	go build -trimpath $(LDFLAGS) -o $(BINARY) .

test:
	go test -race ./...

lint:
	$(GOLANGCI_LINT) run

fmt:
	$(GOLANGCI_LINT) fmt

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

install:
	go install -trimpath $(LDFLAGS) .

clean:
	rm -f $(BINARY)
	rm -rf dist
