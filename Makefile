.PHONY: build run dev test vet generate gen-check tidy clean

AIR ?= $(shell command -v air 2>/dev/null)
SQLC ?= $(shell command -v sqlc 2>/dev/null)
SQLC_VERSION ?= v1.31.1

build:
	CGO_ENABLED=0 go build -trimpath -o bin/app ./cmd/app

run:
	go run ./cmd/app

dev:
	@if [ -n "$(AIR)" ]; then \
		"$(AIR)" \
			--tmp_dir bin \
			--build.cmd "$(MAKE) build" --build.entrypoint "./bin/app" \
			--build.include_ext "go,sql" --build.include_file "go.mod,go.sum" \
			--build.exclude_dir ".git,.amp,bin,data,docs" \
			--build.send_interrupt true --build.kill_delay 11s \
			--build.stop_on_error true; \
	else \
		go run github.com/air-verse/air@v1.67.5 \
			--tmp_dir bin \
			--build.cmd "$(MAKE) build" --build.entrypoint "./bin/app" \
			--build.include_ext "go,sql" --build.include_file "go.mod,go.sum" \
			--build.exclude_dir ".git,.amp,bin,data,docs" \
			--build.send_interrupt true --build.kill_delay 11s \
			--build.stop_on_error true; \
	fi

test:
	go test ./...

vet:
	go vet ./...

generate:
	@if [ -n "$(SQLC)" ] && [ "$$("$(SQLC)" version 2>/dev/null)" = "$(SQLC_VERSION)" ]; then \
		"$(SQLC)" generate; \
	else \
		go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate; \
	fi

gen-check:
	@if [ -n "$(SQLC)" ] && [ "$$("$(SQLC)" version 2>/dev/null)" = "$(SQLC_VERSION)" ]; then \
		"$(SQLC)" diff; \
	else \
		go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) diff; \
	fi

tidy:
	go mod tidy

clean:
	rm -rf bin
