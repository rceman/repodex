GOTELEMETRY ?= off
GOTELEMETRYDIR ?= $(CURDIR)/.gotelemetry
GOCACHE ?= $(CURDIR)/.cache/go-build

.PHONY: test
ifeq ($(OS),Windows_NT)
test:
	set "GOTELEMETRY=$(GOTELEMETRY)" && set "GOTELEMETRYDIR=$(GOTELEMETRYDIR)" && set "GOCACHE=$(GOCACHE)" && go test ./...
else
test:
	GOTELEMETRY="$(GOTELEMETRY)" GOTELEMETRYDIR="$(GOTELEMETRYDIR)" GOCACHE="$(GOCACHE)" go test ./...
endif
