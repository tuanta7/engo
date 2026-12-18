// Package mongo wraps the MongoDB driver with connection checks and
// OpenTelemetry instrumentation.
package mongo

import (
	"context"
	"fmt"
	"time"

	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/v2/mongo/otelmongo"
)

const defaultPingTimeout = 10 * time.Second

type Client struct {
	*mongodb.Client
}

// NewClient connects to uri and pings the primary. If ctx has no deadline, the
// ping is limited to 10 seconds.
func NewClient(ctx context.Context, uri string) (*Client, error) {
	client, err := mongodb.Connect(options.Client().
		ApplyURI(uri).
		SetMonitor(otelmongo.NewMonitor()),
	)
	if err != nil {
		return nil, fmt.Errorf("mongo: connect: %w", err)
	}

	if err := ping(ctx, client); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}
	return &Client{client}, nil
}

func (c *Client) Close(ctx context.Context) error {
	return c.Disconnect(ctx)
}

func ping(ctx context.Context, client *mongodb.Client) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultPingTimeout)
		defer cancel()
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("mongo: ping: %w", err)
	}
	return nil
}
