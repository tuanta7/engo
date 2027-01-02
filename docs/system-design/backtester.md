# Backtester

Runs a user-defined strategy over stored OHLC.

## Strategy

A strategy is JSON: named indicators, conditions on them, and risk limits. It is data, not code, so it can be validated, stored with its result and never has to be sandboxed.

```json
{
  "symbol": "HPG", "resolution": "1D", "from": "2023-01-01", "to": "2026-12-01",
  "initialCash": 100000000,
  "strategy": {
    "name": "MA crossover with RSI filter",
    "indicators": {
      "fast": {"type": "sma", "params": {"period": 20}},
      "slow": {"type": "sma", "params": {"period": 50}},
      "rsi": {"type": "rsi", "params": {"period": 14}}
    },
    "entry": {"all": [
      {"left": "fast.value", "op": "crosses_above", "right": "slow.value"},
      {"left": "rsi.value", "op": "lt", "right": 70}
    ]},
    "exit": {"any": [{"left": "fast.value", "op": "crosses_below", "right": "slow.value"}]},
    "risk": {"stopLossPct": 7, "takeProfitPct": 15}
  }
}
```

- An operand is an indicator output (`fast.value`, `macd.signal`), a price field (`open`, `high`, `low`, `close`, `volume`) or a number.
- Operators: `gt`, `gte`, `lt`, `lte`, `crosses_above`, `crosses_below`.
- `all` and `any` can be nested.

| Endpoint | |
| --- | --- |
| `GET /api/indicators` | Indicators with their parameters, limits and outputs |
| `POST /api/backtests` | Run and store a backtest; `422` lists every invalid field |
| `GET /api/backtests`, `GET /api/backtests/{id}` | Recent runs without positions and equity; one full run |

To add an indicator, implement it in `internal/domain/indicator` and register it in `Specs`. Validation, the API and the web form follow from there.

## Decisions

- **No look-ahead.** Indicators receive one OHLC at a time. A signal on a close is filled at the next open.
- **T+2.** Shares can be sold from 13:00 on the second trading day after the purchase. Stop loss and take profit wait too.
- **Worst case when unknown.** If one period reaches both stop and target, the stop counts. If the price opens beyond the stop, the fill is at the open.
- **HOSE lots of 100 and whole VND.** Costs default to a 0.15% fee per side and 0.1% tax on sales; slippage is optional.
- **Only data compared with DNSE is used** (`reconciledUntil`, see [ingestor](ingestor.md)). The result states the range tested.
- **Runs are synchronous**: at most 4 at a time and 200,000 OHLC each.

## Limits

- One long position at a time, always with all cash.
- Price bands, liquidity and the delay before sale proceeds arrive are not modelled.
- Indicators warm up inside the tested range, so a 50-day average gives no signal in the first 50 days.
