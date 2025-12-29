GOTELEMETRY ?= off
GOTELEMETRYDIR ?= $(CURDIR)/.gotelemetry
GOCACHE ?= $(CURDIR)/.cache/go-build

.PHONY: test
ifeq ($(OS),Windows_NT)
test:
	set "GOTELEMETRY=$(GOTELEMETRY)" && set "GOTELEMETRYDIR=$(GOTELEMETRYDIR)" && set "GOCACHE=$(GOCACHE)" && go test ./... -count=1 -timeout=60s
else
test:
	GOTELEMETRY="$(GOTELEMETRY)" GOTELEMETRYDIR="$(GOTELEMETRYDIR)" GOCACHE="$(GOCACHE)" go test ./... -count=1 -timeout=60s
endif

ifeq ($(OS),Windows_NT)
install:
	powershell -NoProfile -Command "$$ts=(Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); go install -ldflags \"-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$$ts\" ./cmd/repodex"
else
install:
	go install -ldflags "-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)" ./cmd/repodex
endif
