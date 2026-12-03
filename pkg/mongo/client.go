package mongo

import (
	mongodb "go.mongodb.org/mongo-driver/v2/mongo"
)

type Client struct {
	*mongodb.Client
}

type Collection struct {
	col *mongodb.Collection
}
