package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) == 2 && os.Args[1] == "wallet-gateway" {
		exitOnError(runWalletGateway(ctx))
		return
	}
	c, err := loadRuntimeConfig()
	exitOnError(err)
	// The executable independently refuses unqualified deployment modes.
	mode := c.mode
	if mode != "development" && mode != "news-only" && mode != "integrated" {
		exitOnError(errors.New("unqualified deployment mode"))
	}
	exitOnError(run(ctx, c))
}
