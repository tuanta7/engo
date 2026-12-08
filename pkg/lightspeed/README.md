# DNSE LightSpeed Go SDK

Go client for the [DNSE OpenAPI](https://developers.dnse.com.vn/docs/guide/intro/api_platform), partly ported from the official [Python SDK](https://github.com/dnse-tech/openapi-sdk/tree/main/python).

- [_MSG_TYPE_MAP](https://github.com/dnse-tech/openapi-sdk/blob/8ae244f199ae9c82f342e8d409a8762d73af644a/python/dnse/websocket/client.py#L41)

## Real-Time Market Data (WebSocket)

Limited at 10 connections/user and 200 streams/connection


The client does not reconnect or restore subscriptions automatically. Call `Connect` and `Authenticate` again after a connection failure.

## Trading APIs (REST)

| Function | Description |
| -------- | ----------- |
|          |             |
