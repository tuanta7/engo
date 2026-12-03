.PHONY: build build-engocli

build: build-engocli

build-engocli:
	mkdir -p bin
	go build -o bin/engocli ./cmd/engocli

