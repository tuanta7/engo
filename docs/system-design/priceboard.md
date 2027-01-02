# Priceboard

Serves OHLC history over HTTP and live updates over WebSocket.

```
MongoDB ─► GET /api/ohlc ─────────┐
                                  ├─► browser merges by open time
Redis ─► subscriber ─► hub ─► /ws ┘
```

## Not missing data

Redis pub/sub and WebSocket both forget messages nobody received. So the live path never has to be complete: whenever something may have been lost, the browser loads history again.

| What is lost | How it is repaired |
| --- | --- |
| Browser connection | Reconnect with backoff, subscribe, load history |
| Redis connection | The subscriber sends the latest snapshots again and tells browsers to `resync` |
| The close of a period | The browser sees a later period start and loads history after 10 seconds |
| Trades missed by the ingestor | A `corrected` update replaces the period |

## Decisions

- **Subscribe first, then load history.** The other order loses whatever happens between the two. Updates that arrive during loading are kept and merged by open time.
- **An OHLC is `live`, `closed` or `corrected`.** A live update never replaces a closed one, and nothing but a new correction or history replaces a corrected one.
- **A browser that falls too far behind is disconnected.** It then reconnects and loads history, instead of silently missing updates.
- **Redis keeps a snapshot of each live period**, so a new subscriber does not wait for the next trade.
- **Any number of instances can run behind nginx.** Redis pub/sub gives each one every update, and the only state they hold is their own connections. When one stops, its browsers reconnect to another and load history.

## WebSocket messages

```json
{"action": "subscribe", "topics": ["ohlc.1.HPG"]}
```

| Reply | Meaning |
| --- | --- |
| `{"type":"subscribed","topics":[…]}` | Updates flow from now on; load history |
| `{"type":"ohlc","topic":"…","data":{…,"state":"live"}}` | One OHLC |
| `{"type":"resync"}` | Updates may have been lost; load history |
| `{"type":"error","message":"…"}` | The request was rejected |
