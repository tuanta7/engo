# Ingestor Layer

## Candle Build

```
DNSE trade ─► Aggregate ─► live candle ───► Redis: publish + snapshot
                  └──────► closed candle ─► Redis: publish, delete snapshot
                                       └──► MongoDB
```

## Restart Recovery + Backfill

Snapshots stay in Redis until 15 minutes after their period ends. On startup, Restore sorts them
