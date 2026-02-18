.SILENT: test, install

.PHONY: test full_test install build_tools format_and_validate bench_sqlite bench_index_backends

ifeq ($(OS),Windows_NT)
test: build_tools
	@go run ./scripts/tester
full_test: build_tools
	@go run ./scripts/tester --full
format_and_validate: build_tools
	@"C:\Program Files\Git\bin\bash.exe" scripts/format_and_validate.sh
bench_sqlite:
	@go test ./internal/store -bench SQLiteKV -benchmem -benchtime=2s -run ^$
bench_index_backends:
	@go test ./internal/app -bench IndexBackend -benchmem -benchtime=2x -run ^$
else
test: build_tools
	@go run ./scripts/tester
full_test: build_tools
	@go run ./scripts/tester --full
format_and_validate: build_tools
	@bash scripts/format_and_validate.sh
bench_sqlite:
	@go test ./internal/store -bench SQLiteKV -benchmem -benchtime=2s -run ^$
bench_index_backends:
	@go test ./internal/app -bench IndexBackend -benchmem -benchtime=2x -run ^$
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
