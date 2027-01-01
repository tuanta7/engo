LOCAL_COMPOSE := docker compose -f build/docker/docker-compose.local.yaml
TEST_COMPOSE := docker compose -f build/docker/docker-compose.test.yaml
MOCKERY_IMAGE := vektra/mockery:v3.10.0

.PHONY: get-ipv4 run-infra run-services stop-services run-ingestor run-priceboard run-backtester backfill run-web generate-mocks start-test-services stop-test-services test

get-ipv4:
	curl -4 ifconfig.me

run-infra:
	$(LOCAL_COMPOSE) up -d --wait redis mongo

run-services:
	$(LOCAL_COMPOSE) --env-file .env up -d --build --wait

stop-services:
	$(LOCAL_COMPOSE) down

run-ingestor: run-infra
	go run ./cmd/ingestor

run-priceboard:
	go run ./cmd/priceboard

run-backtester:
	go run ./cmd/backtester

# Example: make backfill SYMBOLS=HPG,FPT RESOLUTION=1H FROM=2026-01-01 TO=2026-06-30
backfill:
	go run ./cmd/backfill -symbols "$(SYMBOLS)" -resolution "$(RESOLUTION)" -from "$(FROM)" -to "$(TO)"

run-web:
	cd web && pnpm dev

# Shares the Go caches, so dependencies are not downloaded and built on every run.
generate-mocks:
	docker run --rm --user $(shell id -u):$(shell id -g) \
		-v $(CURDIR):/src -w /src \
		-v $(shell go env GOMODCACHE):/go/pkg/mod \
		-v $(shell go env GOCACHE):/go/build-cache \
		-e GOMODCACHE=/go/pkg/mod -e GOCACHE=/go/build-cache \
		$(MOCKERY_IMAGE)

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
