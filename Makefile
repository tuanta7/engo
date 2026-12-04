.PHONY: build build-engocli

build: build-engocli

build-engocli:
	mkdir -p bin
	go build -o bin/engocli ./cmd/engocli

get-ipv4:
	curl -4 ifconfig.me

run-collector:
	go run ./cmd/collector