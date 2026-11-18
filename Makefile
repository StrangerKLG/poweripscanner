.PHONY: test build

test:
	go test ./...

build:
	mkdir -p bin
	go build -trimpath -o bin/pips ./cmd/pips
	go build -trimpath -o bin/pips-tray ./cmd/pips-tray
