# Engo

Backtesting trading strategies

- [MongoDB Cluster](https://cloud.mongodb.com/v2/641ef4f00b87b2032fd27049#/clusters)
- [LightSpeed API Docs](https://developers.dnse.com.vn/docs/guide/intro/register_guide)

## Architecture

```
DNSE ──WS──► Ingestor ──► Broker (Kafka/Redis) ─────► Priceboard ──WS──► Web
                │                                ▲
                └──► Database ───────────────────┴──► Backtester
```

- **Ingestor**: The only DNSE client. Gets market data over WS, calculates, saves closed OHLC to DB and publishes to the broker.
- **Priceboard**: WS server for the live chart. Sends history from MongoDB, then live updates from the broker.
- **Backtester**: Backtest API over the OHLC history in MongoDB.
- **Web**: Live chart UI.
- **Papertrading**: TBD
