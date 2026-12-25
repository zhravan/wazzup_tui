BINARY ?= wazzup
PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin

.PHONY: build test install uninstall clean
build:
	go build -o dist/$(BINARY) ./cmd/wazzup

test:
	go test ./...

install:
	mkdir -p "$(BINDIR)"
	go build -o "$(BINDIR)/$(BINARY)" ./cmd/wazzup

uninstall:
	rm -f "$(BINDIR)/$(BINARY)"

clean:
	rm -rf dist
