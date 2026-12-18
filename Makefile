.PHONY: get-ipv4 run-ingestor run-priceboard

get-ipv4:
	curl -4 ifconfig.me

run-ingestor:
	go run ./cmd/ingestor

run-priceboard:
	go run ./cmd/priceboard
