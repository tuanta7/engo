package mongo

import (
	"context"
	"fmt"

	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/v2/mongo/otelmongo"
)

type Client struct {
	*mongodb.Client
}

func NewClient(ctx context.Context, uri string) (*Client, error) {
	client, err := mongodb.Connect(options.Client().
		ApplyURI(uri).
		SetMonitor(otelmongo.NewMonitor()),
	)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		panic(err)
	}
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")

	return &Client{client}, nil
}

func (c *Client) Close(ctx context.Context) error {
	return c.Disconnect(ctx)
}
