# Glossary

One word per concept, in code, API and docs. SDK types are listed in [its README](../../pkg/lightspeed/README.md#terminology).

| Use                     | Not                 | Meaning                                                                      |
| ----------------------- | ------------------- | ---------------------------------------------------------------------------- |
| OHLC                    | candle, bar         | Prices and volume of one period                                              |
| resolution              | interval, timeframe | Length of a period: `1`, `15`, `1H`, `1D`                                    |
| period                  |                     | One time slot, identified by its open time                                   |
| live, closed, corrected | latest, expired     | State of an OHLC: still changing, final, replaced after comparison with DNSE |
| reconcile               | backfill, restore   | Make stored OHLC equal to DNSE's                                             |
| channel                 |                     | What we subscribe to at DNSE or Redis                                        |
| topic                   |                     | What a browser subscribes to                                                 |
| client                  | stream              | A connection we open                                                         |
| connection              | stream              | A connection a browser opened to us                                          |
| trade                   | tick, match         | One match on the market                                                      |
| fill                    | trade               | One simulated order execution                                                |
| position                | trade               | Shares held from a buy fill to a sell fill                                   |
