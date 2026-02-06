.SILENT: test, install

.PHONY: test full_test install build_tools format_and_validate

ifeq ($(OS),Windows_NT)
test: build_tools
	@go run ./scripts/tester
full_test: build_tools
	@go run ./scripts/tester --full
format_and_validate:
	@go run ./scripts/formatter
	@go run ./scripts/validator
else
test: build_tools
	@go run ./scripts/tester
full_test: build_tools
	@go run ./scripts/tester --full
format_and_validate:
	@go run ./scripts/formatter
	@go run ./scripts/validator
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
