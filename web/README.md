# Web

Next.js app with the live chart (`/priceboard`) and the backtest page (`/backtest`).

```sh
pnpm install
pnpm dev
pnpm test && pnpm lint && pnpm build
```

| Variable                        | Default                    |                                              |
| ------------------------------- | -------------------------- | -------------------------------------------- |
| `PRICEBOARD_URL`                | `http://localhost:8080`    | Priceboard, as seen by the Next.js server    |
| `BACKTESTER_URL`                | `http://localhost:8090`    | Backtester, as seen by the Next.js server    |
| `NEXT_PUBLIC_PRICEBOARD_WS_URL` | `ws://<page host>:8080/ws` | Priceboard WebSocket, as seen by the browser |

`/api/*` is forwarded to the services, so they need no CORS. The WebSocket goes straight to the priceboard, which must list the page's origin in `PRICEBOARD_HTTP_ALLOWED_ORIGINS`.
