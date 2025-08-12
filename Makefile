PROJECT=clixray

.PHONY: build run tidy fmt vet install-completions

build:
	go build -o bin/$(PROJECT) ./cmd/clixray

run:
	go run ./cmd/clixray --help

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

install-completions:
	./bin/$(PROJECT) completion bash > clixray.bash
	./bin/$(PROJECT) completion zsh > _clixray
	./bin/$(PROJECT) completion fish > clixray.fish
	./bin/$(PROJECT) completion powershell > clixray.ps1
