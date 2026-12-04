package trading

import (
	"context"
	"net/http"

	"github.com/tuanta7/engo/pkg/lightspeed/rest"
)

func Order(ctx context.Context, c *rest.Client, accountNo string) error {
	req, _ := http.NewRequest(http.MethodPost, "/accounts/:accountNo/orders", nil)
	c.Do(req)

	return nil
}
