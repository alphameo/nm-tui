.PHONY: all clean build build-dev build-release build-release-snap release-local flake-upd run deps clean-build logs lint lint-fix format test

PROJECT := lazynet
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
MAIN="./main.go"

all: build

clean:
	rm -rf ./bin/*

build:
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o bin/$(PROJECT) $(MAIN)

build-dev:
	CGO_ENABLED=0 go build -o bin/$(PROJECT) $(MAIN)

build-release:
	goreleaser build --clean

build-release-snap:
	goreleaser build --clean --snapshot

release-local:
	goreleaser release --clean --skip=publish

flake-upd:
	nix flake update

run:
	CGO_ENABLED=0 go run $(MAIN)

deps:
	go mod tidy

clean-build:
	make deps
	make build

logs:
	cat ~/.local/state/$(PROJECT)/log | tail -n 50

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint --fix run ./...

format:
	go fmt ./...

test:
	go test -v ./...
	go test -cover ./...
