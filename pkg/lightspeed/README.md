# DNSE LightSpeed Go SDK

Go client for the [DNSE OpenAPI](https://developers.dnse.com.vn/docs/guide/intro/api_platform), partly ported from the official [Python SDK](https://github.com/dnse-tech/openapi-sdk/tree/main/python).

## Real-Time Market Data (WebSocket)

Limited at 10 connections/user and 200 streams/connection

| Function           | Description                                                           |
| ------------------ | --------------------------------------------------------------------- |
| SubcribeOHLCClosed | Streams completed OHLCV candles for stocks, derivatives, and indexes. |
| SubscribeTrades    |                                                                       |

## Trading APIs (REST)

| Function | Description |
| -------- | ----------- |
|          |             |