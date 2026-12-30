TEST_COMPOSE := docker compose -f build/docker/docker-compose.test.yaml

.PHONY: get-ipv4 run-infra run-ingestor run-priceboard run-backtester run-web start-test-services stop-test-services test

get-ipv4:
	curl -4 ifconfig.me

run-infra:
	docker compose -f build/docker/docker-compose.local.yaml up -d --wait

run-ingestor: run-infra
	go run ./cmd/ingestor

run-priceboard:
	go run ./cmd/priceboard

run-backtester:
	go run ./cmd/backtester

run-web:
	cd web && pnpm dev

start-test-services:
	$(TEST_COMPOSE) up -d --wait

stop-test-services:
	$(TEST_COMPOSE) down

# The trap stops the services even when a test fails.
test:
	go vet ./cmd/... ./internal/... ./pkg/...
	trap '$(MAKE) stop-test-services' EXIT; \
	$(MAKE) start-test-services && \
	go test -race ./cmd/... ./internal/... ./pkg/...
