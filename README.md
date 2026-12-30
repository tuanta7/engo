# Engo

Live Vietnamese stock charts and strategy backtesting on DNSE market data, built on our own [Go SDK](pkg/lightspeed/README.md).

## Architecture

```
DNSE ──► Ingestor ──► Redis ────► Priceboard ──► Web
             │                        ▲           ▲
             └──────► MongoDB ────────┴► Backtester
```

| Service    | Purpose                                                  | Design                                            |
| ---------- | -------------------------------------------------------- | ------------------------------------------------- |
| Ingestor   | Builds OHLC from DNSE trades and repairs what was missed | [ingestor.md](docs/system-design/ingestor.md)     |
| Priceboard | OHLC history and live updates for the browser            | [priceboard.md](docs/system-design/priceboard.md) |
| Backtester | Runs user-defined strategies over stored OHLC            | [backtester.md](docs/system-design/backtester.md) |
| Web        | Live chart and backtest page                             | [web](web/README.md)                              |

Terms are defined in the [Glossary](docs/system-design/glossary.md).

## Run locally

Needs Go, Docker, pnpm and a [DNSE API key](https://developers.dnse.com.vn/docs/guide/intro/register_guide). Put this in `.env`:

```sh
INGESTOR_DNSE_API_KEY=
INGESTOR_DNSE_API_SECRET=
INGESTOR_SYMBOLS=HPG,FPT,VNM
INGESTOR_MONGO_URI=mongodb://localhost:27017
INGESTOR_REDIS_URL=redis://localhost:6379/0
PRICEBOARD_MONGO_URI=mongodb://localhost:27017
PRICEBOARD_REDIS_URL=redis://localhost:6379/0
PRICEBOARD_HTTP_ALLOWED_ORIGINS=localhost:3000
BACKTESTER_MONGO_URI=mongodb://localhost:27017
```

Then start each in its own terminal and open <http://localhost:3000>:

```sh
make run-ingestor    # also starts Redis and MongoDB
make run-priceboard
make run-backtester
make run-web
```

`make test` starts a separate MongoDB and Redis for the tests, runs all Go tests and stops them again. To run tests repeatedly, use `make start-test-services` once and then `go test`. `go test -short ./...` needs no Docker.
