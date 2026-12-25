.PHONY: get-ipv4 run-ingestor run-priceboard

get-ipv4:
	curl -4 ifconfig.me

run-ingestor:
	docker compose -f build/docker/docker-compose.local.yaml up -d --wait
	go run ./cmd/ingestor

run-priceboard:
	go run ./cmd/priceboard
