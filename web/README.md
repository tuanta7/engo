# Web

Next.js app with the live chart (`/priceboard`) and the backtest page (`/backtest`).

```sh
pnpm install
pnpm dev
pnpm test && pnpm lint && pnpm build
```

| Variable              | Default                   |                                               |
| --------------------- | ------------------------- | --------------------------------------------- |
| `NEXT_PUBLIC_API_URL` | `http://<page host>:8000` | nginx, for the browser and the Next.js server |

The Next.js server uses `localhost` as the default host. `/api/*` is forwarded to nginx, so it needs no CORS. The WebSocket goes straight to nginx, and the priceboard must list the page's origin in `PRICEBOARD_HTTP_ALLOWED_ORIGINS`.

Tailwind is used for layout and alignment only. Everything else keeps the browser's own styles.
