package redis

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

func (s *ClientSuite) TestInvalidURL() {
	_, err := NewClient(context.Background(), "http://localhost:6379")
	s.ErrorContains(err, "parse URL")
}

func (s *ClientSuite) TestUnreachableServer() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := NewClient(ctx, "redis://127.0.0.1:1/0")
	s.ErrorContains(err, "ping")
}
