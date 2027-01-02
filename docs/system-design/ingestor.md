# Ingestor

The only DNSE client. It turns the trade stream into 1-minute OHLC and keeps stored history equal to DNSE's own.

```
DNSE trades (WebSocket) ─► aggregate ─► live OHLC ───► Redis
                                └─────► closed OHLC ─► MongoDB, then Redis
DNSE OHLC (REST) ────────► reconcile ─► corrections ─► MongoDB, then Redis
```

## Not missing data

Live data comes only from the trade stream. DNSE's OHLC history is the source of truth for closed periods and repairs whatever the stream missed. There is no attempt to recover single trades: the OHLC is what we keep, and DNSE already has it complete.

| What is lost                                          | How it is repaired                                                   |
| ----------------------------------------------------- | -------------------------------------------------------------------- |
| Some trades                                           | Next reconcile, at most 2 minutes after the period settles           |
| DNSE connection (drop, 8-hour limit, silence for 60s) | The SDK reconnects and resubscribes, then a reconcile starts at once |
| Ingestor down                                         | Reconcile at startup continues from where it last succeeded          |
| MongoDB write                                         | Reconcile finds the difference and writes it                         |
| Redis message                                         | See [priceboard](priceboard.md)                                      |

The period that is live during an outage stays incomplete until it closes. Its volume and high/low can be too low for up to about 3 minutes.

## Decisions

- **`reconciledUntil`, not "latest stored OHLC".** Each symbol and resolution stores the time up to which it was compared with DNSE. Only a successful comparison moves it. Resuming from the latest stored OHLC would skip any hole before it, forever, because live OHLC keeps being stored after the hole.
- **Closed OHLC is stored before it is published**, so whoever hears about it can also read it.
- **Periods are left alone for 1 minute after closing**, so DNSE can finish them first.
- **Full history is compared again on each new trading day.** DNSE adjusts past 1H and 1D prices after dividends and splits.
- **A period closes 2 seconds late**, and a trade for a period already closed is not used to reopen it.

## DNSE behaviour

Checked against the production API on 2026-12-30.

- Trade quantity is in tens of shares on HOSE and HNX; OHLC volume is in shares. Other markets are rejected until their unit is checked.
- One day of trades for HPG and CEO, aggregated by us, equals DNSE's 1-minute OHLC in every period (226 and 223).
- `from` in `GET /price/ohlc` is exclusive although it is documented as a start time. The SDK corrects for this.
- History starts about 3 months back for 1 and 15 minutes, in January 2024 for 1H and in 2016 for 1D.

## Limits

- One instance. A second one would publish every update twice.
- Stored 1- and 15-minute OHLC older than DNSE's 3 months can no longer be compared, so it will not follow later price adjustments.
