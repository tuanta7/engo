package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	app := &cli.Command{
		Name:  "engocli",
		Usage: "tools for collecting and analyzing market data",
		Commands: []*cli.Command{
			profileCmd(),
			collectCmd(),
		},
	}

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
