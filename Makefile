.PHONY: build build-engocli

build: build-engocli

build-engocli:
	mkdir -p bin
	go build -o bin/engocli ./cmd/engocli

engocli-profile:
	./bin/engocli profile save

engocli-collect:
	./bin/engocli collect ohlc -s VPX -i 1

get-ipv4:
	curl -4 ifconfig.me

run-collector:
	go run ./cmd/collector