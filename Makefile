.SILENT: test, install

.PHONY: test

ifeq ($(OS),Windows_NT)
test:
	@"C:\Program Files\Git\bin\bash.exe" scripts/test.sh
else
test:
	@bash scripts/test.sh
endif

ifeq ($(OS),Windows_NT)
install:
	powershell -NoProfile -Command "$$ts=(Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); go install -ldflags \"-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$$ts\" ./cmd/repodex"
else
install:
	go install -ldflags "-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)" ./cmd/repodex
endif
