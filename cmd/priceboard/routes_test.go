package main

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	ws "github.com/coder/websocket"
	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/internal/handler/httpapi"
	"github.com/tuanta7/engo/internal/handler/livews"
	"github.com/tuanta7/engo/pkg/otelx"
)

func TestWebSocketUpgradesThroughRouter(t *testing.T) {
	logger := otelx.NewNopLogger()
	hub := livews.NewHub(livews.HubConfig{}, logger)
	server := httptest.NewServer(routes(hub, httpapi.NewOHLCHandler(nil, logger), logger))
	defer server.Close()
	defer hub.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := ws.Dial(ctx, server.URL+"/ws", nil)
	require.NoError(t, err)
	defer conn.CloseNow()

	require.NoError(t, conn.Write(ctx, ws.MessageText, []byte("not json")))
	_, reply, err := conn.Read(ctx)
	require.NoError(t, err)
	require.Contains(t, string(reply), "invalid JSON request")
}
