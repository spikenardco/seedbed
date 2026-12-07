.PHONY: build run dev test vet generate check-generated

build:
	CGO_ENABLED=0 go build -trimpath -o bin/app ./cmd/app

run:
	go run ./cmd/app

dev:
	go run github.com/air-verse/air@v1.67.4 \
		--tmp_dir bin \
		--build.cmd "$(MAKE) build" --build.entrypoint "./bin/app" \
		--build.include_ext "go,sql" --build.include_file "go.mod,go.sum" \
		--build.exclude_dir ".git,.amp,bin,data,docs" \
		--build.send_interrupt true --build.kill_delay 11s \
		--build.stop_on_error true

test:
	go test ./...

vet:
	go vet ./...

generate:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate

check-generated:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 diff
