package mongo

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type ClientSuite struct {
	suite.Suite
}

func TestClientSuite(t *testing.T) {
	suite.Run(t, new(ClientSuite))
}

func (s *ClientSuite) TestInvalidURI() {
	_, err := NewClient(context.Background(), "not-a-mongo-uri")
	s.ErrorContains(err, "connect")
}

func (s *ClientSuite) TestUnreachableServer() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := NewClient(ctx, "mongodb://127.0.0.1:1/?connectTimeoutMS=200")
	s.ErrorContains(err, "ping")
}
