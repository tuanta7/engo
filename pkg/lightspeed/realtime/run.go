package realtime

import (
	"context"
	"fmt"
	"log"
	"sync"
)

func Run(ctx context.Context, c *Client) error {
	var wg sync.WaitGroup
	runCtx, cancel := context.WithCancel(ctx)

	wg.Go(func() {
		if err := c.heartbeat(runCtx); err != nil {
			log.Printf("heartbeat error: %s", err)
			if conn := c.connection(); conn != nil {
				_ = conn.CloseNow()
			}
		}
	})

	defer func() {
		cancel()  // cancel heartbeat
		wg.Wait() // wait for heartbeat to stop
		if err := c.Close(); err != nil {
			log.Printf("error while closing connection: %s", err)
		}
	}()

	for {
		if err := c.read(runCtx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("dnse websocket: read: %w", err)
		}
	}
}

func Recover(ctx context.Context, c *Client) error {
	return nil
}
