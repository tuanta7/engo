package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tuanta7/engo/pkg/lightspeed"
)

func TestRetry(t *testing.T) {
	for name, tc := range map[string]struct {
		statuses     []int
		wantRequests int
		wantErr      bool
	}{
		"recovers_from_rate_limit_and_server_error": {[]int{429, 502, 200}, 3, false},
		"does_not_retry_exceeded_quota":             {[]int{403, 200}, 1, true},
		"gives_up_after_max_attempts":               {[]int{500, 500, 500, 500, 200}, maxAttempts, true},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.statuses[requests])
				requests++
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()

			client, err := NewClient(
				WithBaseURL(server.URL),
				WithRetryBackoff(lightspeed.Backoff{Base: time.Millisecond, Max: time.Millisecond}),
			)
			require.NoError(t, err)

			_, err = client.GetOHLC(context.Background(), GetOHLCParams{
				Symbol: "HPG", Resolution: lightspeed.Resolution1Minute, From: time.Now().Add(-time.Hour),
			})
			require.Equal(t, tc.wantErr, err != nil, "error: %v", err)
			require.Equal(t, tc.wantRequests, requests)
		})
	}
}
