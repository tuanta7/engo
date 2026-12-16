.PHONY: get-ipv4 run-collector

get-ipv4:
	curl -4 ifconfig.me

run-collector:
	go run ./cmd/collector