.PHONY: build build-engocli

build: build-engocli

build-engocli:
	mkdir -p bin
	go build -o bin/engocli ./cmd/engocli

engocli-profile:
	./bin/engocli profile save

engocli-collect:
	./bin/engocli collect ohlc -s FPT,SSI -i 5

get-ipv4:
	curl -4 ifconfig.me

run-collector:
	go run ./cmd/collector