.SILENT: test, install

.PHONY: test full_test install build_tools

ifeq ($(OS),Windows_NT)
test: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/test.sh
full_test: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/test.sh --full
else
test: build_tools
	@bash scripts/test.sh
full_test: build_tools
	@bash scripts/test.sh --full
endif

ifeq ($(OS),Windows_NT)
install: build_tools
	powershell -NoProfile -Command "$$ts=(Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ'); $$root=(Get-Location).Path; go install -ldflags \"-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$$ts -X github.com/memkit/repodex/internal/buildinfo.SourceRoot=$$root\" ./cmd/repodex"
else
install: build_tools
	go install -ldflags "-X github.com/memkit/repodex/internal/buildinfo.BuildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ) -X github.com/memkit/repodex/internal/buildinfo.SourceRoot=$(shell pwd)" ./cmd/repodex
endif

ifeq ($(OS),Windows_NT)
build_tools:
	@"C:\Program Files\Git\bin\bash.exe" scripts/build_tools.sh
else
build_tools:
	@bash scripts/build_tools.sh
endif
