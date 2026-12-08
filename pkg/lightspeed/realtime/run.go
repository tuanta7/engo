package realtime

import (
	"context"
	"fmt"
	"sync"
)

func Run(ctx context.Context, c *Client) error {
	conn := c.conn
	if conn == nil {
		return fmt.Errorf("dnse websocket: connect before running the read loop")
	}

	runCtx, cancel := context.WithCancel(ctx)

	var wg sync.WaitGroup
	wg.Go(func() {
		if err := c.heartbeat(runCtx); err != nil {
			fmt.Print(err)
			_ = c.conn.CloseNow()
		}
	})

	defer func() {
		cancel()  // cancel heartbeat
		wg.Wait() // wait for heartbeat to stop
		if err := c.Close(); err != nil {
			fmt.Print(err)
		}
	}()

	for {
		if err := c.read(runCtx, conn); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("dnse websocket: read: %w", err)
		}
	}
}
