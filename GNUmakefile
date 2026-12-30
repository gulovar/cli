# Copyright Gulovar 2026
# SPDX-License-Identifier: GPL-3.0-only

GO ?= go
GORELEASER ?= goreleaser
BINARY := gulovar$(shell $(GO) env GOEXE)
COMMAND := ./cmd/gulovar

.PHONY: build install test check fmt snapshot clean help

build:
	$(GO) build -trimpath -o $(BINARY) $(COMMAND)

install:
	$(GO) install -trimpath $(COMMAND)

test:
	$(GO) test -race -shuffle=on -cover -timeout=2m ./...

check:
	@test -z "$$(gofmt -l cmd)" || { gofmt -l cmd; exit 1; }
	$(GO) mod verify
	$(GO) mod tidy -diff
	$(GO) vet ./...

fmt:
	gofmt -w cmd

snapshot: check test
	$(GORELEASER) check
	$(GORELEASER) release --snapshot --skip=sign --clean

clean:
	$(RM) gulovar gulovar.exe
	$(RM) -r dist

help:
	@echo "make            Build $(BINARY) in the working directory"
	@echo "make install    Install with go install"
	@echo "make test       Run tests with race detection"
	@echo "make check      Check formatting, modules and go vet"
	@echo "make fmt        Format Go sources"
	@echo "make snapshot   Test and rebuild local archives in dist without publishing"
	@echo "make clean      Remove local binaries and dist"
