.SILENT: test, install

.PHONY: test full_test install build_tools format_and_validate

ifeq ($(OS),Windows_NT)
test: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/test.sh
full_test: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/test.sh --full
format_and_validate: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/format_and_validate.sh
else
test: build_tools
	@bash scripts/test.sh
full_test: build_tools
	@bash scripts/test.sh --full
format_and_validate: build_tools
	@bash scripts/format_and_validate.sh
endif

install: build_tools
	go run ./scripts/install.go

ifeq ($(OS),Windows_NT)
build_tools:
	@"C:\Program Files\Git\bin\bash.exe" scripts/build_tools.sh
else
build_tools:
	@bash scripts/build_tools.sh
endif
