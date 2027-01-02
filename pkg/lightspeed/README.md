# DNSE LightSpeed Go SDK

Go client for the [DNSE OpenAPI](https://developers.dnse.com.vn/docs/guide/intro/api_platform), partly ported from the official [Python SDK](https://github.com/dnse-tech/openapi-sdk/tree/main/python).

| Package | Python SDK | Purpose |
| ------- | ---------- | ------- |
| `lightspeed` | `dnse/websocket/models.py` | Shared types: `Trade`, `TradeExtra`, `OHLC`, `Resolution`, `BoardID`, `MarketType` |
| `lightspeed/rest` | `dnse/api` (`DNSEClient`) | Signed REST client |
| `lightspeed/websocket` | `dnse/websocket` (`TradingClient`) | Real-time market data stream |

## Terminology

The SDK uses the Python SDK's names, even where the wire names differ.

| Term | Meaning | Wire |
| ---- | ------- | ---- |
| `Trade` | One matched trade | channel `tick.{board}.{encoding}`, `T: "t"` |
| `TradeExtra` | Trade with side and average price | channel `tick_extra.{board}.{encoding}`, `T: "te"` |
| `OHLC` | One open/high/low/close/volume period. It is not called a candle or a bar. | channel `ohlc.{resolution}.{encoding}` (`T: "b"`), `ohlc_closed.{resolution}.{encoding}` (`T: "bc"`), `GET /price/ohlc` |
| `Resolution` | OHLC timeframe. It is not called an interval. | `1`, `3`, `5`, `15`, `30`, `1H`, `1D`, `1W` |
| `BoardID` | Exchange board | `G1`, `G3`, `G4`, `T1`, … |
| `MarketType` | Product family | `STOCK`, `DERIVATIVE`, `INDEX` |
| `MessageType` | Message kind, read from the `T` field | `t`, `te`, `b`, `bc` |

## Real-Time Market Data (WebSocket)

The server allows 10 connections per user and 200 subscriptions per connection. Symbols are upper-cased before they are sent.

```go
c, err := websocket.NewClient(ctx, websocket.WithCredentials(apiKey, apiSecret))
if err != nil {
	return err
}

err = c.SubscribeTrades(ctx, []string{"HPG", "VNM"}, lightspeed.BoardG1,
	func(ctx context.Context, t lightspeed.Trade) error {
		fmt.Println(t.Symbol, t.Price, t.Quantity, t.Time)
		return nil
	})

err = c.SubscribeOHLCClosed(ctx, []string{"HPG"}, lightspeed.Resolution1Minute,
	func(ctx context.Context, o lightspeed.OHLC) error { return nil })

return c.Run(ctx) // blocks; closes the connection when it returns
```

There is one handler per message type, and each `Subscribe*` call replaces the previous one. A handler that returns an error stops `Run`.

`Run` reconnects with backoff, signs in again and restores every subscription. DNSE closes each connection after 8 hours, so this is routine. Messages sent while disconnected are lost: use `WithOnReconnect` to load what was missed over REST. `Run` returns when `ctx` is done, on rejected credentials, on an error message from the server or when a handler fails.

## REST

```go
c, err := rest.NewClient(rest.WithCredentials(apiKey, apiSecret))

res, err := c.GetOHLC(ctx, rest.GetOHLCParams{
	Symbol:     "ACB",
	MarketType: lightspeed.MarketTypeStock,
	Resolution: lightspeed.Resolution1Day,
	From:       time.Now().AddDate(-1, 0, 0),
})
// res.OHLC is oldest first. A non-zero res.NextTime is the open time of the
// next available period when the range did not hold enough data.
```

Requests are signed the same way as `dnse/api/common.py`. Network errors, `429` and `5xx` are retried with backoff. Other non-2xx responses return `*rest.APIError`.
